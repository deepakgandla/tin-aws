package config

import "testing"

func TestDefaultIsValid(t *testing.T) {
	cfg := Default()
	if err := cfg.Validate(); err != nil { t.Fatalf("Default().Validate() error = %v", err) }
	if cfg.Output != "table" || cfg.LogLevel != "warn" { t.Fatalf("unexpected defaults: %+v", cfg) }
}

func TestValidateRejectsUnsupportedValues(t *testing.T) {
	tests := []struct{name string; update func(*Config)}{
		{"output", func(c *Config) { c.Output = "yaml" }},
		{"log level", func(c *Config) { c.LogLevel = "trace" }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := Default(); tt.update(&cfg)
			if err := cfg.Validate(); err == nil { t.Fatal("expected validation error") }
		})
	}
}
