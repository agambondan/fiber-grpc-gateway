package main

import (
	"os"
	"os/signal"
	"strings"
	"syscall"

	"example.com/hexagonal/calculator/internal/common/config"
	"example.com/hexagonal/calculator/internal/common/logger"
	"example.com/hexagonal/calculator/internal/common/observability"
	"example.com/hexagonal/calculator/internal/transport/middleware"
	"example.com/hexagonal/calculator/internal/transport/httpfiber"
	"example.com/hexagonal/calculator/internal/repository/grpcclient"
	"github.com/gofiber/fiber/v3"
	"go.uber.org/zap"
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

	errCh := make(chan error, 1)
	go func() {
		zap.L().Info("gateway listening", zap.String("addr", cfg.GatewayAddr))
		errCh <- app.Listen(cfg.GatewayAddr)
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	select {
	case err := <-errCh:
		if err != nil {
			zap.L().Error("gateway error", zap.Error(err))
		}
	case <-sigCh:
		zap.L().Info("shutdown signal received")
	}

	if err := app.Shutdown(); err != nil {
		zap.L().Error("gateway shutdown error", zap.Error(err))
	}
}
