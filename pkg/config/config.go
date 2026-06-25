// Package config provides shared configuration loading for all services.
// Each service embeds ServiceConfig and adds its own fields.
// Configuration is read exclusively from environment variables.
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// ServiceConfig holds fields common to every microservice.
// Services embed this struct and add their own service-specific fields.
type ServiceConfig struct {
	ServiceName string
	Environment string // "development" | "staging" | "production"

	// HTTP/gRPC
	Host string
	Port int

	// Database
	DatabaseURL string

	// NATS
	NATSUrl string

	// JWT (signing)
	JWTSecret     string
	JWTExpiry     time.Duration
	JWTRefreshTTL time.Duration

	// Observability
	OTelEndpoint string // OTLP gRPC endpoint, e.g. "otel-collector:4317"
	LogLevel     string // "debug" | "info" | "warn" | "error"
	Development  bool

	// LLM
	LLMProvider string
	LLMAPIKey   string
	LLMModel    string
	LLMBaseURL  string
}

// Load populates a ServiceConfig from environment variables.
// serviceName is used as a fallback for SERVICE_NAME and as a prefix
// for log enrichment; it must be non-empty.
func Load(serviceName string) (ServiceConfig, error) {
	if serviceName == "" {
		return ServiceConfig{}, fmt.Errorf("config.Load: serviceName must not be empty")
	}

	port, err := parseInt(getenv("PORT", "8080"))
	if err != nil {
		return ServiceConfig{}, fmt.Errorf("config.Load: invalid PORT: %w", err)
	}

	jwtExpiry, err := parseDuration(getenv("JWT_EXPIRY", "15m"))
	if err != nil {
		return ServiceConfig{}, fmt.Errorf("config.Load: invalid JWT_EXPIRY: %w", err)
	}

	jwtRefreshTTL, err := parseDuration(getenv("JWT_REFRESH_TTL", "168h"))
	if err != nil {
		return ServiceConfig{}, fmt.Errorf("config.Load: invalid JWT_REFRESH_TTL: %w", err)
	}

	cfg := ServiceConfig{
		ServiceName:   getenv("SERVICE_NAME", serviceName),
		Environment:   getenv("ENV", "development"),
		Host:          getenv("HOST", "0.0.0.0"),
		Port:          port,
		DatabaseURL:   os.Getenv("DATABASE_URL"),
		NATSUrl:       getenv("NATS_URL", "nats://localhost:4222"),
		JWTSecret:     os.Getenv("JWT_SECRET"),
		JWTExpiry:     jwtExpiry,
		JWTRefreshTTL: jwtRefreshTTL,
		OTelEndpoint:  getenv("OTEL_EXPORTER_OTLP_ENDPOINT", "localhost:4317"),
		LogLevel:      getenv("LOG_LEVEL", "info"),
		Development:   strings.ToLower(getenv("ENV", "development")) == "development",
		LLMProvider:   getenv("LLM_PROVIDER", "anthropic"),
		LLMAPIKey:     os.Getenv("LLM_API_KEY"),
		LLMModel:      getenv("LLM_MODEL", "claude-sonnet-4-6"),
		LLMBaseURL:    os.Getenv("LLM_BASE_URL"),
	}

	return cfg, nil
}

// Addr returns the formatted listen address (e.g. "0.0.0.0:8080").
func (c ServiceConfig) Addr() string {
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
}

// IsDevelopment reports whether the service is running in development mode.
func (c ServiceConfig) IsDevelopment() bool {
	return c.Development
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func parseInt(s string) (int, error) {
	v, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("expected integer, got %q: %w", s, err)
	}
	return v, nil
}

func parseDuration(s string) (time.Duration, error) {
	d, err := time.ParseDuration(s)
	if err != nil {
		return 0, fmt.Errorf("expected duration (e.g. 15m, 7d), got %q: %w", s, err)
	}
	return d, nil
}
