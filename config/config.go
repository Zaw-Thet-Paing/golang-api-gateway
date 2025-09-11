package config

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port              string
	JWTSecret         string
	AuthServiceURL    string
	LaravelServiceURL string
	FastAPIServiceURL string
	// you can add more configuration fields as needed
}

func LoadConfig() (*Config, error) {
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found or error loading .env file, falling back to environment variables.")
	}

	cfg := &Config{
		Port:              getEnv("PORT", "1323"),
		JWTSecret:         os.Getenv("JWT_SECRET"),
		AuthServiceURL:    os.Getenv("AUTH_SERVICE_URL"),
		LaravelServiceURL: os.Getenv("LARAVEL_URL"),
		FastAPIServiceURL: os.Getenv("FASTAPI_URL"),
	}

	if cfg.JWTSecret == "" {
		return nil, fmt.Errorf("JWT_SECRET environment variable not set")
	}

	if cfg.AuthServiceURL == "" {
		return nil, fmt.Errorf("AUTH_SERVICE_URL environment variable not set")
	}

	if cfg.LaravelServiceURL == "" {
		log.Println("LARAVEL_URL environment variable not set. Laravel service might not be available.")
	}

	if cfg.FastAPIServiceURL == "" {
		log.Println("FASTAPI_URL environment variable not set. FastAPI service might not be available.")
	}

	return cfg, nil
}

func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}
