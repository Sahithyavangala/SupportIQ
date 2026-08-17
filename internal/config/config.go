// Package config loads application configuration from environment variables.
package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	Port                string
	MongoURI            string
	MongoDB             string
	JWTSecret           string
	JWTTTL              time.Duration
	AIServiceURL        string
	AIWorkerCount       int
	AdminBootstrapEmail string
	AllowedOrigin       string
	RedisURL            string
}

const DefaultJWTSecret = "dev-secret-change-me"

func Load() Config {
	return Config{
		Port:                getEnv("PORT", "8080"),
		MongoURI:            getEnv("MONGO_URI", "mongodb://localhost:27017"),
		MongoDB:             getEnv("MONGO_DB", "supportiq"),
		JWTSecret:           getEnv("JWT_SECRET", DefaultJWTSecret),
		JWTTTL:              24 * time.Hour,
		AIServiceURL:        getEnv("AI_SERVICE_URL", "http://localhost:9000"),
		AIWorkerCount:       getEnvInt("AI_WORKER_COUNT", 4),
		AdminBootstrapEmail: getEnv("ADMIN_BOOTSTRAP_EMAIL", ""),
		AllowedOrigin:       getEnv("ALLOWED_ORIGIN", "*"),
		// Empty by default: caching is optional. See internal/cache — every
		// helper there is a no-op on a nil client, so the app runs the same
		// with or without Redis configured.
		RedisURL: getEnv("REDIS_URL", ""),
	}
}

func getEnvInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
