package config

import (
	"os"
)

type Config struct {
	// Server
	Port string

	// Loki
	LokiURL string

	// Slack
	SlackWebhookURL string
	SlackChannel    string

	// Log Analysis
	LogLimit int
}

func Load() *Config {
	return &Config{
		Port:            getEnv("PORT", "8080"),
		LokiURL:         getEnv("LOKI_URL", "http://localhost:3100"),
		SlackWebhookURL: getEnv("SLACK_WEBHOOK_URL", ""),
		SlackChannel:    getEnv("SLACK_CHANNEL", "#alerts"),
		LogLimit:        100,
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
