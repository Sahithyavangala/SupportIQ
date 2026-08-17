package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Sahithyavangala/SupportIQ/internal/ai"
	"github.com/Sahithyavangala/SupportIQ/internal/analytics"
	"github.com/Sahithyavangala/SupportIQ/internal/auth"
	"github.com/Sahithyavangala/SupportIQ/internal/config"
	"github.com/Sahithyavangala/SupportIQ/internal/database"
	"github.com/Sahithyavangala/SupportIQ/internal/middleware"
	"github.com/Sahithyavangala/SupportIQ/internal/tickets"
	"github.com/Sahithyavangala/SupportIQ/internal/users"
	"github.com/Sahithyavangala/SupportIQ/internal/worker"
)

func main() {
	cfg := config.Load()

	mongoClient, err := database.Connect(cfg.MongoURI)
	if err != nil {
		log.Fatalf("mongo connect: %v", err)
	}
	defer func() {
		if err := database.Disconnect(mongoClient); err != nil {
			log.Printf("mongo disconnect: %v", err)
		}
	}()
	db := mongoClient.Database(cfg.MongoDB)

	tokens := auth.NewTokenIssuer(cfg.JWTSecret, cfg.JWTTTL)

	userRepo := users.NewMongoRepository(db)
	if err := userRepo.EnsureIndexes(context.Background()); err != nil {
		log.Fatalf("ensure user indexes: %v", err)
	}
	userSvc := users.NewService(userRepo, tokens, cfg.AdminBootstrapEmail)
	userHandler := users.NewHandler(userSvc)

	ticketRepo := tickets.NewMongoRepository(db)
	if err := ticketRepo.EnsureIndexes(context.Background()); err != nil {
		log.Fatalf("ensure ticket indexes: %v", err)
	}
	ticketSvc := tickets.NewService(ticketRepo)

	aiClient := ai.NewClient(cfg.AIServiceURL)
	aiPool := worker.NewAIPool(cfg.AIWorkerCount, aiClient, ticketSvc)
	workerCtx, stopWorkers := context.WithCancel(context.Background())
	defer stopWorkers()
	aiPool.Start(workerCtx)

	ticketHandler := tickets.NewHandler(ticketSvc, aiPool)

	analyticsRepo := analytics.NewMongoRepository(db)
	analyticsSvc := analytics.NewService(analyticsRepo)
	analyticsHandler := analytics.NewHandler(analyticsSvc)

	requireAuth := middleware.RequireAuth(tokens)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", healthHandler)
	userHandler.Register(mux, requireAuth, middleware.RequireRole)
	ticketHandler.Register(mux, requireAuth, middleware.RequireRole)
	analyticsHandler.Register(mux, requireAuth, middleware.RequireRole)

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("supportiq listening on :%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	log.Println("shutting down...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("forced shutdown: %v", err)
	}
	log.Println("server stopped")
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"ok"}`))
}
