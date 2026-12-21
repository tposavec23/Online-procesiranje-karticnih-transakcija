package config

import (
	"fmt"
	"os"
)

type Config struct {
	Port              string
	DatabaseURL       string
	JWTSecret         string
	InternalAPISecret string
}

// Load reads settings from environment variables.
func Load() (Config, error) {
	port := os.Getenv("PORT")
	if port == "" {
		return Config{}, fmt.Errorf("PORT is not set")
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is not set")
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		return Config{}, fmt.Errorf("JWT_SECRET is not set")
	}

	internalAPISecret := os.Getenv("INTERNAL_API_SECRET")
	if internalAPISecret == "" {
		return Config{}, fmt.Errorf("INTERNAL_API_SECRET is not set")
	}

	return Config{Port: port, DatabaseURL: databaseURL, JWTSecret: jwtSecret, InternalAPISecret: internalAPISecret}, nil
}
