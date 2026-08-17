// Package cache wraps Redis as an optional cache-aside layer. Every helper
// here is nil-safe on *Client: when REDIS_URL isn't configured, Connect
// returns a nil client and Get/Set/Delete become no-ops, so callers never
// need to branch on whether caching is enabled.
package cache

import (
	"context"
	"encoding/json"
	"time"

	"github.com/redis/go-redis/v9"
)

type Client struct {
	rdb *redis.Client
}

// Connect returns (nil, nil) when url is empty — caching is optional, not
// required for the app to run.
func Connect(url string) (*Client, error) {
	if url == "" {
		return nil, nil
	}

	opt, err := redis.ParseURL(url)
	if err != nil {
		return nil, err
	}
	rdb := redis.NewClient(opt)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := rdb.Ping(ctx).Err(); err != nil {
		return nil, err
	}

	return &Client{rdb: rdb}, nil
}

func (c *Client) Close() error {
	if c == nil {
		return nil
	}
	return c.rdb.Close()
}

// Get reports (value, true) on a cache hit, (zero, false) on a miss,
// error, or disabled cache.
func Get[T any](ctx context.Context, c *Client, key string) (T, bool) {
	var zero T
	if c == nil {
		return zero, false
	}

	raw, err := c.rdb.Get(ctx, key).Bytes()
	if err != nil {
		return zero, false
	}

	var v T
	if err := json.Unmarshal(raw, &v); err != nil {
		return zero, false
	}
	return v, true
}

func Set(ctx context.Context, c *Client, key string, value any, ttl time.Duration) {
	if c == nil {
		return
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return
	}
	c.rdb.Set(ctx, key, raw, ttl)
}

func Delete(ctx context.Context, c *Client, key string) {
	if c == nil {
		return
	}
	c.rdb.Del(ctx, key)
}
