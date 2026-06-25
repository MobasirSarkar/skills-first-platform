// Package database provides a shared pgx connection pool and migration runner.
package database

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file" // file source driver
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
)

const (
	defaultMaxConns     = 25
	defaultMinConns     = 2
	defaultConnLifetime = 30 * time.Minute
	defaultConnIdleTime = 5 * time.Minute
	defaultConnTimeout  = 5 * time.Second
)

// Config holds database connection settings.
type Config struct {
	URL             string
	MaxConns        int32
	MinConns        int32
	ConnMaxLifetime time.Duration
	ConnMaxIdleTime time.Duration
	ConnectTimeout  time.Duration
}

// DefaultConfig returns sensible pool defaults.
func DefaultConfig(url string) Config {
	return Config{
		URL:             url,
		MaxConns:        defaultMaxConns,
		MinConns:        defaultMinConns,
		ConnMaxLifetime: defaultConnLifetime,
		ConnMaxIdleTime: defaultConnIdleTime,
		ConnectTimeout:  defaultConnTimeout,
	}
}

// NewPool constructs a pgx connection pool from cfg.
// The caller must call pool.Close() when done.
func NewPool(ctx context.Context, cfg Config) (*pgxpool.Pool, error) {
	if cfg.URL == "" {
		return nil, fmt.Errorf("database.NewPool: URL must not be empty")
	}

	poolCfg, err := pgxpool.ParseConfig(cfg.URL)
	if err != nil {
		return nil, fmt.Errorf("database.NewPool: parse config: %w", err)
	}

	if cfg.MaxConns > 0 {
		poolCfg.MaxConns = cfg.MaxConns
	}
	if cfg.MinConns > 0 {
		poolCfg.MinConns = cfg.MinConns
	}
	if cfg.ConnMaxLifetime > 0 {
		poolCfg.MaxConnLifetime = cfg.ConnMaxLifetime
	}
	if cfg.ConnMaxIdleTime > 0 {
		poolCfg.MaxConnIdleTime = cfg.ConnMaxIdleTime
	}
	if cfg.ConnectTimeout > 0 {
		poolCfg.ConnConfig.ConnectTimeout = cfg.ConnectTimeout
	}

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, fmt.Errorf("database.NewPool: connect: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, cfg.ConnectTimeout)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("database.NewPool: ping: %w", err)
	}

	return pool, nil
}

// Migrate runs all pending UP migrations from migrationsDir against the pool.
// migrationsDir must point to a directory containing golang-migrate SQL files.
func Migrate(pool *pgxpool.Pool, migrationsDir string) error {
	if migrationsDir == "" {
		return fmt.Errorf("database.Migrate: migrationsDir must not be empty")
	}

	// stdlib bridge gives us a *sql.DB from the pgx pool.
	db := stdlib.OpenDBFromPool(pool)
	defer db.Close()

	if err := migrateDB(db, migrationsDir); err != nil {
		return fmt.Errorf("database.Migrate: %w", err)
	}
	return nil
}

func migrateDB(db *sql.DB, migrationsDir string) error {
	driver, err := postgres.WithInstance(db, &postgres.Config{})
	if err != nil {
		return fmt.Errorf("create postgres driver: %w", err)
	}

	m, err := migrate.NewWithDatabaseInstance(
		"file://"+migrationsDir,
		"postgres",
		driver,
	)
	if err != nil {
		return fmt.Errorf("create migrator: %w", err)
	}

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("apply migrations: %w", err)
	}
	return nil
}

// MigrateURL runs migrations using a DSN string directly.
// Convenience wrapper for testing / scripts that don't have a pool.
func MigrateURL(databaseURL, migrationsDir string) error {
	if databaseURL == "" {
		return fmt.Errorf("database.MigrateURL: databaseURL must not be empty")
	}
	if migrationsDir == "" {
		return fmt.Errorf("database.MigrateURL: migrationsDir must not be empty")
	}

	m, err := migrate.New("file://"+migrationsDir, databaseURL)
	if err != nil {
		return fmt.Errorf("database.MigrateURL: create migrator: %w", err)
	}

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("database.MigrateURL: apply migrations: %w", err)
	}
	return nil
}
