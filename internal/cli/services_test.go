package cli

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/deepakgandla/tin-aws/internal/config"
)

func TestServicesCommandTableOutput(t *testing.T) {
	cfg := config.Default()
	cmd := newServicesCommand(&cfg)
	var out bytes.Buffer
	cmd.SetOut(&out)
	if err := cmd.Execute(); err != nil { t.Fatal(err) }
	if !strings.Contains(out.String(), "SERVICE") || !strings.Contains(out.String(), "OpenSearch") {
		t.Fatalf("unexpected table output: %s", out.String())
	}
}

func TestServicesCommandJSONOutput(t *testing.T) {
	cfg := config.Default()
	cfg.Output = "json"
	cmd := newServicesCommand(&cfg)
	var out bytes.Buffer
	cmd.SetOut(&out)
	if err := cmd.Execute(); err != nil { t.Fatal(err) }
	var got []serviceStatus
	if err := json.Unmarshal(out.Bytes(), &got); err != nil { t.Fatal(err) }
	if len(got) == 0 { t.Fatal("expected planned services") }
}
