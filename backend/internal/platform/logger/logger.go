package logger

import (
	"log/slog"
	"os"
	"strings"
)

// New returns a structured JSON logger for consistent API logs.
func New(level string) *slog.Logger {
	resolvedLevel := parseLevel(level)

	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: resolvedLevel})
	return slog.New(handler)
}

func parseLevel(level string) slog.Level {
	switch strings.ToLower(level) {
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
