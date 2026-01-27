package cache

import (
	"context"
	"time"
)

// Cache provides a common interface for caching operations.
// This can be implemented by in-memory, Redis, or other backends.
type Cache interface {
	// Get retrieves a value by key. Returns empty string if not found.
	Get(ctx context.Context, key string) (string, error)

	// Set stores a value with optional TTL. If ttl is 0, the key persists indefinitely.
	Set(ctx context.Context, key string, value string, ttl time.Duration) error

	// Incr atomically increments the integer value of a key by 1.
	// If the key does not exist, it is set to 0 before performing the operation.
	Incr(ctx context.Context, key string) (int64, error)

	// Expire sets a timeout on key. After the timeout has expired, the key will be deleted.
	Expire(ctx context.Context, key string, ttl time.Duration) error

	// Delete removes the specified key.
	Delete(ctx context.Context, key string) error

	// Close closes the cache connection.
	Close() error
}
