package logging

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
)

func TestNewWritesStructuredLogs(t *testing.T) {
	var buf bytes.Buffer
	New(&buf, "info").Info("ready", "component", "cli")
	if !strings.Contains(buf.String(), `"msg":"ready"`) || !strings.Contains(buf.String(), `"component":"cli"`) {
		t.Fatalf("unexpected log output: %s", buf.String())
	}
}

func TestLevelFiltering(t *testing.T) {
	var buf bytes.Buffer
	New(&buf, "error").Info("hidden")
	if buf.Len() != 0 { t.Fatalf("expected info log to be filtered, got %s", buf.String()) }
	if slog.LevelError < slog.LevelInfo { t.Fatal("unexpected slog level ordering") }
}
