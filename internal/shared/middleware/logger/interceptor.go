package logger

import (
	"context"
	"log/slog"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func UnaryServerInterceptor(logger *slog.Logger) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		start := time.Now()

		resp, err := handler(ctx, req)

		duration := time.Since(start)
		code := status.Code(err)

		logAttr := []slog.Attr{
			slog.String("method", info.FullMethod),
			slog.Duration("duration", duration),
			slog.String("code", code.String()),
		}

		if err != nil {
			logAttr = append(logAttr, slog.String("error", err.Error()))
			if code == codes.Internal || code == codes.Unknown {
				logger.LogAttrs(ctx, slog.LevelError, "gRPC Request Failed", logAttr...)
			} else {
				logger.LogAttrs(ctx, slog.LevelWarn, "gRPC Request Completed with Error", logAttr...)
			}
		} else {
			logger.LogAttrs(ctx, slog.LevelInfo, "gRPC Request Completed", logAttr...)
		}

		return resp, err
	}
}
