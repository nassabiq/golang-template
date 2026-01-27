package ratelimit

import (
	"context"
	"strconv"
	"sync"
	"time"
)

// entry holds the count and window expiration for a rate limit key.
type entry struct {
	count     int
	expiresAt time.Time
}

// MemoryLimiter is an in-memory rate limiter using sliding window.
type MemoryLimiter struct {
	mu      sync.RWMutex
	entries map[string]*entry
	stop    chan struct{}
}

// NewMemoryLimiter creates a new in-memory rate limiter.
func NewMemoryLimiter() *MemoryLimiter {
	m := &MemoryLimiter{
		entries: make(map[string]*entry),
		stop:    make(chan struct{}),
	}

	// Start background cleanup
	go m.cleanup()

	return m
}

// cleanup periodically removes expired entries.
func (m *MemoryLimiter) cleanup() {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			m.deleteExpired()
		case <-m.stop:
			return
		}
	}
}

// deleteExpired removes all expired entries.
func (m *MemoryLimiter) deleteExpired() {
	m.mu.Lock()
	defer m.mu.Unlock()

	now := time.Now()
	for key, e := range m.entries {
		if now.After(e.expiresAt) {
			delete(m.entries, key)
		}
	}
}

// Allow checks if a request is allowed based on the rate limit.
func (m *MemoryLimiter) Allow(ctx context.Context, key string, limit int, window time.Duration) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	now := time.Now()

	e, exists := m.entries[key]
	if !exists || now.After(e.expiresAt) {
		// New window
		m.entries[key] = &entry{
			count:     1,
			expiresAt: now.Add(window),
		}
		return true, nil
	}

	// Within window
	if e.count >= limit {
		return false, nil
	}

	e.count++
	return true, nil
}

// Close stops the cleanup goroutine.
func (m *MemoryLimiter) Close() {
	close(m.stop)
}

// buildKey creates a composite key from prefix and window.
func buildKey(prefix string, window time.Duration) string {
	// Use fixed window based on current time
	windowStart := time.Now().Truncate(window).Unix()
	return prefix + ":" + strconv.FormatInt(windowStart, 10)
}
