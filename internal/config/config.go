// Package config loads gateway configuration from environment variables.
//
// Configuration is deliberately dependency-free: the standard library is
// enough for a small service, and every value is validated at start-up so a
// misconfigured deployment fails fast with a clear message instead of
// behaving oddly under traffic.
package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds every runtime setting for the gateway.
type Config struct {
	Port                       int
	Environment                string
	UpstreamURL                string
	AdminToken                 string
	DatabaseURL                string
	DefaultCapacity            int
	DefaultRefillPerSecond     float64
	CircuitFailureThreshold    int
	CircuitResetTimeout        time.Duration
	UpstreamTimeout            time.Duration
	LogLevel                   string
}

// Load reads configuration from the process environment, applying
// development-friendly defaults. It returns an error describing the first
// invalid value it finds.
func Load() (Config, error) {
	cfg := Config{
		Port:                    8080,
		Environment:             "development",
		UpstreamURL:             "http://localhost:9000",
		DefaultCapacity:         100,
		DefaultRefillPerSecond:  10,
		CircuitFailureThreshold: 5,
		CircuitResetTimeout:     30 * time.Second,
		UpstreamTimeout:         10 * time.Second,
		LogLevel:                "info",
	}

	var err error
	if cfg.Port, err = intFromEnv("GATEWAY_PORT", cfg.Port); err != nil {
		return Config{}, err
	}
	if cfg.Port < 1 || cfg.Port > 65535 {
		return Config{}, fmt.Errorf("GATEWAY_PORT must be between 1 and 65535, got %d", cfg.Port)
	}
	if v := strings.TrimSpace(os.Getenv("GATEWAY_ENV")); v != "" {
		cfg.Environment = v
	}
	if v := strings.TrimSpace(os.Getenv("UPSTREAM_URL")); v != "" {
		cfg.UpstreamURL = strings.TrimRight(v, "/")
	}
	parsed, err := url.Parse(cfg.UpstreamURL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return Config{}, fmt.Errorf("UPSTREAM_URL must be an absolute http(s) URL, got %q", cfg.UpstreamURL)
	}
	cfg.AdminToken = os.Getenv("ADMIN_TOKEN")
	cfg.DatabaseURL = os.Getenv("DATABASE_URL")
	if cfg.DefaultCapacity, err = intFromEnv("RATE_LIMIT_DEFAULT_CAPACITY", cfg.DefaultCapacity); err != nil {
		return Config{}, err
	}
	if cfg.DefaultCapacity <= 0 {
		return Config{}, fmt.Errorf("RATE_LIMIT_DEFAULT_CAPACITY must be positive")
	}
	if v := os.Getenv("RATE_LIMIT_DEFAULT_REFILL_PER_SECOND"); v != "" {
		f, convErr := strconv.ParseFloat(v, 64)
		if convErr != nil || f <= 0 {
			return Config{}, fmt.Errorf("RATE_LIMIT_DEFAULT_REFILL_PER_SECOND must be a positive number, got %q", v)
		}
		cfg.DefaultRefillPerSecond = f
	}
	if cfg.CircuitFailureThreshold, err = intFromEnv("CIRCUIT_FAILURE_THRESHOLD", cfg.CircuitFailureThreshold); err != nil {
		return Config{}, err
	}
	if cfg.CircuitFailureThreshold <= 0 {
		return Config{}, fmt.Errorf("CIRCUIT_FAILURE_THRESHOLD must be positive")
	}
	if secs, err := intFromEnv("CIRCUIT_RESET_TIMEOUT_SECONDS", int(cfg.CircuitResetTimeout/time.Second)); err != nil {
		return Config{}, err
	} else if secs <= 0 {
		return Config{}, fmt.Errorf("CIRCUIT_RESET_TIMEOUT_SECONDS must be positive")
	} else {
		cfg.CircuitResetTimeout = time.Duration(secs) * time.Second
	}
	if v := strings.ToLower(strings.TrimSpace(os.Getenv("LOG_LEVEL"))); v != "" {
		switch v {
		case "debug", "info", "warn", "error":
			cfg.LogLevel = v
		default:
			return Config{}, fmt.Errorf("LOG_LEVEL must be debug, info, warn or error, got %q", v)
		}
	}
	if cfg.Environment == "production" && len(cfg.AdminToken) < 16 {
		return Config{}, fmt.Errorf("ADMIN_TOKEN must be at least 16 characters in production")
	}
	return cfg, nil
}

// Addr returns the listen address for the HTTP server.
func (c Config) Addr() string { return fmt.Sprintf(":%d", c.Port) }

// IsProduction reports whether the gateway runs in production mode.
func (c Config) IsProduction() bool { return c.Environment == "production" }

func intFromEnv(name string, fallback int) (int, error) {
	v := strings.TrimSpace(os.Getenv(name))
	if v == "" {
		return fallback, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer, got %q", name, v)
	}
	return n, nil
}
