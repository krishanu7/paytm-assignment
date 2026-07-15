package config

import (
	"os"
)

type Config struct {
	DatabaseURL string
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

	baseURL := os.Getenv("BASE_URL")
	if baseURL == "" {
		baseURL = "http://localhost:" + port
	}

	return &Config{
		DatabaseURL: dbURL,
		ServerPort:  port,
		BaseURL:     baseURL,
	}
}
