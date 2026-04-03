package slogger

import (
	"io"
	"log/slog"
	"os"
)

type Format string

const (
	FormatText Format = "text"
	FormatJSON Format = "json"
)

type Config struct {
	Writer io.Writer
	Level  slog.Level
	Format Format
}

func New(cfg ...Config) *slog.Logger {
	if len(cfg) == 0 {
		return defaultLogger
	}

	var handler slog.Handler

	writer := cfg[0].Writer
	format := cfg[0].Format
	level := cfg[0].Level

	if writer == nil {
		writer = os.Stderr
	}

	opts := &slog.HandlerOptions{Level: level}

	switch format {
	case FormatJSON:
		handler = slog.NewJSONHandler(writer, opts)
	case FormatText:
		fallthrough
	default:
		handler = slog.NewTextHandler(writer, opts)
	}

	return slog.New(handler)
}
