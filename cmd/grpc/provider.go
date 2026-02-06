package main

import (
	"database/sql"
	"log"
	"log/slog"
	"os"

	"github.com/google/wire"
	"github.com/nats-io/nats.go"

	appConfig "github.com/nassabiq/golang-template/internal/shared/config"
	"github.com/nassabiq/golang-template/internal/shared/database"
	"github.com/nassabiq/golang-template/internal/shared/helper"
	"github.com/nassabiq/golang-template/internal/shared/logger"
	loggerMiddleware "github.com/nassabiq/golang-template/internal/shared/middleware/logger"
	"github.com/nassabiq/golang-template/internal/shared/transaction"

	authModule "github.com/nassabiq/golang-template/internal/modules/auth"
	"github.com/nassabiq/golang-template/internal/modules/auth/event"
	authHandler "github.com/nassabiq/golang-template/internal/modules/auth/handler"
	authUsecase "github.com/nassabiq/golang-template/internal/modules/auth/usecase"
	authctx "github.com/nassabiq/golang-template/internal/shared/middleware/auth"
	"github.com/nassabiq/golang-template/internal/shared/middleware/ratelimit"
	authpb "github.com/nassabiq/golang-template/proto/auth"

	userModule "github.com/nassabiq/golang-template/internal/modules/user"
	userHandler "github.com/nassabiq/golang-template/internal/modules/user/handler"
	userUsecase "github.com/nassabiq/golang-template/internal/modules/user/usecase"
	userpb "github.com/nassabiq/golang-template/proto/user"

	redisCache "github.com/nassabiq/golang-template/internal/infrastructure/cache/redis"
	"github.com/nassabiq/golang-template/internal/infrastructure/messaging"
	natsInfra "github.com/nassabiq/golang-template/internal/infrastructure/messaging/nats"
	"github.com/nassabiq/golang-template/internal/infrastructure/token"

	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

// ProviderSet is the main set of providers for the application
var ProviderSet = wire.NewSet(
	appConfig.Load,
	ProvideDatabase,
	ProvideRateLimiter,
	ProvideJWTVerifier,
	ProvideNATSConnection,
	ProvideJetStream,
	ProvideAuthPublisher,

	// Infrastructure / Helpers
	ProvideLogger,
	wire.Struct(new(helper.BcryptHasher), "*"),
	wire.Bind(new(authUsecase.PasswordHasher), new(*helper.BcryptHasher)),
	wire.Bind(new(userUsecase.PasswordHasher), new(*helper.BcryptHasher)),

	wire.Struct(new(helper.UUIDGenerator), "*"),
	wire.Bind(new(helper.UUIDGeneratorInterface), new(*helper.UUIDGenerator)),

	ProvideTokenService,

	transaction.NewTxManager,
	wire.Bind(new(authUsecase.TxManager), new(*transaction.TxManager)),

	// Modules
	authModule.ProviderSet,
	userModule.ProviderSet,

	// Server
	ProvideGRPCServer,
	ProvideApp,
)

func ProvideLogger() *slog.Logger {
	// You might want to load level from config, default "info"
	logLevel := os.Getenv("LOG_LEVEL")
	if logLevel == "" {
		logLevel = "info"
	}
	return logger.New(logLevel)
}

func ProvideDatabase(cfg *appConfig.Config) *sql.DB {
	return database.NewPostgres(cfg.DatabaseUrl)
}

func ProvideRateLimiter(cfg *appConfig.Config) (ratelimit.RateLimiter, func(), error) {
	var limiter ratelimit.RateLimiter
	cleanup := func() {}

	if cfg.RedisURL != "" {
		redisClient, err := redisCache.NewConnection(redisCache.Config{URL: cfg.RedisURL})
		if err != nil {
			log.Printf("⚠️  Failed to connect to Redis, using in-memory rate limiter: %v", err)
			limiter = ratelimit.NewMemoryLimiter()
		} else {
			log.Println("✅ Connected to Redis for rate limiting")
			limiter = ratelimit.NewRedisLimiter(redisClient.Raw(), "ratelimit")
			cleanup = func() { redisClient.Close() }
		}
	} else {
		log.Println("ℹ️  REDIS_URL not set, using in-memory rate limiter")
		limiter = ratelimit.NewMemoryLimiter()
	}

	return limiter, cleanup, nil
}

func ProvideJWTVerifier() *authctx.JWTVerifier {
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		log.Fatal("JWT_SECRET is required")
	}
	return authctx.NewJWTVerifier(jwtSecret)
}

func ProvideTokenService() authUsecase.TokenService {
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		log.Fatal("JWT_SECRET is required")
	}
	return token.NewService(jwtSecret)
}

func ProvideNATSConnection(cfg *appConfig.Config) (*nats.Conn, func(), error) {
	nc, err := natsInfra.NewNatsConnection(cfg.NatsURL)
	if err != nil {
		return nil, nil, err
	}
	cleanup := func() { nc.Close() }
	return nc, cleanup, nil
}

func ProvideJetStream(nc *nats.Conn) (messaging.EventBus, error) {
	bus, err := natsInfra.NewJetStreamBus(nc)
	if err != nil {
		return nil, err
	}
	return bus, nil
}

func ProvideAuthPublisher(bus messaging.EventBus) *event.Publisher {
	return event.NewAuthPublisher(bus)
}

func ProvideGRPCServer(
	log *slog.Logger,
	rateLimiter ratelimit.RateLimiter,
	jwtVerifier *authctx.JWTVerifier,
) *grpc.Server {
	rateLimitConfigs := ratelimit.DefaultEndpointConfigs()

	grpcServer := grpc.NewServer(
		grpc.StatsHandler(otelgrpc.NewServerHandler()),
		grpc.ChainUnaryInterceptor(
			loggerMiddleware.UnaryServerInterceptor(log),
			ratelimit.UnaryServerInterceptor(rateLimiter, rateLimitConfigs),
			authctx.UnaryServerInterceptor(jwtVerifier),
		),
	)

	reflection.Register(grpcServer)

	return grpcServer
}

type App struct {
	GRPCServer *grpc.Server
	Config     *appConfig.Config
	Logger     *slog.Logger
}

func ProvideApp(
	server *grpc.Server,
	cfg *appConfig.Config,
	log *slog.Logger,
	authHandler *authHandler.AuthHandler,
	userHandler *userHandler.UserHandler,
) *App {
	authpb.RegisterAuthServiceServer(server, authHandler)
	userpb.RegisterUserServiceServer(server, userHandler)

	return &App{
		GRPCServer: server,
		Config:     cfg,
		Logger:     log,
	}
}
