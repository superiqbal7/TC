package config

import (
	"os"
	"strconv"
	"strings"
	"time"
)

// Config centralizes runtime configuration for the API service.
type Config struct {
	App       AppConfig
	Server    ServerConfig
	Database  DatabaseConfig
	Auth      AuthConfig
	AI        AIConfig
	Storage   StorageConfig
	CORS      CORSConfig
	Security  SecurityConfig
	RateLimit RateLimitConfig
}

type AppConfig struct {
	Name        string
	Environment string
	LogLevel    string
}

type ServerConfig struct {
	Port            string
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	ShutdownTimeout time.Duration
}

type DatabaseConfig struct {
	Host         string
	Port         string
	Name         string
	User         string
	Password     string
	SSLMode      string
	MaxOpenConns int
	MaxIdleConns int
	MaxIdleTime  time.Duration
}

type CORSConfig struct {
	AllowedOrigins []string
}

type AuthConfig struct {
	JWTSecret string
	JWTTTL    time.Duration
}

type AIConfig struct {
	Enabled bool
	BaseURL string
	Model   string
	APIKey  string
	Timeout time.Duration
}

type StorageConfig struct {
	UploadsDir     string
	UploadsBaseURL string
}

type SecurityConfig struct {
	ContentSecurityPolicy string
	XFrameOptions         string
	XContentTypeOptions   string
	ReferrerPolicy        string
	XXSSProtection        string
}

type RateLimitConfig struct {
	Enabled      bool
	Window       time.Duration
	DefaultLimit int
	AuthLimit    int
	WriteLimit   int
	AdminLimit   int
}

// Load reads configuration from environment with sensible local defaults.
func Load() Config {
	return Config{
		App: AppConfig{
			Name:        getEnv("APP_NAME", "tradieconnect-api"),
			Environment: getEnv("APP_ENV", "local"),
			LogLevel:    getEnv("LOG_LEVEL", "info"),
		},
		Server: ServerConfig{
			Port:            getEnv("API_PORT", "8080"),
			ReadTimeout:     getEnvDuration("API_READ_TIMEOUT", 10*time.Second),
			WriteTimeout:    getEnvDuration("API_WRITE_TIMEOUT", 10*time.Second),
			ShutdownTimeout: getEnvDuration("API_SHUTDOWN_TIMEOUT", 10*time.Second),
		},
		Database: DatabaseConfig{
			Host:         getEnv("POSTGRES_HOST", "localhost"),
			Port:         getEnv("POSTGRES_PORT", "5432"),
			Name:         getEnv("POSTGRES_DB", "tradieconnect"),
			User:         getEnv("POSTGRES_USER", "tradieconnect"),
			Password:     getEnv("POSTGRES_PASSWORD", "tradieconnect"),
			SSLMode:      getEnv("POSTGRES_SSLMODE", "disable"),
			MaxOpenConns: getEnvInt("POSTGRES_MAX_OPEN_CONNS", 20),
			MaxIdleConns: getEnvInt("POSTGRES_MAX_IDLE_CONNS", 10),
			MaxIdleTime:  getEnvDuration("POSTGRES_MAX_IDLE_TIME", 15*time.Minute),
		},
		Auth: AuthConfig{
			JWTSecret: getEnv("JWT_SECRET", "tradieconnect-local-secret"),
			JWTTTL:    getEnvDuration("JWT_EXPIRY", 24*time.Hour),
		},
		AI: AIConfig{
			Enabled: getEnvBool("AI_JOB_PLANNER_ENABLED", false),
			BaseURL: getEnv("AI_API_BASE_URL", "https://api.openai.com/v1"),
			Model:   getEnv("AI_MODEL", "gpt-4o-mini"),
			APIKey:  getEnv("AI_API_KEY", ""),
			Timeout: getEnvDuration("AI_TIMEOUT", 12*time.Second),
		},
		Storage: StorageConfig{
			UploadsDir:     getEnv("UPLOADS_DIR", "tmp/uploads"),
			UploadsBaseURL: getEnv("UPLOADS_BASE_URL", ""),
		},
		CORS: CORSConfig{
			AllowedOrigins: getEnvCSV("CORS_ALLOWED_ORIGINS", []string{"*"}),
		},
		Security: SecurityConfig{
			ContentSecurityPolicy: getEnv("SECURITY_CSP", "default-src 'none'; frame-ancestors 'none'; base-uri 'none'"),
			XFrameOptions:         getEnv("SECURITY_X_FRAME_OPTIONS", "DENY"),
			XContentTypeOptions:   getEnv("SECURITY_X_CONTENT_TYPE_OPTIONS", "nosniff"),
			ReferrerPolicy:        getEnv("SECURITY_REFERRER_POLICY", "no-referrer"),
			XXSSProtection:        getEnv("SECURITY_X_XSS_PROTECTION", "0"),
		},
		RateLimit: RateLimitConfig{
			Enabled:      getEnvBool("RATE_LIMIT_ENABLED", true),
			Window:       getEnvDuration("RATE_LIMIT_WINDOW", time.Minute),
			DefaultLimit: getEnvInt("RATE_LIMIT_DEFAULT", 240),
			AuthLimit:    getEnvInt("RATE_LIMIT_AUTH", 30),
			WriteLimit:   getEnvInt("RATE_LIMIT_WRITE", 80),
			AdminLimit:   getEnvInt("RATE_LIMIT_ADMIN", 120),
		},
	}
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	return value
}

func getEnvInt(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}

	return parsed
}

func getEnvBool(key string, fallback bool) bool {
	value := strings.TrimSpace(strings.ToLower(os.Getenv(key)))
	if value == "" {
		return fallback
	}

	switch value {
	case "1", "true", "yes", "on":
		return true
	case "0", "false", "no", "off":
		return false
	default:
		return fallback
	}
}

func getEnvDuration(key string, fallback time.Duration) time.Duration {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	parsed, err := time.ParseDuration(value)
	if err != nil {
		return fallback
	}

	return parsed
}

func getEnvCSV(key string, fallback []string) []string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	rawValues := strings.Split(value, ",")
	result := make([]string, 0, len(rawValues))

	for _, raw := range rawValues {
		trimmed := strings.TrimSpace(raw)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}

	if len(result) == 0 {
		return fallback
	}

	return result
}
