package config

import (
	"fmt"
	"log/slog"

	"github.com/kelseyhightower/envconfig"
)

// Config holds all application configuration, loaded from environment variables.
type Config struct {
	// Server
	APIPort int    `envconfig:"API_PORT" default:"8080"`
	Env     string `envconfig:"APP_ENV" default:"development"`

	// Database
	DatabaseURL string `envconfig:"DATABASE_URL" required:"true"`

	// Redis
	RedisAddr string `envconfig:"REDIS_ADDR" default:"localhost:6379"`

	// Chain Provider
	ChainProvider    string `envconfig:"CHAIN_PROVIDER" default:"mock"`
	MockProviderAddr string `envconfig:"MOCK_PROVIDER_ADDR" default:"http://localhost:8090"`

	// Webhook
	WebhookSigningSecret string `envconfig:"WEBHOOK_SIGNING_SECRET" required:"true"`
	WebhookMaxRetries    int    `envconfig:"WEBHOOK_MAX_RETRIES" default:"12"`
	WebhookTimeoutSec    int    `envconfig:"WEBHOOK_TIMEOUT_SEC" default:"10"`

	// Worker
	WorkerConcurrency int `envconfig:"WORKER_CONCURRENCY" default:"10"`

	// Logging
	LogLevelStr string `envconfig:"LOG_LEVEL" default:"info"`

	// Confirmation thresholds (per network, overridable)
	ConfirmationsTRON int `envconfig:"CONFIRMATIONS_TRON" default:"3"`
	ConfirmationsETH  int `envconfig:"CONFIRMATIONS_ETH" default:"12"`
	ConfirmationsBTC  int `envconfig:"CONFIRMATIONS_BTC" default:"3"`
}

// Load reads the config from environment variables.
func Load() (*Config, error) {
	var cfg Config
	if err := envconfig.Process("", &cfg); err != nil {
		return nil, fmt.Errorf("config: %w", err)
	}
	return &cfg, nil
}

// LogLevel returns the parsed slog.Level.
func (c *Config) LogLevel() slog.Level {
	switch c.LogLevelStr {
	case "debug":
		return slog.LevelDebug
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

// IsDevelopment returns true if running in development mode.
func (c *Config) IsDevelopment() bool {
	return c.Env == "development"
}
