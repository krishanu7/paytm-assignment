package config

import (
	"os"
)

type Config struct {
	DatabaseURL string
	RedisURL    string
	ServerPort  string
	BaseURL     string
}

// Load reads configuration from environment variables with sensible defaults.
func Load() *Config {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://urlshortener:urlshortener@localhost:5433/urlshortener?sslmode=disable"
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	redisURL := os.Getenv("REDIS_URL")
	if redisURL == "" {
		redisURL = "localhost:6379"
	}

	baseURL := os.Getenv("BASE_URL")
	if baseURL == "" {
		baseURL = "http://localhost:" + port
	}

	return &Config{
		DatabaseURL: dbURL,
		RedisURL:    redisURL,
		ServerPort:  port,
		BaseURL:     baseURL,
	}
}
