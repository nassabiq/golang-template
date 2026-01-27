package ratelimit

import (
	"context"
	"log"
	"strings"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"
)

// UnaryServerInterceptor returns a gRPC interceptor that enforces rate limits.
func UnaryServerInterceptor(limiter RateLimiter, configs []EndpointConfig) grpc.UnaryServerInterceptor {
	// Build config map for O(1) lookup
	configMap := make(map[string]EndpointConfig)
	for _, cfg := range configs {
		configMap[cfg.Method] = cfg
	}

	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {

		// Check if this method has rate limiting configured
		cfg, exists := configMap[info.FullMethod]
		if !exists {
			// No rate limit for this method
			return handler(ctx, req)
		}

		// Get client key (usually IP)
		var key string
		if cfg.KeyFunc != nil {
			key = cfg.KeyFunc(ctx)
		} else {
			key = extractClientIP(ctx)
		}

		// Build rate limit key: method:clientIP
		rateLimitKey := info.FullMethod + ":" + key

		// Check rate limit
		allowed, err := limiter.Allow(ctx, rateLimitKey, cfg.Limit, cfg.Window)
		if err != nil {
			// Log error but allow request to proceed (fail-open)
			log.Printf("[RateLimit] error checking rate limit: %v", err)
			return handler(ctx, req)
		}

		if !allowed {
			return nil, status.Error(codes.ResourceExhausted, "rate limit exceeded, please try again later")
		}

		return handler(ctx, req)
	}
}

// extractClientIP extracts the client IP from the gRPC context.
// Checks X-Forwarded-For header first (for proxied requests), then falls back to peer address.
func extractClientIP(ctx context.Context) string {
	// Try to get from metadata (X-Forwarded-For for proxied requests)
	if md, ok := metadata.FromIncomingContext(ctx); ok {
		// Check x-forwarded-for header
		if xff := md.Get("x-forwarded-for"); len(xff) > 0 {
			// X-Forwarded-For can contain multiple IPs, take the first one
			ips := strings.Split(xff[0], ",")
			if len(ips) > 0 {
				return strings.TrimSpace(ips[0])
			}
		}

		// Check x-real-ip header
		if xri := md.Get("x-real-ip"); len(xri) > 0 {
			return strings.TrimSpace(xri[0])
		}
	}

	// Fall back to peer address
	if p, ok := peer.FromContext(ctx); ok {
		// Extract IP from address (format: "ip:port")
		addr := p.Addr.String()
		if idx := strings.LastIndex(addr, ":"); idx != -1 {
			return addr[:idx]
		}
		return addr
	}

	return "unknown"
}
