// Package logging builds the application's slog logger from configuration.
//
// The whole app logs through log/slog. cmd/server calls New once, installs
// the result as the process-wide default with slog.SetDefault, and also
// hands the instance to the pieces that want a request-scoped child logger
// (see internal/api). Any code that just calls slog.Info / slog.Error at
// package level therefore writes through the same handler.
package logging

import (
	"io"
	"log/slog"
	"os"
	"strings"
)

// New builds a logger writing to w (pass os.Stdout in production).
//
//   - level:  "debug" | "info" | "warn" | "error" — anything else is info.
//   - format: "json" for machine-readable output (preferred once deployed),
//     anything else for the human-readable text handler.
func New(w io.Writer, level, format string) *slog.Logger {
	opts := &slog.HandlerOptions{
		Level: ParseLevel(level),
	}

	var h slog.Handler
	if strings.EqualFold(strings.TrimSpace(format), "json") {
		h = slog.NewJSONHandler(w, opts)
	} else {
		h = slog.NewTextHandler(w, opts)
	}
	return slog.New(h)
}

// Default is New(os.Stdout, level, format).
func Default(level, format string) *slog.Logger {
	return New(os.Stdout, level, format)
}

// ParseLevel maps a level name to a slog.Level, defaulting to info for an
// empty or unrecognised value.
func ParseLevel(s string) slog.Level {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error", "err":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
