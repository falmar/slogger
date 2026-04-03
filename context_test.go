package slogger_test

import (
	"bytes"
	"context"
	"log/slog"
	"testing"

	"github.com/falmar/slogger"
)

func TestFromContext_WithLogger(t *testing.T) {
	var buf bytes.Buffer

	logger := slog.New(slog.NewTextHandler(&buf, nil))
	ctx := slogger.WithLogger(context.Background(), logger)

	got := slogger.FromContext(ctx)
	got.Info("test")

	if !bytes.Contains(buf.Bytes(), []byte("test")) {
		t.Fatalf("expected log output from context logger, got: %s", buf.String())
	}
}

func TestFromContext_NoLogger(t *testing.T) {
	logger := slogger.FromContext(context.Background())
	if logger == nil {
		t.Fatal("expected non-nil fallback logger")
	}

	// Should be the default logger (not panic, not nil)
	logger.Info("should not panic")
}

func TestWithLogger_RoundTrip(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil))
	ctx := slogger.WithLogger(context.Background(), logger)

	got := slogger.FromContext(ctx)
	if got != logger {
		t.Fatal("expected same logger instance from context")
	}
}
