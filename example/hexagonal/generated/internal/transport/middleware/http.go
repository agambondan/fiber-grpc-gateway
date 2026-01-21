package middleware

import (
	"crypto/rand"
	"encoding/hex"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"example.com/hexagonal/calculator/internal/common/logger"
	"go.uber.org/zap"
)

// Recover shields the server from panics.
func Recover() fiber.Handler {
	return func(c fiber.Ctx) error {
		defer func() {
			if rec := recover(); rec != nil {
				requestLogger(c).Error("panic recovered", zap.Any("recover", rec))
				_ = c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
					"error": "internal server error",
				})
			}
		}()
		return c.Next()
	}
}

// RequestID ensures every request has a request ID.
func RequestID() fiber.Handler {
	return func(c fiber.Ctx) error {
		requestID := c.Get("x-request-id")
		if requestID == "" {
			requestID = newRequestID()
			c.Set("x-request-id", requestID)
		}
		c.Locals("request_id", requestID)
		reqLogger := logger.WithRequest(c.Context(), logger.RequestFields{
			RequestID: requestID,
			UserID:    c.Get("x-user-id"),
			Method:    c.Method(),
			TraceID:   c.Get("traceparent"),
		})
		c.Locals("logger", reqLogger)
		return c.Next()
	}
}

// Logger logs basic request information.
func Logger() fiber.Handler {
	return func(c fiber.Ctx) error {
		start := time.Now()
		err := c.Next()
		requestID := requestIDFromLocals(c)
		reqLogger := requestLogger(c)
		status := c.Response().StatusCode()
		reqLogger.Info("http request",
			zap.String("http.method", c.Method()),
			zap.String("http.path", c.Path()),
			zap.Int("http.status_code", status),
			zap.Int64("http.duration_ms", time.Since(start).Milliseconds()),
			zap.String("request_id", requestID),
		)
		return err
	}
}

// CORS applies a minimal CORS policy.
func CORS(allowedOrigins []string) fiber.Handler {
	allowed := normalizeOrigins(allowedOrigins)
	allowAll := len(allowed) == 0
	for _, origin := range allowed {
		if origin == "*" {
			allowAll = true
			break
		}
	}
	return func(c fiber.Ctx) error {
		origin := c.Get("Origin")
		if origin != "" {
			if allowAll || containsOrigin(allowed, origin) {
				c.Set("Access-Control-Allow-Origin", origin)
				c.Set("Vary", "Origin")
			}
			c.Set("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
			c.Set("Access-Control-Allow-Headers", "Content-Type,Authorization,X-Request-Id,Traceparent")
			c.Set("Access-Control-Allow-Credentials", "true")
		}
		if c.Method() == fiber.MethodOptions {
			return c.SendStatus(fiber.StatusNoContent)
		}
		return c.Next()
	}
}

// RateLimit limits incoming HTTP requests.
func RateLimit(rps float64, burst int) fiber.Handler {
	limiter := newKeyedLimiter(rps, burst)
	if limiter == nil {
		return func(c fiber.Ctx) error {
			return c.Next()
		}
	}
	return func(c fiber.Ctx) error {
		key := rateLimitKey(c)
		if !limiter.allow(key) {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"error": "rate limit exceeded",
			})
		}
		return c.Next()
	}
}

// Auth enforces API key or JWT validation.
func Auth(mode, apiKey, jwtSecret string, publicPaths []string, requiredPaths []string) fiber.Handler {
	public := normalizeOrigins(publicPaths)
	required := normalizeOrigins(requiredPaths)
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "", "none":
		return func(c fiber.Ctx) error {
			return c.Next()
		}
	case "apikey":
		return func(c fiber.Ctx) error {
			if !requiresAuthPath(public, required, c.Path()) {
				return c.Next()
			}
			if apiKey == "" {
				return unauthorized(c)
			}
			if c.Get("x-api-key") != apiKey {
				return unauthorized(c)
			}
			return c.Next()
		}
	case "jwt":
		return func(c fiber.Ctx) error {
			if !requiresAuthPath(public, required, c.Path()) {
				return c.Next()
			}
			token := strings.TrimSpace(c.Get("authorization"))
			token = strings.TrimPrefix(token, "Bearer ")
			token = strings.TrimPrefix(token, "bearer ")
			if token == "" || jwtSecret == "" || !validateJWT(token, jwtSecret) {
				return unauthorized(c)
			}
			return c.Next()
		}
	default:
		return func(c fiber.Ctx) error {
			return c.Next()
		}
	}
}

func normalizeOrigins(origins []string) []string {
	out := make([]string, 0, len(origins))
	for _, origin := range origins {
		value := strings.TrimSpace(origin)
		if value != "" {
			out = append(out, value)
		}
	}
	return out
}

func containsOrigin(origins []string, origin string) bool {
	for _, value := range origins {
		if value == origin {
			return true
		}
	}
	return false
}

func newRequestID() string {
	var buf [16]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return "req-" + time.Now().Format("20060102150405.000000000")
	}
	return hex.EncodeToString(buf[:])
}

func unauthorized(c fiber.Ctx) error {
	return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
		"error": "unauthorized",
	})
}

func isPublicPath(paths []string, current string) bool {
	if current == "" {
		return false
	}
	for _, path := range paths {
		if path == current {
			return true
		}
	}
	return false
}

func requiresAuthPath(public []string, required []string, current string) bool {
	if len(required) > 0 {
		return isPublicPath(required, current)
	}
	return !isPublicPath(public, current)
}

func rateLimitKey(c fiber.Ctx) string {
	if apiKey := c.Get("x-api-key"); apiKey != "" {
		return "apikey:" + apiKey
	}
	if auth := c.Get("authorization"); auth != "" {
		return "auth:" + auth
	}
	return "ip:" + c.IP()
}

func requestIDFromLocals(c fiber.Ctx) string {
	if value := c.Locals("request_id"); value != nil {
		if id, ok := value.(string); ok {
			return id
		}
	}
	return ""
}

func requestLogger(c fiber.Ctx) *zap.Logger {
	if value := c.Locals("logger"); value != nil {
		if logger, ok := value.(*zap.Logger); ok {
			return logger
		}
	}
	return zap.L()
}
