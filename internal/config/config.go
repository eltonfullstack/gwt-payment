package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	HTTPPort          string
	DatabaseURL       string
	AsaasBaseURL      string
	AsaasAPIKey       string
	AsaasWebhookToken string
}

func Load() (*Config, error) {
	if err := godotenv.Load(); err != nil {
		if !os.IsNotExist(err) {
			return nil, fmt.Errorf("load environment variables: %w", err)
		}
	}

	cfg := &Config{
		HTTPPort:          getEnv("HTTP_PORT", "8080"),
		DatabaseURL:       os.Getenv("DATABASE_URL"),
		AsaasBaseURL:      getEnv("ASAAS_BASE_URL", "https://www.asaas.com/api/v3"),
		AsaasAPIKey:       os.Getenv("ASAAS_API_KEY"),
		AsaasWebhookToken: os.Getenv("ASAAS_WEBHOOK_TOKEN"),
	}

	if cfg.DatabaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}

	if cfg.AsaasAPIKey == "" {
		return nil, fmt.Errorf("ASAAS_API_KEY is required")
	}

	if cfg.AsaasWebhookToken == "" {
		return nil, fmt.Errorf("ASAAS_WEBHOOK_TOKEN is required")
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)

	if value == "" {
		return fallback
	}
	return value
}
