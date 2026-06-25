package database_test

import (
	"context"
	"testing"

	"github.com/skills-first/platform/pkg/database"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDefaultConfig(t *testing.T) {
	t.Parallel()
	cfg := database.DefaultConfig("postgres://localhost/db")
	assert.Equal(t, "postgres://localhost/db", cfg.URL)
	assert.Greater(t, cfg.MaxConns, int32(0))
	assert.Greater(t, cfg.MinConns, int32(0))
	assert.Greater(t, cfg.ConnMaxLifetime.Seconds(), float64(0))
}

func TestNewPool_EmptyURL(t *testing.T) {
	t.Parallel()
	_, err := database.NewPool(context.Background(), database.Config{})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "URL")
}

func TestNewPool_InvalidURL(t *testing.T) {
	t.Parallel()
	_, err := database.NewPool(context.Background(), database.Config{URL: "not-a-valid-dsn"})
	require.Error(t, err)
}

func TestNewPool_UnreachableHost(t *testing.T) {
	t.Parallel()
	// Port 1 is closed; pool construction should fail with a ping error.
	cfg := database.DefaultConfig("postgres://user:pass@localhost:1/db")
	_, err := database.NewPool(context.Background(), cfg)
	require.Error(t, err)
}

func TestMigrate_EmptyMigrationsDir(t *testing.T) {
	t.Parallel()
	err := database.Migrate(nil, "")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "migrationsDir")
}

func TestMigrateURL_EmptyDatabaseURL(t *testing.T) {
	t.Parallel()
	err := database.MigrateURL("", "/tmp/migrations")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "databaseURL")
}

func TestMigrateURL_EmptyMigrationsDir(t *testing.T) {
	t.Parallel()
	err := database.MigrateURL("postgres://localhost/db", "")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "migrationsDir")
}

func TestMigrateURL_NonExistentDir(t *testing.T) {
	t.Parallel()
	// Should fail trying to open a migration source that doesn't exist.
	err := database.MigrateURL("postgres://localhost/db", "/nonexistent/migrations")
	require.Error(t, err)
}
