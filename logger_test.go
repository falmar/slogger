package slogger_test

import (
	"bytes"
	"log/slog"
	"testing"

	"github.com/falmar/slogger"
)

func TestNew_Default(t *testing.T) {
	logger := slogger.New()
	if logger == nil {
		t.Fatal("expected non-nil logger")
	}
}

func TestNew_TextFormat(t *testing.T) {
	var buf bytes.Buffer

	logger := slogger.New(slogger.Config{
		Writer: &buf,
		Format: slogger.FormatText,
		Level:  slog.LevelInfo,
	})

	logger.Info("hello")

	if !bytes.Contains(buf.Bytes(), []byte("hello")) {
		t.Fatalf("expected log output to contain 'hello', got: %s", buf.String())
	}
}

func TestNew_JSONFormat(t *testing.T) {
	var buf bytes.Buffer

	logger := slogger.New(slogger.Config{
		Writer: &buf,
		Format: slogger.FormatJSON,
		Level:  slog.LevelInfo,
	})

	logger.Info("hello")

	if !bytes.Contains(buf.Bytes(), []byte(`"msg":"hello"`)) {
		t.Fatalf("expected JSON log output to contain '\"msg\":\"hello\"', got: %s", buf.String())
	}
}

func TestNew_LevelFiltering(t *testing.T) {
	var buf bytes.Buffer

	logger := slogger.New(slogger.Config{
		Writer: &buf,
		Level:  slog.LevelWarn,
	})

	logger.Info("should not appear")

	if buf.Len() != 0 {
		t.Fatalf("expected no output for info at warn level, got: %s", buf.String())
	}

	logger.Warn("should appear")

	if !bytes.Contains(buf.Bytes(), []byte("should appear")) {
		t.Fatalf("expected warn message in output, got: %s", buf.String())
	}
}

func TestNew_DefaultWriter(t *testing.T) {
	// Should not panic when Writer is nil (defaults to stderr)
	logger := slogger.New(slogger.Config{
		Format: slogger.FormatJSON,
		Level:  slog.LevelInfo,
	})

	if logger == nil {
		t.Fatal("expected non-nil logger")
	}
}
