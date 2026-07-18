// Package logger builds the structured logger shared by every component.
package logger

import (
	"fmt"
	"log/slog"
	"os"
	"strings"
)

// New builds a JSON logger writing to stdout, tagged with service and environment.
func New(level, serviceName, environment string) (*slog.Logger, error) {
	parsed, err := parseLevel(level)
	if err != nil {
		return nil, err
	}

	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: parsed})

	return slog.New(handler).With(
		slog.String("service", serviceName),
		slog.String("env", environment),
	), nil
}

// parseLevel maps a case-insensitive level name onto a slog level.
func parseLevel(level string) (slog.Level, error) {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "debug":
		return slog.LevelDebug, nil
	case "info":
		return slog.LevelInfo, nil
	case "warn":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	default:
		return slog.LevelInfo, fmt.Errorf("%w: %s", ErrUnknownLevel, level)
	}
}
