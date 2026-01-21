package middleware

import (
	"context"
	"strings"
	"time"

	"example.com/hexagonal/calculator/internal/common/logger"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type requestIDKey struct{}

// UnaryServerRequestIDInterceptor ensures request IDs are available on context.
func UnaryServerRequestIDInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		requestID := ""
		if md, ok := metadata.FromIncomingContext(ctx); ok {
			if values := md.Get("x-request-id"); len(values) > 0 {
				requestID = values[0]
			}
		}
		if requestID == "" {
			requestID = "grpc-" + time.Now().Format("20060102150405.000000000")
		}
		reqLogger := logger.WithRequest(ctx, logger.RequestFields{
			RequestID: requestID,
			UserID:    getMetadataValue(ctx, "x-user-id"),
			Method:    info.FullMethod,
			TraceID:   getMetadataValue(ctx, "traceparent"),
		}).With(zap.String("grpc.method", info.FullMethod))
		ctx = logger.WithContext(ctx, reqLogger)
		ctx = context.WithValue(ctx, requestIDKey{}, requestID)
		return handler(ctx, req)
	}
}

// UnaryServerLoggerInterceptor logs gRPC requests.
func UnaryServerLoggerInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		start := time.Now()
		resp, err := handler(ctx, req)
		code := status.Code(err)
		requestID := RequestIDFromContext(ctx)
		logger.FromContext(ctx).Info("grpc request",
			zap.String("grpc.method", info.FullMethod),
			zap.String("grpc.code", code.String()),
			zap.Int64("grpc.duration_ms", time.Since(start).Milliseconds()),
			zap.String("request_id", requestID),
			zap.Error(err),
		)
		return resp, err
	}
}

// UnaryServerAuthInterceptor enforces API key or JWT authentication.
func UnaryServerAuthInterceptor(mode, apiKey, jwtSecret string, publicMethods []string, requiredMethods []string) grpc.UnaryServerInterceptor {
	public := normalizeOrigins(publicMethods)
	required := normalizeOrigins(requiredMethods)
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "", "none":
		return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
			return handler(ctx, req)
		}
	case "apikey":
		return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
			if !requiresAuthMethod(public, required, info.FullMethod) {
				return handler(ctx, req)
			}
			if apiKey == "" || getMetadataValue(ctx, "x-api-key") != apiKey {
				return nil, status.Error(codes.Unauthenticated, "unauthorized")
			}
			return handler(ctx, req)
		}
	case "jwt":
		return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
			if !requiresAuthMethod(public, required, info.FullMethod) {
				return handler(ctx, req)
			}
			token := strings.TrimSpace(getMetadataValue(ctx, "authorization"))
			token = strings.TrimPrefix(token, "Bearer ")
			token = strings.TrimPrefix(token, "bearer ")
			if token == "" || jwtSecret == "" || !validateJWT(token, jwtSecret) {
				return nil, status.Error(codes.Unauthenticated, "unauthorized")
			}
			return handler(ctx, req)
		}
	default:
		return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
			return handler(ctx, req)
		}
	}
}

// UnaryServerRateLimitInterceptor limits gRPC requests.
func UnaryServerRateLimitInterceptor(rps float64, burst int, keyOrder string) grpc.UnaryServerInterceptor {
	limiter := newKeyedLimiter(rps, burst)
	if limiter == nil {
		return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
			return handler(ctx, req)
		}
	}
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		if !limiter.allow(rateLimitKeyFromContext(ctx, keyOrder)) {
			return nil, status.Error(codes.ResourceExhausted, "rate limit exceeded")
		}
		return handler(ctx, req)
	}
}

// RequestIDFromContext returns request ID from context.
func RequestIDFromContext(ctx context.Context) string {
	if value := ctx.Value(requestIDKey{}); value != nil {
		if id, ok := value.(string); ok {
			return id
		}
	}
	return ""
}

func getMetadataValue(ctx context.Context, key string) string {
	if md, ok := metadata.FromIncomingContext(ctx); ok {
		if values := md.Get(key); len(values) > 0 {
			return values[0]
		}
	}
	return ""
}

func isPublicMethod(methods []string, current string) bool {
	if current == "" {
		return false
	}
	for _, method := range methods {
		if method == current {
			return true
		}
	}
	return false
}

func requiresAuthMethod(public []string, required []string, current string) bool {
	if len(required) > 0 {
		return isPublicMethod(required, current)
	}
	return !isPublicMethod(public, current)
}

func rateLimitKeyFromContext(ctx context.Context, order string) string {
	keys := splitComma(order)
	if len(keys) == 0 {
		keys = []string{"x-api-key", "authorization", "global"}
	}
	for _, key := range keys {
		switch strings.ToLower(key) {
		case "x-api-key", "api-key", "apikey":
			if apiKey := getMetadataValue(ctx, "x-api-key"); apiKey != "" {
				return "apikey:" + apiKey
			}
		case "authorization", "auth":
			if auth := getMetadataValue(ctx, "authorization"); auth != "" {
				return "auth:" + auth
			}
		case "global":
			return "global"
		}
	}
	return "global"
}
