package logger_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/skills-first/platform/pkg/logger"
)

func TestNew(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		cfg     logger.Config
		wantErr bool
	}{
		{
			name: "production config",
			cfg:  logger.Config{Level: logger.InfoLevel, ServiceName: "test-svc"},
		},
		{
			name: "development config",
			cfg:  logger.Config{Level: logger.DebugLevel, Development: true},
		},
		{
			name: "no service name",
			cfg:  logger.Config{Level: logger.WarnLevel},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			l, err := logger.New(tt.cfg)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.NotNil(t, l)
		})
	}
}

func TestFromContext_WithLogger(t *testing.T) {
	t.Parallel()
	l := zap.NewNop()
	ctx := logger.IntoContext(context.Background(), l)
	got := logger.FromContext(ctx)
	assert.Equal(t, l, got)
}

func TestFromContext_NoLogger_ReturnsNop(t *testing.T) {
	t.Parallel()
	// Empty context must never panic; returns a nop logger.
	got := logger.FromContext(context.Background())
	assert.NotNil(t, got)
	// Nop logger must be safe to use — no panic.
	got.Info("this should not panic")
}

func TestIntoContext_Idempotent(t *testing.T) {
	t.Parallel()
	first := zap.NewNop()
	ctx := logger.IntoContext(context.Background(), first)

	second, err := logger.New(logger.Config{Level: logger.InfoLevel})
	require.NoError(t, err)

	// Overwrite with second logger.
	ctx = logger.IntoContext(ctx, second)
	got := logger.FromContext(ctx)
	assert.Equal(t, second, got)
}

func TestWith(t *testing.T) {
	t.Parallel()
	l := zap.NewNop()
	ctx := logger.IntoContext(context.Background(), l)

	// With must not panic and must return a non-nil logger.
	ctx = logger.With(ctx, zap.String("request_id", "abc-123"))
	got := logger.FromContext(ctx)
	assert.NotNil(t, got)
}

func TestWith_NoLoggerInContext(t *testing.T) {
	t.Parallel()
	// With on empty context must not panic — falls back to nop then enriches.
	ctx := logger.With(context.Background(), zap.String("key", "val"))
	got := logger.FromContext(ctx)
	assert.NotNil(t, got)
}
