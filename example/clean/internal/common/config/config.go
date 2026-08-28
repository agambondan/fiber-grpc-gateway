package config

import (
	"errors"
	"os"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// Config holds runtime configuration values.
type Config struct {
	GatewayAddr         string
	GRPCAddr            string
	LogLevel            string
	AppName             string
	AppVersion          string
	GRPCTimeout         time.Duration
	GRPCRetryAttempts   int
	GRPCRetryBackoff    time.Duration
	Observability       string
	SQLiteDSN           string
	CORSAllowOrigins    string
	EnableCSRF          bool
	CookieSecure        bool
	CookieSameSite      string
	RequestTimeoutSec   int
	UploadsDir          string
	AuthMode            string
	AuthAPIKey          string
	AuthJWTSecret       string
	RateLimitRPS        float64
	RateLimitBurst      int
	RateLimitKeyOrder   string
	AuthPublicPaths     string
	AuthRequiredPaths   string
	AuthPublicMethods   string
	AuthRequiredMethods string
}

// Load returns default configuration values.
func Load() Config {
	cfg := Config{
		GatewayAddr:         getEnv("GATEWAY_ADDR", ":8080"),
		GRPCAddr:            getEnv("GRPC_ADDR", ":50051"),
		LogLevel:            getEnv("LOG_LEVEL", "info"),
		AppName:             getEnv("APP_NAME", "service"),
		AppVersion:          getEnv("APP_VERSION", "dev"),
		GRPCTimeout:         getEnvDuration("GRPC_TIMEOUT", 3*time.Second),
		GRPCRetryAttempts:   getEnvInt("GRPC_RETRY_ATTEMPTS", 2),
		GRPCRetryBackoff:    getEnvDuration("GRPC_RETRY_BACKOFF", 200*time.Millisecond),
		Observability:       getEnv("OBSERVABILITY", "otel"),
		SQLiteDSN:           getEnv("SQLITE_DSN", "file:data.db?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)"),
		CORSAllowOrigins:    getEnv("CORS_ALLOW_ORIGINS", "*"),
		EnableCSRF:          getEnvBool("ENABLE_CSRF", false),
		CookieSecure:        getEnvBool("COOKIE_SECURE", true),
		CookieSameSite:      getEnv("COOKIE_SAME_SITE", "Lax"),
		RequestTimeoutSec:   getEnvInt("REQUEST_TIMEOUT_SEC", 0),
		UploadsDir:          getEnv("UPLOADS_DIR", ""),
		AuthMode:            getEnv("AUTH_MODE", "none"),
		AuthAPIKey:          getEnv("AUTH_API_KEY", ""),
		AuthJWTSecret:       getEnv("AUTH_JWT_SECRET", ""),
		RateLimitRPS:        getEnvFloat("RATE_LIMIT_RPS", 0),
		RateLimitBurst:      getEnvInt("RATE_LIMIT_BURST", 0),
		RateLimitKeyOrder:   getEnv("RATE_LIMIT_KEY_ORDER", "x-api-key,authorization,ip"),
		AuthPublicPaths:     getEnv("AUTH_PUBLIC_PATHS", "/healthz,/readyz,/openapi.json,/openapi.yaml"),
		AuthRequiredPaths:   getEnv("AUTH_REQUIRED_PATHS", ""),
		AuthPublicMethods:   getEnv("AUTH_PUBLIC_METHODS", ""),
		AuthRequiredMethods: getEnv("AUTH_REQUIRED_METHODS", ""),
	}
	if path := strings.TrimSpace(getEnv("CONFIG_FILE", "")); path != "" {
		if loaded, err := loadFromFile(path); err == nil {
			cfg = mergeConfig(cfg, loaded)
		}
	}
	return cfg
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

func loadFromFile(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}
	var fc map[string]any
	if err := yaml.Unmarshal(data, &fc); err != nil {
		return Config{}, err
	}
	cfg := Config{
		GatewayAddr:         getMapString(fc, "gateway_addr"),
		GRPCAddr:            getMapString(fc, "grpc_addr"),
		LogLevel:            getMapString(fc, "log_level"),
		AppName:             getMapString(fc, "app_name"),
		AppVersion:          getMapString(fc, "app_version"),
		Observability:       getMapString(fc, "observability"),
		SQLiteDSN:           getMapString(fc, "sqlite_dsn"),
		CORSAllowOrigins:    strings.Join(getMapStringSlice(fc, "cors_allow_origins"), ","),
		CookieSameSite:      getMapString(fc, "cookie_same_site"),
		RequestTimeoutSec:   getMapInt(fc, "request_timeout_sec"),
		UploadsDir:          getMapString(fc, "uploads_dir"),
		AuthMode:            getMapString(fc, "auth_mode"),
		AuthAPIKey:          getMapString(fc, "auth_api_key"),
		AuthJWTSecret:       getMapString(fc, "auth_jwt_secret"),
		RateLimitRPS:        getMapFloat(fc, "rate_limit_rps"),
		RateLimitBurst:      getMapInt(fc, "rate_limit_burst"),
		RateLimitKeyOrder:   getMapString(fc, "rate_limit_key_order"),
		AuthPublicPaths:     strings.Join(getMapStringSlice(fc, "auth_public_paths"), ","),
		AuthRequiredPaths:   strings.Join(getMapStringSlice(fc, "auth_required_paths"), ","),
		AuthPublicMethods:   strings.Join(getMapStringSlice(fc, "auth_public_methods"), ","),
		AuthRequiredMethods: strings.Join(getMapStringSlice(fc, "auth_required_methods"), ","),
	}
	if value, ok := getMapBool(fc, "enable_csrf"); ok {
		cfg.EnableCSRF = value
	}
	if value, ok := getMapBool(fc, "cookie_secure"); ok {
		cfg.CookieSecure = value
	}
	if value := getMapString(fc, "grpc_timeout"); value != "" {
		if parsed, err := time.ParseDuration(value); err == nil {
			cfg.GRPCTimeout = parsed
		}
	}
	if value := getMapString(fc, "grpc_retry_backoff"); value != "" {
		if parsed, err := time.ParseDuration(value); err == nil {
			cfg.GRPCRetryBackoff = parsed
		}
	}
	if value := getMapInt(fc, "grpc_retry_attempts"); value != 0 {
		cfg.GRPCRetryAttempts = value
	}
	return cfg, nil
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

func getMapString(data map[string]any, key string) string {
	if value, ok := data[key]; ok {
		if str, ok := value.(string); ok {
			return str
		}
	}
	return ""
}

func getMapStringSlice(data map[string]any, key string) []string {
	value, ok := data[key]
	if !ok {
		return nil
	}
	switch typed := value.(type) {
	case []any:
		out := make([]string, 0, len(typed))
		for _, item := range typed {
			if s, ok := item.(string); ok {
				out = append(out, s)
			}
		}
		return out
	case string:
		return splitComma(typed)
	default:
		return nil
	}
}

func getMapInt(data map[string]any, key string) int {
	if value, ok := data[key]; ok {
		switch typed := value.(type) {
		case int:
			return typed
		case int64:
			return int(typed)
		case float64:
			return int(typed)
		}
	}
	return 0
}

func getMapFloat(data map[string]any, key string) float64 {
	if value, ok := data[key]; ok {
		switch typed := value.(type) {
		case float64:
			return typed
		case int:
			return float64(typed)
		case int64:
			return float64(typed)
		}
	}
	return 0
}

func getMapBool(data map[string]any, key string) (bool, bool) {
	if value, ok := data[key]; ok {
		if b, ok := value.(bool); ok {
			return b, true
		}
	}
	return false, false
}

func mergeConfig(base Config, override Config) Config {
	if override.GatewayAddr != "" {
		base.GatewayAddr = override.GatewayAddr
	}
	if override.GRPCAddr != "" {
		base.GRPCAddr = override.GRPCAddr
	}
	if override.LogLevel != "" {
		base.LogLevel = override.LogLevel
	}
	if override.AppName != "" {
		base.AppName = override.AppName
	}
	if override.AppVersion != "" {
		base.AppVersion = override.AppVersion
	}
	if override.GRPCTimeout != 0 {
		base.GRPCTimeout = override.GRPCTimeout
	}
	if override.GRPCRetryAttempts != 0 {
		base.GRPCRetryAttempts = override.GRPCRetryAttempts
	}
	if override.GRPCRetryBackoff != 0 {
		base.GRPCRetryBackoff = override.GRPCRetryBackoff
	}
	if override.Observability != "" {
		base.Observability = override.Observability
	}
	if override.SQLiteDSN != "" {
		base.SQLiteDSN = override.SQLiteDSN
	}
	if override.CORSAllowOrigins != "" {
		base.CORSAllowOrigins = override.CORSAllowOrigins
	}
	base.EnableCSRF = override.EnableCSRF
	base.CookieSecure = override.CookieSecure
	if override.CookieSameSite != "" {
		base.CookieSameSite = override.CookieSameSite
	}
	if override.RequestTimeoutSec != 0 {
		base.RequestTimeoutSec = override.RequestTimeoutSec
	}
	if override.UploadsDir != "" {
		base.UploadsDir = override.UploadsDir
	}
	if override.AuthMode != "" {
		base.AuthMode = override.AuthMode
	}
	if override.AuthAPIKey != "" {
		base.AuthAPIKey = override.AuthAPIKey
	}
	if override.AuthJWTSecret != "" {
		base.AuthJWTSecret = override.AuthJWTSecret
	}
	if override.RateLimitRPS != 0 {
		base.RateLimitRPS = override.RateLimitRPS
	}
	if override.RateLimitBurst != 0 {
		base.RateLimitBurst = override.RateLimitBurst
	}
	if override.RateLimitKeyOrder != "" {
		base.RateLimitKeyOrder = override.RateLimitKeyOrder
	}
	if override.AuthPublicPaths != "" {
		base.AuthPublicPaths = override.AuthPublicPaths
	}
	if override.AuthRequiredPaths != "" {
		base.AuthRequiredPaths = override.AuthRequiredPaths
	}
	if override.AuthPublicMethods != "" {
		base.AuthPublicMethods = override.AuthPublicMethods
	}
	if override.AuthRequiredMethods != "" {
		base.AuthRequiredMethods = override.AuthRequiredMethods
	}
	return base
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
