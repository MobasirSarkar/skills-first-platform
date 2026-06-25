package config_test

import (
	"testing"
	"time"

	"github.com/skills-first/platform/pkg/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoad_Defaults(t *testing.T) {
	t.Parallel()
	cfg, err := config.Load("test-service")
	require.NoError(t, err)

	assert.Equal(t, "test-service", cfg.ServiceName)
	assert.Equal(t, 8080, cfg.Port)
	assert.Equal(t, "nats://localhost:4222", cfg.NATSUrl)
	assert.Equal(t, 15*time.Minute, cfg.JWTExpiry)
	assert.Equal(t, 168*time.Hour, cfg.JWTRefreshTTL)
	assert.Equal(t, "anthropic", cfg.LLMProvider)
	assert.Equal(t, "claude-sonnet-4-6", cfg.LLMModel)
	assert.True(t, cfg.Development)
}

func TestLoad_EmptyServiceName(t *testing.T) {
	t.Parallel()
	_, err := config.Load("")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "serviceName")
}

func TestLoad_InvalidPort(t *testing.T) {
	t.Setenv("PORT", "not-a-number")
	_, err := config.Load("svc")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "PORT")
}

func TestLoad_InvalidJWTExpiry(t *testing.T) {
	t.Setenv("JWT_EXPIRY", "banana")
	_, err := config.Load("svc")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "JWT_EXPIRY")
}

func TestLoad_InvalidJWTRefreshTTL(t *testing.T) {
	t.Setenv("JWT_REFRESH_TTL", "forever")
	_, err := config.Load("svc")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "JWT_REFRESH_TTL")
}

func TestLoad_EnvOverrides(t *testing.T) {
	t.Setenv("PORT", "9090")
	t.Setenv("SERVICE_NAME", "overridden")
	t.Setenv("ENV", "production")
	t.Setenv("NATS_URL", "nats://nats:4222")
	t.Setenv("JWT_EXPIRY", "30m")
	t.Setenv("LLM_PROVIDER", "openai")

	cfg, err := config.Load("svc")
	require.NoError(t, err)

	assert.Equal(t, "overridden", cfg.ServiceName)
	assert.Equal(t, 9090, cfg.Port)
	assert.Equal(t, "production", cfg.Environment)
	assert.Equal(t, "nats://nats:4222", cfg.NATSUrl)
	assert.Equal(t, 30*time.Minute, cfg.JWTExpiry)
	assert.Equal(t, "openai", cfg.LLMProvider)
	assert.False(t, cfg.Development)
}

func TestServiceConfig_Addr(t *testing.T) {
	t.Parallel()
	cfg := config.ServiceConfig{Host: "127.0.0.1", Port: 8080}
	assert.Equal(t, "127.0.0.1:8080", cfg.Addr())
}

func TestServiceConfig_Addr_DefaultHost(t *testing.T) {
	t.Parallel()
	cfg := config.ServiceConfig{Host: "0.0.0.0", Port: 9000}
	assert.Equal(t, "0.0.0.0:9000", cfg.Addr())
}

func TestServiceConfig_IsDevelopment(t *testing.T) {
	t.Parallel()
	t.Run("is dev", func(t *testing.T) {
		t.Parallel()
		assert.True(t, config.ServiceConfig{Development: true}.IsDevelopment())
	})
	t.Run("is prod", func(t *testing.T) {
		t.Parallel()
		assert.False(t, config.ServiceConfig{Development: false}.IsDevelopment())
	})
}
