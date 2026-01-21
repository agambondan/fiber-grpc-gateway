package main

import (
	"context"
	"net"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"example.com/hexagonal/calculator/internal/common/config"
	"example.com/hexagonal/calculator/internal/common/logger"
	"example.com/hexagonal/calculator/internal/common/observability"
	"example.com/hexagonal/calculator/internal/repository/persistence"
	usecase "example.com/hexagonal/calculator/internal/service/usecase"
	"example.com/hexagonal/calculator/internal/transport/middleware"
	"example.com/hexagonal/calculator/internal/transport/httpfiber"
	"example.com/hexagonal/calculator/internal/transport/grpcserver"
	"example.com/hexagonal/calculator/internal/repository/grpcclient"
	"github.com/gofiber/fiber/v3"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
)

func main() {
	cfg := config.Load()
	logShutdown, err := logger.Init(cfg.LogLevel, cfg.AppName, cfg.AppVersion)
	if err != nil {
		_, _ = os.Stderr.WriteString(err.Error() + "\n")
		os.Exit(1)
	}
	defer logShutdown()
	if err := cfg.Validate(); err != nil {
		zap.L().Fatal("invalid config", zap.Error(err))
	}
	shutdown := observability.Init(cfg.ObservabilityEnabled())
	defer shutdown()

	lis, err := net.Listen("tcp", cfg.GRPCAddr)
	if err != nil {
		zap.L().Fatal("failed to listen", zap.Error(err))
	}

	grpcSrv := grpc.NewServer(grpc.ChainUnaryInterceptor(
		middleware.UnaryServerRequestIDInterceptor(),
		middleware.UnaryServerLoggerInterceptor(),
		middleware.UnaryServerAuthInterceptor(cfg.AuthMode, cfg.AuthAPIKey, cfg.AuthJWTSecret, strings.Split(cfg.AuthPublicMethods, ","), strings.Split(cfg.AuthRequiredMethods, ",")),
		middleware.UnaryServerRateLimitInterceptor(cfg.RateLimitRPS, cfg.RateLimitBurst),
		observability.UnaryServerInterceptor(),
		observability.UnaryServerMetricsInterceptor(),
	))
	healthpb.RegisterHealthServer(grpcSrv, health.NewServer())
	var store persistence.Store
	store, err = persistence.NewSQLiteStore(cfg.SQLiteDSN)
	if err != nil {
		zap.L().Fatal("failed to init sqlite store", zap.Error(err))
	}
	if err := store.Ping(context.Background()); err != nil {
		zap.L().Fatal("sqlite ping failed", zap.Error(err))
	}
	defer func() {
		if err := store.Close(); err != nil {
			zap.L().Error("sqlite close error", zap.Error(err))
		}
	}()
	deps := grpcserver.Deps{}
	calculatorServiceUsecase := usecase.NewCalculatorServiceUsecase(store)
	deps.CalculatorService = calculatorServiceUsecase
	grpcserver.Register(grpcSrv, deps)

	app := fiber.New()
	app.Use(
		middleware.Recover(),
		middleware.RequestID(),
		middleware.Logger(),
		middleware.Auth(cfg.AuthMode, cfg.AuthAPIKey, cfg.AuthJWTSecret, strings.Split(cfg.AuthPublicPaths, ","), strings.Split(cfg.AuthRequiredPaths, ",")),
		middleware.RateLimit(cfg.RateLimitRPS, cfg.RateLimitBurst),
		middleware.CORS(strings.Split(cfg.CORSAllowOrigins, ",")),
	)
	if cfg.ObservabilityEnabled() {
		app.Use(observability.HTTPMetricsMiddleware())
	}
	handler, err := httpfiber.New(cfg.GRPCAddr, grpcclient.Options{
		Timeout:       cfg.GRPCTimeout,
		RetryAttempts: cfg.GRPCRetryAttempts,
		RetryBackoff:  cfg.GRPCRetryBackoff,
	})
	if err != nil {
		zap.L().Fatal("failed to init grpc client", zap.Error(err))
	}
	defer handler.Close()
	handler.Register(app)

	errCh := make(chan error, 2)
	go func() {
		zap.L().Info("grpc server listening", zap.String("addr", lis.Addr().String()))
		errCh <- grpcSrv.Serve(lis)
	}()
	go func() {
		zap.L().Info("gateway listening", zap.String("addr", cfg.GatewayAddr))
		errCh <- app.Listen(cfg.GatewayAddr)
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	select {
	case err := <-errCh:
		if err != nil {
			zap.L().Error("server error", zap.Error(err))
		}
	case <-sigCh:
		zap.L().Info("shutdown signal received")
	}

	grpcSrv.GracefulStop()
	if err := app.Shutdown(); err != nil {
		zap.L().Error("gateway shutdown error", zap.Error(err))
	}
}
