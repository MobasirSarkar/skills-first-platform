package nats_test

import (
	"testing"

	pkgnats "github.com/skills-first/platform/pkg/nats"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDefaultConfig(t *testing.T) {
	t.Parallel()
	cfg := pkgnats.DefaultConfig("nats://localhost:4222")
	assert.Equal(t, "nats://localhost:4222", cfg.URL)
	assert.Greater(t, cfg.ConnectTimeout.Seconds(), float64(0))
	assert.Greater(t, cfg.MaxReconnects, 0)
}

func TestConnect_EmptyURL(t *testing.T) {
	t.Parallel()
	_, err := pkgnats.Connect(pkgnats.Config{})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "URL")
}

func TestConnect_UnreachableServer(t *testing.T) {
	t.Parallel()
	// Port 1 is closed — should fail quickly.
	_, err := pkgnats.Connect(pkgnats.Config{URL: "nats://localhost:1"})
	require.Error(t, err)
}

func TestStreamConfig_Fields(t *testing.T) {
	t.Parallel()
	cfg := pkgnats.StreamConfig("EVENTS", []string{"events.>"})
	assert.Equal(t, "EVENTS", cfg.Name)
	assert.Equal(t, []string{"events.>"}, cfg.Subjects)
	assert.Greater(t, cfg.MaxAge.Hours(), float64(0))
}

func TestConsumerConfig_Fields(t *testing.T) {
	t.Parallel()
	cfg := pkgnats.ConsumerConfig("EVENTS", "scoring-worker")
	assert.Equal(t, "scoring-worker", cfg.Durable)
	assert.Greater(t, int(cfg.MaxDeliver), 0)
}

func TestNewPublisher_NilConn(t *testing.T) {
	t.Parallel()
	_, err := pkgnats.NewPublisher(nil)
	require.Error(t, err)
}
