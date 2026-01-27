package ratelimit

import (
	"context"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestMemoryLimiter_Allow tests the in-memory rate limiter
func TestMemoryLimiter_Allow(t *testing.T) {
	limiter := NewMemoryLimiter()
	defer limiter.Close()

	ctx := context.Background()

	tests := []struct {
		name       string
		key        string
		limit      int
		window     time.Duration
		requests   int
		wantPassed int
	}{
		{
			name:       "all requests allowed within limit",
			key:        "test-key-1",
			limit:      5,
			window:     time.Minute,
			requests:   3,
			wantPassed: 3,
		},
		{
			name:       "requests blocked after limit exceeded",
			key:        "test-key-2",
			limit:      3,
			window:     time.Minute,
			requests:   5,
			wantPassed: 3,
		},
		{
			name:       "different keys have separate limits",
			key:        "test-key-3",
			limit:      2,
			window:     time.Minute,
			requests:   2,
			wantPassed: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			passed := 0
			for i := 0; i < tt.requests; i++ {
				allowed, err := limiter.Allow(ctx, tt.key, tt.limit, tt.window)
				if err != nil {
					t.Errorf("Allow() error = %v", err)
					continue
				}
				if allowed {
					passed++
				}
			}

			if passed != tt.wantPassed {
				t.Errorf("Allow() passed = %d, want %d", passed, tt.wantPassed)
			}
		})
	}
}

// TestMemoryLimiter_WindowReset tests that rate limit resets after window expires
func TestMemoryLimiter_WindowReset(t *testing.T) {
	limiter := NewMemoryLimiter()
	defer limiter.Close()

	ctx := context.Background()
	key := "reset-test"
	limit := 2
	window := 100 * time.Millisecond // Short window for testing

	// Use up the limit
	for i := 0; i < limit; i++ {
		allowed, _ := limiter.Allow(ctx, key, limit, window)
		if !allowed {
			t.Errorf("Request %d should be allowed", i+1)
		}
	}

	// This should be blocked
	allowed, _ := limiter.Allow(ctx, key, limit, window)
	if allowed {
		t.Error("Request should be blocked after limit exceeded")
	}

	// Wait for window to expire
	time.Sleep(window + 10*time.Millisecond)

	// Now should be allowed again
	allowed, _ = limiter.Allow(ctx, key, limit, window)
	if !allowed {
		t.Error("Request should be allowed after window reset")
	}
}

// mockRateLimiter is a test double for RateLimiter
type mockRateLimiter struct {
	allowFunc func(ctx context.Context, key string, limit int, window time.Duration) (bool, error)
}

func (m *mockRateLimiter) Allow(ctx context.Context, key string, limit int, window time.Duration) (bool, error) {
	if m.allowFunc != nil {
		return m.allowFunc(ctx, key, limit, window)
	}
	return true, nil
}

// TestUnaryServerInterceptor tests the gRPC interceptor
func TestUnaryServerInterceptor(t *testing.T) {
	tests := []struct {
		name        string
		method      string
		allowResult bool
		wantCode    codes.Code
	}{
		{
			name:        "unconfigured method passes through",
			method:      "/some.v1.Service/UnconfiguredMethod",
			allowResult: true, // shouldn't matter
			wantCode:    codes.OK,
		},
		{
			name:        "configured method allowed",
			method:      "/auth.v1.AuthService/Login",
			allowResult: true,
			wantCode:    codes.OK,
		},
		{
			name:        "configured method rate limited",
			method:      "/auth.v1.AuthService/Login",
			allowResult: false,
			wantCode:    codes.ResourceExhausted,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			limiter := &mockRateLimiter{
				allowFunc: func(ctx context.Context, key string, limit int, window time.Duration) (bool, error) {
					return tt.allowResult, nil
				},
			}

			configs := DefaultEndpointConfigs()
			interceptor := UnaryServerInterceptor(limiter, configs)

			info := &grpc.UnaryServerInfo{
				FullMethod: tt.method,
			}

			handler := func(ctx context.Context, req interface{}) (interface{}, error) {
				return "success", nil
			}

			resp, err := interceptor(context.Background(), nil, info, handler)

			if tt.wantCode == codes.OK {
				if err != nil {
					t.Errorf("expected no error, got %v", err)
				}
				if resp != "success" {
					t.Errorf("expected 'success', got %v", resp)
				}
			} else {
				if err == nil {
					t.Error("expected error, got nil")
				} else {
					st, ok := status.FromError(err)
					if !ok {
						t.Errorf("expected gRPC status error, got %v", err)
					} else if st.Code() != tt.wantCode {
						t.Errorf("expected code %v, got %v", tt.wantCode, st.Code())
					}
				}
			}
		})
	}
}

// TestDefaultEndpointConfigs verifies default configurations
func TestDefaultEndpointConfigs(t *testing.T) {
	configs := DefaultEndpointConfigs()

	expectedMethods := []string{
		"/auth.v1.AuthService/Login",
		"/auth.v1.AuthService/ForgotPassword",
		"/auth.v1.AuthService/ResetPassword",
	}

	if len(configs) != len(expectedMethods) {
		t.Errorf("expected %d configs, got %d", len(expectedMethods), len(configs))
	}

	configMap := make(map[string]EndpointConfig)
	for _, cfg := range configs {
		configMap[cfg.Method] = cfg
	}

	for _, method := range expectedMethods {
		if _, ok := configMap[method]; !ok {
			t.Errorf("expected config for method %s", method)
		}
	}

	// Verify Login config
	if cfg, ok := configMap["/auth.v1.AuthService/Login"]; ok {
		if cfg.Limit != 5 {
			t.Errorf("Login limit expected 5, got %d", cfg.Limit)
		}
		if cfg.Window != 15*time.Minute {
			t.Errorf("Login window expected 15m, got %v", cfg.Window)
		}
	}
}
