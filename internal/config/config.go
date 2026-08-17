// Package config loads application configuration from environment variables.
package config

import (
	"os"
	"time"
)

type Config struct {
	Port                string
	MongoURI            string
	MongoDB             string
	JWTSecret           string
	JWTTTL              time.Duration
	AIServiceURL        string
	AdminBootstrapEmail string
}

func Load() Config {
	return Config{
		Port:                getEnv("PORT", "8080"),
		MongoURI:            getEnv("MONGO_URI", "mongodb://localhost:27017"),
		MongoDB:             getEnv("MONGO_DB", "supportiq"),
		JWTSecret:           getEnv("JWT_SECRET", "dev-secret-change-me"),
		JWTTTL:              24 * time.Hour,
		AIServiceURL:        getEnv("AI_SERVICE_URL", "http://localhost:9000"),
		AdminBootstrapEmail: getEnv("ADMIN_BOOTSTRAP_EMAIL", ""),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
