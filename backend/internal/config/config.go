package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port          string
	AllowedOrigin string
	GreenAPIURL   string
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	origin := os.Getenv("ALLOWED_ORIGIN")
	if origin == "" {
		return nil, fmt.Errorf("!ALLOWED_ORIGIN")
	}

	apiURL := os.Getenv("GREEN_API_URL")
	if apiURL == "" {
		return nil, fmt.Errorf("!GREEN_API_URL")
	}

	return &Config{
		Port:          port,
		AllowedOrigin: origin,
		GreenAPIURL:   apiURL,
	}, nil
}
