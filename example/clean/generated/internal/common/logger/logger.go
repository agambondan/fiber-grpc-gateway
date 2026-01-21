package logger

import (
	"context"
	"strings"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type contextKey struct{}

// Init sets the global zap logger.
func Init(level string, app string, version string) (func(), error) {
	cfg := zap.NewProductionConfig()
	cfg.EncoderConfig.TimeKey = "ts"
	cfg.EncoderConfig.LevelKey = "level"
	cfg.EncoderConfig.MessageKey = "msg"
	cfg.EncoderConfig.CallerKey = "caller"
	cfg.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder

	if lvl := strings.ToLower(level); lvl != "" {
		if err := cfg.Level.UnmarshalText([]byte(lvl)); err != nil {
			cfg.Level = zap.NewAtomicLevelAt(zapcore.InfoLevel)
		}
	}

	logger, err := cfg.Build()
	if err != nil {
		return nil, err
	}
	logger = logger.With(zap.String("app", app), zap.String("version", version))
	zap.ReplaceGlobals(logger)
	return func() {
		_ = logger.Sync()
	}, nil
}

// WithContext stores a logger on context.
func WithContext(ctx context.Context, logger *zap.Logger) context.Context {
	if ctx == nil || logger == nil {
		return ctx
	}
	return context.WithValue(ctx, contextKey{}, logger)
}

// FromContext returns the logger from context, or the global logger.
func FromContext(ctx context.Context) *zap.Logger {
	if ctx == nil {
		return zap.L()
	}
	if value := ctx.Value(contextKey{}); value != nil {
		if logger, ok := value.(*zap.Logger); ok {
			return logger
		}
	}
	return zap.L()
}

// RequestFields holds metadata for request-scoped logs.
type RequestFields struct {
	RequestID string
	UserID    string
	Method    string
	TraceID   string
}

// WithRequest returns a logger enriched with request-scoped fields.
func WithRequest(ctx context.Context, fields RequestFields) *zap.Logger {
	logger := FromContext(ctx)
	if fields.RequestID != "" {
		logger = logger.With(zap.String("request_id", fields.RequestID))
	}
	if fields.UserID != "" {
		logger = logger.With(zap.String("user_id", fields.UserID))
	}
	if fields.Method != "" {
		logger = logger.With(zap.String("method", fields.Method))
	}
	if fields.TraceID != "" {
		logger = logger.With(zap.String("trace_id", fields.TraceID))
	}
	return logger
}
