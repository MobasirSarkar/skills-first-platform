package telemetry_test

import (
	"context"
	"testing"

	"github.com/skills-first/platform/pkg/telemetry"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInit_MissingServiceName(t *testing.T) {
	t.Parallel()
	_, err := telemetry.Init(context.Background(), telemetry.Config{
		OTelEndpoint: "localhost:4317",
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "ServiceName")
}

func TestInit_MissingEndpoint(t *testing.T) {
	t.Parallel()
	_, err := telemetry.Init(context.Background(), telemetry.Config{
		ServiceName: "test-svc",
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "OTelEndpoint")
}

func TestInit_UnreachableEndpoint(t *testing.T) {
	t.Parallel()
	// Dial itself is lazy (gRPC non-blocking) but the OTLP client creation
	// should still succeed; the error surfaces on first export attempt, not Init.
	// We just check Init doesn't panic and returns a shutdown func.
	shutdown, err := telemetry.Init(context.Background(), telemetry.Config{
		ServiceName:  "test-svc",
		OTelEndpoint: "localhost:14317",
	})
	// Init may succeed (gRPC lazy dial) or fail depending on platform/config.
	// Either outcome is acceptable — we just verify no panic.
	if err == nil {
		require.NotNil(t, shutdown)
		// Shutdown with a quick context — expect it to fail gracefully.
		ctx, cancel := context.WithTimeout(context.Background(), 0)
		cancel()
		_ = shutdown(ctx) // don't assert; export will fail due to unreachable endpoint.
	}
}

func TestInit_CancelledContext(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // pre-cancel

	// Cancelled context may cause Init to fail or succeed with lazy dial.
	// Either way must not panic.
	_, _ = telemetry.Init(ctx, telemetry.Config{
		ServiceName:  "test-svc",
		OTelEndpoint: "localhost:14317",
	})
}
