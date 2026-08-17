package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Sahithyavangala/SupportIQ/internal/ai"
	"github.com/Sahithyavangala/SupportIQ/internal/analytics"
	"github.com/Sahithyavangala/SupportIQ/internal/auth"
	"github.com/Sahithyavangala/SupportIQ/internal/cache"
	"github.com/Sahithyavangala/SupportIQ/internal/config"
	"github.com/Sahithyavangala/SupportIQ/internal/database"
	"github.com/Sahithyavangala/SupportIQ/internal/middleware"
	"github.com/Sahithyavangala/SupportIQ/internal/tickets"
	"github.com/Sahithyavangala/SupportIQ/internal/users"
	"github.com/Sahithyavangala/SupportIQ/internal/worker"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	cfg := config.Load()
	if cfg.JWTSecret == config.DefaultJWTSecret {
		logger.Warn("JWT_SECRET is not set, using the insecure development default — set it before deploying to production")
	}

	mongoClient, err := database.Connect(cfg.MongoURI)
	if err != nil {
		logger.Error("mongo connect", "error", err)
		os.Exit(1)
	}
	defer func() {
		if err := database.Disconnect(mongoClient); err != nil {
			logger.Error("mongo disconnect", "error", err)
		}
	}()
	db := mongoClient.Database(cfg.MongoDB)

	// Caching is a resilience-neutral optimization: if Redis is configured
	// but unreachable, log it and keep running with caching disabled rather
	// than take the whole API down over it.
	cacheClient, err := cache.Connect(cfg.RedisURL)
	if err != nil {
		logger.Warn("redis connect failed, continuing without caching", "error", err)
		cacheClient = nil
	} else if cacheClient != nil {
		logger.Info("redis cache connected")
	}
	defer cacheClient.Close()

	tokens := auth.NewTokenIssuer(cfg.JWTSecret, cfg.JWTTTL)

	userRepo := users.NewMongoRepository(db)
	if err := userRepo.EnsureIndexes(context.Background()); err != nil {
		logger.Error("ensure user indexes", "error", err)
		os.Exit(1)
	}
	userSvc := users.NewService(userRepo, tokens, cfg.AdminBootstrapEmail)
	userHandler := users.NewHandler(userSvc)

	ticketRepo := tickets.NewMongoRepository(db)
	if err := ticketRepo.EnsureIndexes(context.Background()); err != nil {
		logger.Error("ensure ticket indexes", "error", err)
		os.Exit(1)
	}
	ticketSvc := tickets.NewService(ticketRepo, cacheClient)

	aiClient := ai.NewClient(cfg.AIServiceURL)
	aiPool := worker.NewAIPool(cfg.AIWorkerCount, aiClient, ticketSvc)
	workerCtx, stopWorkers := context.WithCancel(context.Background())
	defer stopWorkers()
	aiPool.Start(workerCtx)

	ticketHandler := tickets.NewHandler(ticketSvc, aiPool)

	analyticsRepo := analytics.NewMongoRepository(db)
	analyticsSvc := analytics.NewService(analyticsRepo, cacheClient)
	analyticsHandler := analytics.NewHandler(analyticsSvc)

	requireAuth := middleware.RequireAuth(tokens)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", healthHandler)
	userHandler.Register(mux, requireAuth, middleware.RequireRole)
	ticketHandler.Register(mux, requireAuth, middleware.RequireRole)
	analyticsHandler.Register(mux, requireAuth, middleware.RequireRole)

	handler := middleware.Gzip(middleware.Logging(logger)(middleware.CORS(cfg.AllowedOrigin)(mux)))

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      handler,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	go func() {
		logger.Info("supportiq listening", "port", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	logger.Info("shutting down")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("forced shutdown", "error", err)
		os.Exit(1)
	}
	logger.Info("server stopped")
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"ok"}`))
}
