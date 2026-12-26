package config

import (
	"fmt"
	"os"
)

type Config struct {
	Port        string
	DatabaseURL string
	GinMode     string
}

func Load() (Config, error) {
	cfg := Config{
		Port:        fromEnv("PORT", "8090"),
		DatabaseURL: fromEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/go_template?sslmode=disable"),
		GinMode:     fromEnv("GIN_MODE", "debug"),
	}

	if cfg.Port == "" || cfg.DatabaseURL == "" {
		return Config{}, fmt.Errorf("PORT and DATABASE_URL must not be empty")
	}
	switch cfg.GinMode {
	case "debug", "release", "test":
	default:
		return Config{}, fmt.Errorf("invalid GIN_MODE %q", cfg.GinMode)
	}
	return cfg, nil
}

func fromEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
