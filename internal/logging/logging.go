package logging

import (
	"io"
	"log/slog"
	"strings"
)

// New creates a structured JSON logger. Logs are sent to stderr so command
// output remains suitable for piping and machine-readable output.
func New(w io.Writer, level string) *slog.Logger {
	var min slog.Level
	switch strings.ToLower(level) {
	case "debug": min = slog.LevelDebug
	case "info": min = slog.LevelInfo
	case "error": min = slog.LevelError
	default: min = slog.LevelWarn
	}
	return slog.New(slog.NewJSONHandler(w, &slog.HandlerOptions{Level: min}))
}
