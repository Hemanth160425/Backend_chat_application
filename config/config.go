package config

import (
	"os"
)

type Config struct {
	Port string
	DSN  string
	JWT  string
}

// fallback if env is missing
func getenv(key, fallback string) string {
	val := os.Getenv(key)
	if val == "" {
		return fallback
	}
	return val
}

func Load() Config {
	return Config{
		Port: getenv("PORT", "8080"),
		DSN:  getenv("DATABASE_DSN", "user=hemanth password=pass dbname=backend sslmode=disable"),
		JWT:  getenv("JWT_SECRET", "local-secret-key-change-this"),
	}
}
