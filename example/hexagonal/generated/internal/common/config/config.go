package config

import (
	"errors"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds runtime configuration values.
type Config struct {
	GatewayAddr string
	GRPCAddr    string
	LogLevel    string
	AppName     string
	AppVersion  string
	GRPCTimeout time.Duration
	GRPCRetryAttempts int
	GRPCRetryBackoff time.Duration
	Observability string
	SQLiteDSN   string
	CORSAllowOrigins string
	EnableCSRF bool
	CookieSecure bool
	CookieSameSite string
	RequestTimeoutSec int
	UploadsDir string
	AuthMode string
	AuthAPIKey string
	AuthJWTSecret string
	RateLimitRPS float64
	RateLimitBurst int
	AuthPublicPaths string
	AuthRequiredPaths string
	AuthPublicMethods string
	AuthRequiredMethods string
}

// Load returns default configuration values.
func Load() Config {
	return Config{
		GatewayAddr: getEnv("GATEWAY_ADDR", ":8080"),
		GRPCAddr:    getEnv("GRPC_ADDR", ":50051"),
		LogLevel:    getEnv("LOG_LEVEL", "info"),
		AppName:     getEnv("APP_NAME", "service"),
		AppVersion:  getEnv("APP_VERSION", "dev"),
		GRPCTimeout: getEnvDuration("GRPC_TIMEOUT", 3*time.Second),
		GRPCRetryAttempts: getEnvInt("GRPC_RETRY_ATTEMPTS", 2),
		GRPCRetryBackoff: getEnvDuration("GRPC_RETRY_BACKOFF", 200*time.Millisecond),
		Observability: getEnv("OBSERVABILITY", "otel"),
		SQLiteDSN:   getEnv("SQLITE_DSN", "file:data.db?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)"),
		CORSAllowOrigins: getEnv("CORS_ALLOW_ORIGINS", "*"),
		EnableCSRF: getEnvBool("ENABLE_CSRF", false),
		CookieSecure: getEnvBool("COOKIE_SECURE", true),
		CookieSameSite: getEnv("COOKIE_SAME_SITE", "Lax"),
		RequestTimeoutSec: getEnvInt("REQUEST_TIMEOUT_SEC", 0),
		UploadsDir: getEnv("UPLOADS_DIR", ""),
		AuthMode: getEnv("AUTH_MODE", "none"),
		AuthAPIKey: getEnv("AUTH_API_KEY", ""),
		AuthJWTSecret: getEnv("AUTH_JWT_SECRET", ""),
		RateLimitRPS: getEnvFloat("RATE_LIMIT_RPS", 0),
		RateLimitBurst: getEnvInt("RATE_LIMIT_BURST", 0),
		AuthPublicPaths: getEnv("AUTH_PUBLIC_PATHS", "/healthz,/readyz,/openapi.json,/openapi.yaml"),
		AuthRequiredPaths: getEnv("AUTH_REQUIRED_PATHS", ""),
		AuthPublicMethods: getEnv("AUTH_PUBLIC_METHODS", ""),
		AuthRequiredMethods: getEnv("AUTH_REQUIRED_METHODS", ""),
	}
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if value := os.Getenv(key); value != "" {
		if parsed, err := strconv.Atoi(value); err == nil {
			return parsed
		}
	}
	return fallback
}

func getEnvBool(key string, fallback bool) bool {
	if value := os.Getenv(key); value != "" {
		switch strings.ToLower(strings.TrimSpace(value)) {
		case "1", "true", "yes", "y":
			return true
		case "0", "false", "no", "n":
			return false
		}
	}
	return fallback
}

func getEnvDuration(key string, fallback time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if parsed, err := time.ParseDuration(value); err == nil {
			return parsed
		}
	}
	return fallback
}

// Validate ensures required config is consistent.
func (c Config) Validate() error {
	mode := strings.ToLower(strings.TrimSpace(c.AuthMode))
	switch mode {
	case "", "none":
		return nil
	case "apikey":
		if strings.TrimSpace(c.AuthAPIKey) == "" {
			return errors.New("AUTH_API_KEY is required for apikey auth")
		}
	case "jwt":
		if strings.TrimSpace(c.AuthJWTSecret) == "" {
			return errors.New("AUTH_JWT_SECRET is required for jwt auth")
		}
	default:
		return errors.New("AUTH_MODE must be none, apikey, or jwt")
	}
	return nil
}

func getEnvFloat(key string, fallback float64) float64 {
	if value := os.Getenv(key); value != "" {
		if parsed, err := strconv.ParseFloat(value, 64); err == nil {
			return parsed
		}
	}
	return fallback
}

// ObservabilityEnabled returns true when observability is enabled.
func (c Config) ObservabilityEnabled() bool {
	return c.Observability != "" && c.Observability != "none"
}
