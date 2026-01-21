package middleware

import (
	"crypto/rand"
	"encoding/hex"
	"slices"
	"strings"
	"time"

	"example.com/hexagonal/calculator/internal/common/config"
	"example.com/hexagonal/calculator/internal/common/logger"
	"example.com/hexagonal/calculator/internal/common/observability"
	monitorMiddleware "github.com/gofiber/contrib/v3/monitor"
	zapMiddleware "github.com/gofiber/contrib/v3/zap"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/adaptor"
	"github.com/gofiber/fiber/v3/middleware/compress"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/csrf"
	"github.com/gofiber/fiber/v3/middleware/etag"
	fiberRecover "github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/gofiber/fiber/v3/middleware/requestid"
	"github.com/gofiber/fiber/v3/middleware/timeout"
	"github.com/prometheus/client_golang/prometheus/promhttp"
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

// RegisterMiddlewares wires common HTTP middleware in order.
func RegisterMiddlewares(app *fiber.App, cfg config.Config, zlog *zap.Logger) {
	// Ensure request ID exists.
	app.Use(requestid.New())
	// Fiber recover (panic safety).
	app.Use(fiberRecover.New())
	// Attach request-scoped logger + request ID.
	app.Use(RequestID())
	// JSON error recovery with logging.
	app.Use(Recover())

	skipStreaming := func(c fiber.Ctx) bool {
		path := c.Path()
		if path == "/metrics" || path == "/monitor" {
			return true
		}
		if strings.Contains(path, "/stream") || strings.Contains(path, "/login-stream") || strings.Contains(path, "/storage/upload") {
			return true
		}
		return false
	}

	// Response compression (skip streaming endpoints).
	app.Use(compress.New(compress.Config{
		Next: skipStreaming,
	}))
	// ETag for caching (skip streaming endpoints).
	app.Use(etag.New(etag.Config{
		Next: skipStreaming,
	}))
	if zlog != nil {
		// Zap HTTP logging (Fiber contrib).
		app.Use(zapMiddleware.New(zapMiddleware.Config{
			Logger: zlog,
		}))
	}

	allowedOrigins := splitComma(cfg.CORSAllowOrigins)
	if len(allowedOrigins) == 0 {
		allowedOrigins = []string{"*"}
	}
	allowCredentials := !slices.Contains(allowedOrigins, "*")
	// CORS policy (from config).
	app.Use(cors.New(cors.Config{
		AllowOrigins:     allowedOrigins,
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization", "X-API-Key", "X-Support-Session", "Traceparent", "Tracestate", "Baggage"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowCredentials: allowCredentials,
	}))
	// Auth guard.
	app.Use(Auth(cfg.AuthMode, cfg.AuthAPIKey, cfg.AuthJWTSecret, splitComma(cfg.AuthPublicPaths), splitComma(cfg.AuthRequiredPaths)))
	// Rate limiting.
	app.Use(RateLimit(cfg.RateLimitRPS, cfg.RateLimitBurst, cfg.RateLimitKeyOrder))

	if cfg.EnableCSRF {
		trustedOrigins := allowedOrigins
		if len(trustedOrigins) == 1 && trustedOrigins[0] == "*" {
			trustedOrigins = nil
		}
		// CSRF protection for browser flows.
		app.Use(csrf.New(csrf.Config{
			Next: func(c fiber.Ctx) bool {
				if strings.TrimSpace(c.Get("Authorization")) != "" {
					return true
				}
				if strings.TrimSpace(c.Get("X-API-Key")) != "" {
					return true
				}
				if strings.TrimSpace(c.Query("access_token")) != "" {
					return true
				}
				if strings.Contains(c.Path(), "/stream") || strings.Contains(c.Path(), "/login-stream") {
					return true
				}
				return false
			},
			CookieSecure:   cfg.CookieSecure,
			CookieSameSite: cfg.CookieSameSite,
			CookieHTTPOnly: true,
			TrustedOrigins: trustedOrigins,
		}))
	}

	if cfg.ObservabilityEnabled() {
		// OpenTelemetry metrics/tracing middleware when enabled.
		app.Use(OpenTelemetry())
	}
	// Request logging with zap.
	app.Use(RequestLogger(zlog))
	// Response envelope stub for consistent responses.
	app.Use(ResponseEnvelope())
	// Prometheus metrics stub.
	app.Use(Prometheus())

	// Prometheus scrape endpoint.
	app.Get("/metrics", adaptor.HTTPHandler(promhttp.Handler()))
	// Fiber monitor endpoint.
	app.Get("/monitor", monitorMiddleware.New())

	if cfg.RequestTimeoutSec > 0 {
		// Timeout guard for non-streaming routes.
		app.Use(timeout.New(func(c fiber.Ctx) error {
			return c.Next()
		}, timeout.Config{
			Timeout: time.Duration(cfg.RequestTimeoutSec) * time.Second,
			Next:    skipStreaming,
		}))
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

// RequestLogger logs HTTP requests using the provided logger.
func RequestLogger(zlog *zap.Logger) fiber.Handler {
	if zlog == nil {
		return Logger()
	}
	return func(c fiber.Ctx) error {
		start := time.Now()
		err := c.Next()
		requestID := requestIDFromLocals(c)
		status := c.Response().StatusCode()
		zlog.Info("http request",
			zap.String("http.method", c.Method()),
			zap.String("http.path", c.Path()),
			zap.Int("http.status_code", status),
			zap.Int64("http.duration_ms", time.Since(start).Milliseconds()),
			zap.String("request_id", requestID),
		)
		return err
	}
}

// ResponseEnvelope is a placeholder for response shaping.
func ResponseEnvelope() fiber.Handler {
	return func(c fiber.Ctx) error {
		return c.Next()
	}
}

// Prometheus is a placeholder for metrics middleware.
func Prometheus() fiber.Handler {
	return func(c fiber.Ctx) error {
		return c.Next()
	}
}

// OpenTelemetry wires the otel middleware when enabled by caller.
func OpenTelemetry() fiber.Handler {
	return observability.HTTPMetricsMiddleware()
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
			c.Set("Access-Control-Allow-Headers", "Content-Type,Authorization,X-Request-Id,Traceparent,Tracestate,Baggage")
			c.Set("Access-Control-Allow-Credentials", "true")
		}
		if c.Method() == fiber.MethodOptions {
			return c.SendStatus(fiber.StatusNoContent)
		}
		return c.Next()
	}
}

// RateLimit limits incoming HTTP requests.
func RateLimit(rps float64, burst int, keyOrder string) fiber.Handler {
	limiter := newKeyedLimiter(rps, burst)
	if limiter == nil {
		return func(c fiber.Ctx) error {
			return c.Next()
		}
	}
	return func(c fiber.Ctx) error {
		key := rateLimitKey(c, keyOrder)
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

func rateLimitKey(c fiber.Ctx, order string) string {
	keys := splitComma(order)
	if len(keys) == 0 {
		keys = []string{"x-api-key", "authorization", "ip"}
	}
	for _, key := range keys {
		switch strings.ToLower(key) {
		case "x-api-key", "api-key", "apikey":
			if apiKey := c.Get("x-api-key"); apiKey != "" {
				return "apikey:" + apiKey
			}
		case "authorization", "auth":
			if auth := c.Get("authorization"); auth != "" {
				return "auth:" + auth
			}
		case "ip":
			return "ip:" + c.IP()
		}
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

func splitComma(input string) []string {
	var out []string
	for _, item := range strings.Split(input, ",") {
		value := strings.TrimSpace(item)
		if value != "" {
			out = append(out, value)
		}
	}
	return out
}
