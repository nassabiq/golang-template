package ratelimit

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

// RedisLimiter is a Redis-based rate limiter using atomic operations.
type RedisLimiter struct {
	client *redis.Client
	prefix string
}

// NewRedisLimiter creates a new Redis-based rate limiter.
func NewRedisLimiter(client *redis.Client, prefix string) *RedisLimiter {
	if prefix == "" {
		prefix = "ratelimit"
	}
	return &RedisLimiter{
		client: client,
		prefix: prefix,
	}
}

// Allow checks if a request is allowed based on the rate limit.
// Uses Redis INCR with EXPIRE for atomic rate limiting.
func (r *RedisLimiter) Allow(ctx context.Context, key string, limit int, window time.Duration) (bool, error) {
	fullKey := r.prefix + ":" + key

	// Use Lua script for atomic increment + expire
	script := redis.NewScript(`
		local current = redis.call("INCR", KEYS[1])
		if current == 1 then
			redis.call("EXPIRE", KEYS[1], ARGV[1])
		end
		return current
	`)

	windowSeconds := int(window.Seconds())
	result, err := script.Run(ctx, r.client, []string{fullKey}, windowSeconds).Int64()
	if err != nil {
		return false, err
	}

	return result <= int64(limit), nil
}
