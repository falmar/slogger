package slogger

import (
	"log/slog"
	"strings"
)

// LevelFromText parses a level name to a [slog.Level].
// It accepts "debug", "info", "warn", "warning", and "error" (case-insensitive).
// Unknown values default to [slog.LevelInfo].
func LevelFromText(level string) slog.Level {
	switch strings.ToLower(level) {
	case "debug":
		return slog.LevelDebug

	case "error":
		return slog.LevelError

	case "warning":
		fallthrough
	case "warn":
		return slog.LevelWarn

	default:
		return slog.LevelInfo
	}
}
