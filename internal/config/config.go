package config

import "fmt"

// Config contains process-wide CLI settings resolved from command-line flags.
type Config struct {
	Profile  string
	Region   string
	Output   string
	LogLevel string
}

func Default() Config {
	return Config{Output: "table", LogLevel: "warn"}
}

func (c Config) Validate() error {
	if c.Output != "table" && c.Output != "json" {
		return fmt.Errorf("unsupported output format %q (use table or json)", c.Output)
	}
	switch c.LogLevel {
	case "debug", "info", "warn", "error":
		return nil
	default:
		return fmt.Errorf("unsupported log level %q (use debug, info, warn, or error)", c.LogLevel)
	}
}
