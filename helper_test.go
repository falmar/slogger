package slogger_test

import (
	"log/slog"
	"testing"

	"github.com/falmar/slogger"
)

func TestLevelFromText(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  slog.Level
	}{
		{
			name:  "get info default as default on empty string",
			input: "",
			want:  slog.LevelInfo,
		},
		{
			name:  "get info level as default on typ",
			input: "ERORR",
			want:  slog.LevelInfo,
		},

		{
			name:  "get debug level on uppercase",
			input: "DEBUG",
			want:  slog.LevelDebug,
		},
		{
			name:  "get debug level on lowercase",
			input: "debug",
			want:  slog.LevelDebug,
		},
		{
			name:  "get debug level on mixedcase",
			input: "DebuG",
			want:  slog.LevelDebug,
		},

		{
			name:  "get error level",
			input: "error",
			want:  slog.LevelError,
		},
		{
			name:  "get warning level with short option",
			input: "warn",
			want:  slog.LevelWarn,
		},
		{
			name:  "get warning level with long option",
			input: "warning",
			want:  slog.LevelWarn,
		},
		{
			name:  "get info level",
			input: "info",
			want:  slog.LevelInfo,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := slogger.LevelFromText(tt.input)
			if l != tt.want {
				t.Errorf("expected: %s; got: %s", tt.want, l)
			}
		})
	}
}
