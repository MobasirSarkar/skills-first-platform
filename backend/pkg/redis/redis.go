// Package redis provides a thin wrapper around go-redis for session management
// and generic API response caching used across services.
package redis

import (
	"context"
	"errors"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

// Client wraps go-redis with session and cache helpers.
type Client struct {
	rdb *goredis.Client
}

// New creates a Redis client from a URL (e.g. "redis://localhost:6379").
func New(url string) (*Client, error) {
	opt, err := goredis.ParseURL(url)
	if err != nil {
		return nil, err
	}
	return &Client{rdb: goredis.NewClient(opt)}, nil
}

// Ping verifies the connection is alive.
func (c *Client) Ping(ctx context.Context) error {
	return c.rdb.Ping(ctx).Err()
}

// Close shuts down the connection pool.
func (c *Client) Close() error {
	return c.rdb.Close()
}

// SetActiveSession records the active session_id for a user, overwriting any prior value.
// Calling this on a new login invalidates any previous session.
func (c *Client) SetActiveSession(ctx context.Context, userID, sessionID string, ttl time.Duration) error {
	return c.rdb.Set(ctx, sessionKey(userID), sessionID, ttl).Err()
}

// GetActiveSession retrieves the current session_id for a user.
// Returns ("", ErrNoSession) if no active session exists.
func (c *Client) GetActiveSession(ctx context.Context, userID string) (string, error) {
	v, err := c.rdb.Get(ctx, sessionKey(userID)).Result()
	if errors.Is(err, goredis.Nil) {
		return "", ErrNoSession
	}
	return v, err
}

// DeleteActiveSession removes the session record on logout.
func (c *Client) DeleteActiveSession(ctx context.Context, userID string) error {
	return c.rdb.Del(ctx, sessionKey(userID)).Err()
}

// Set stores an arbitrary string value with a TTL.
func (c *Client) Set(ctx context.Context, key, value string, ttl time.Duration) error {
	return c.rdb.Set(ctx, key, value, ttl).Err()
}

// Get retrieves a value. Returns ("", ErrCacheMiss) on miss.
func (c *Client) Get(ctx context.Context, key string) (string, error) {
	v, err := c.rdb.Get(ctx, key).Result()
	if errors.Is(err, goredis.Nil) {
		return "", ErrCacheMiss
	}
	return v, err
}

// Del removes a key.
func (c *Client) Del(ctx context.Context, key string) error {
	return c.rdb.Del(ctx, key).Err()
}

// Sentinel errors for callers to distinguish miss vs real error.
var (
	ErrNoSession = errors.New("redis: no active session")
	ErrCacheMiss = errors.New("redis: cache miss")
)

func sessionKey(userID string) string { return "active_session:" + userID }
