// Package config loads runtime configuration from environment variables.
package config

import (
	"fmt"
	"os"
	"time"
)

// Config holds everything the service needs to run.
type Config struct {
	SlackBotToken     string
	SlackChannel      string
	ListenAddr        string
	StorePath         string
	WebhookAuthToken  string // optional; empty disables auth
	ResolvedRetention time.Duration
}

// Load reads Config from the environment, applying defaults for anything
// optional. Returns an error if a required variable is missing.
func Load() (Config, error) {
	cfg := Config{
		ListenAddr:        getEnvDefault("LISTEN_ADDR", ":8080"),
		StorePath:         getEnvDefault("STORE_PATH", "./data/threads.json"),
		WebhookAuthToken:  os.Getenv("WEBHOOK_AUTH_TOKEN"),
		ResolvedRetention: 72 * time.Hour,
	}

	cfg.SlackBotToken = os.Getenv("SLACK_BOT_TOKEN")
	if cfg.SlackBotToken == "" {
		return Config{}, fmt.Errorf("SLACK_BOT_TOKEN is required")
	}

	cfg.SlackChannel = os.Getenv("SLACK_DEFAULT_CHANNEL")
	if cfg.SlackChannel == "" {
		return Config{}, fmt.Errorf("SLACK_DEFAULT_CHANNEL is required")
	}

	if raw := os.Getenv("RESOLVED_RETENTION"); raw != "" {
		d, err := time.ParseDuration(raw)
		if err != nil {
			return Config{}, fmt.Errorf("invalid RESOLVED_RETENTION %q: %w", raw, err)
		}
		cfg.ResolvedRetention = d
	}

	return cfg, nil
}

func getEnvDefault(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
