// Package config loads runtime configuration from environment variables.
package config

import (
	"log/slog"
	"os"
	"strings"
)

// Config is the server's runtime configuration. Every field has a default,
// so the server runs with no environment set at all.
type Config struct {
	Port       string // PORT (default 8182)
	CORSOrigin string // CORS_ORIGIN (default "*")
	LogLevel   string // LOG_LEVEL: debug | info | warn | error (default info)
	LogFormat  string // LOG_FORMAT: text | json (default json)
}

// Load reads configuration from the environment, applying defaults.
func Load() Config {
	return Config{
		Port:       envOr("PORT", "8182"),
		CORSOrigin: envOr("CORS_ORIGIN", "*"),
		LogLevel:   strings.ToLower(envOr("LOG_LEVEL", "info")),
		LogFormat:  strings.ToLower(envOr("LOG_FORMAT", "json")),
	}
}

// LogValue renders the config for logging.
func (c Config) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("port", c.Port),
		slog.String("cors_origin", c.CORSOrigin),
		slog.String("log_level", c.LogLevel),
		slog.String("log_format", c.LogFormat),
	)
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
