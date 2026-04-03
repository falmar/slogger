package slogger

import (
	"log/slog"
	"os"
)

var defaultLogger *slog.Logger = slog.New(slog.NewTextHandler(os.Stderr, nil))
