// Package config reads the app configuration from environment variables.
package config

import "errors"

const (
	defaultHTTPAddr = ":8080"
	defaultLogLevel = "info"
)

// Config holds the settings the app needs to start.
type Config struct {
	DatabaseURL string
	HTTPAddr    string
	LogLevel    string
}

// Load builds a Config using the getenv function it receives.
// In main we pass os.Getenv. In tests we pass a fake.
func Load(getenv func(string) string) (Config, error) {
	cfg := Config{
		DatabaseURL: getenv("DATABASE_URL"),
		HTTPAddr:    getenv("HTTP_ADDR"),
		LogLevel:    getenv("LOG_LEVEL"),
	}

	// The error names the variable, never its value (the URL has a password).
	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is required")
	}
	if cfg.HTTPAddr == "" {
		cfg.HTTPAddr = defaultHTTPAddr
	}
	if cfg.LogLevel == "" {
		cfg.LogLevel = defaultLogLevel
	}

	return cfg, nil
}
