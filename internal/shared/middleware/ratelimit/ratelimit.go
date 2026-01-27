package ratelimit

import (
	"context"
	"time"
)

// RateLimiter defines the interface for rate limiting operations.
type RateLimiter interface {
	// Allow checks if a request is allowed based on the rate limit.
	// Returns true if allowed, false if rate limit exceeded.
	// The key is typically based on IP address or user identifier.
	Allow(ctx context.Context, key string, limit int, window time.Duration) (bool, error)
}

// EndpointConfig defines rate limit configuration for a specific gRPC method.
type EndpointConfig struct {
	// Method is the full gRPC method name (e.g., "/auth.v1.AuthService/Login")
	Method string

	// Limit is the maximum number of requests allowed within the window.
	Limit int

	// Window is the time duration for the rate limit window.
	Window time.Duration

	// KeyFunc extracts the rate limit key from the context.
	// Typically extracts client IP address.
	// If nil, defaults to extracting from "x-forwarded-for" or peer address.
	KeyFunc func(ctx context.Context) string
}

// DefaultEndpointConfigs returns the default rate limit configurations for auth endpoints.
func DefaultEndpointConfigs() []EndpointConfig {
	return []EndpointConfig{
		{
			Method: "/auth.v1.AuthService/Login",
			Limit:  5,
			Window: 15 * time.Minute,
		},
		{
			Method: "/auth.v1.AuthService/ForgotPassword",
			Limit:  3,
			Window: time.Hour,
		},
		{
			Method: "/auth.v1.AuthService/ResetPassword",
			Limit:  5,
			Window: 15 * time.Minute,
		},
	}
}
