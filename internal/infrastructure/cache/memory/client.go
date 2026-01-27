package memory

import (
	"context"
	"strconv"
	"sync"
	"time"
)

// item represents a cached item with expiration.
type item struct {
	value     string
	expiresAt time.Time
}

// Client is an in-memory cache implementation.
// Suitable for development and single-instance deployments.
type Client struct {
	mu    sync.RWMutex
	items map[string]item
	stop  chan struct{}
}

// NewClient creates a new in-memory cache client.
func NewClient() *Client {
	c := &Client{
		items: make(map[string]item),
		stop:  make(chan struct{}),
	}

	// Start background cleanup goroutine
	go c.cleanup()

	return c
}

// cleanup periodically removes expired items.
func (c *Client) cleanup() {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			c.deleteExpired()
		case <-c.stop:
			return
		}
	}
}

// deleteExpired removes all expired items.
func (c *Client) deleteExpired() {
	c.mu.Lock()
	defer c.mu.Unlock()

	now := time.Now()
	for key, item := range c.items {
		if !item.expiresAt.IsZero() && now.After(item.expiresAt) {
			delete(c.items, key)
		}
	}
}

// Get retrieves a value by key.
func (c *Client) Get(ctx context.Context, key string) (string, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	item, exists := c.items[key]
	if !exists {
		return "", nil
	}

	// Check expiration
	if !item.expiresAt.IsZero() && time.Now().After(item.expiresAt) {
		return "", nil
	}

	return item.value, nil
}

// Set stores a value with optional TTL.
func (c *Client) Set(ctx context.Context, key string, value string, ttl time.Duration) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	var expiresAt time.Time
	if ttl > 0 {
		expiresAt = time.Now().Add(ttl)
	}

	c.items[key] = item{
		value:     value,
		expiresAt: expiresAt,
	}

	return nil
}

// Incr atomically increments the integer value of a key.
func (c *Client) Incr(ctx context.Context, key string) (int64, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	existing, exists := c.items[key]

	var currentVal int64
	if exists && (existing.expiresAt.IsZero() || time.Now().Before(existing.expiresAt)) {
		parsed, err := strconv.ParseInt(existing.value, 10, 64)
		if err != nil {
			currentVal = 0
		} else {
			currentVal = parsed
		}
	}

	newVal := currentVal + 1

	// Preserve existing expiration
	var expiresAt time.Time
	if exists {
		expiresAt = existing.expiresAt
	}

	c.items[key] = item{
		value:     strconv.FormatInt(newVal, 10),
		expiresAt: expiresAt,
	}

	return newVal, nil
}

// Expire sets a timeout on key.
func (c *Client) Expire(ctx context.Context, key string, ttl time.Duration) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	existing, exists := c.items[key]
	if !exists {
		return nil
	}

	c.items[key] = item{
		value:     existing.value,
		expiresAt: time.Now().Add(ttl),
	}

	return nil
}

// Delete removes the specified key.
func (c *Client) Delete(ctx context.Context, key string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	delete(c.items, key)
	return nil
}

// Close stops the cleanup goroutine.
func (c *Client) Close() error {
	close(c.stop)
	return nil
}
