package config

import (
	"fmt"
	"os"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Port       string
	Env        string
	DatabaseURL string
	RedisURL   string

	JWTSecret     string
	JWTAccessTTL  time.Duration
	JWTRefreshTTL time.Duration

	OllamaBaseURL string
	OllamaModel   string

	CORSAllowedOrigins string
}

// Load reads environment variables, panics on missing required values.
func Load() *Config {
	_ = godotenv.Load()

	cfg := &Config{
		Port:               getEnvOrDefault("PORT", "8080"),
		Env:                getEnvOrDefault("ENV", "development"),
		DatabaseURL:        requireEnv("DATABASE_URL"),
		RedisURL:           requireEnv("REDIS_URL"),
		JWTSecret:          requireEnv("JWT_SECRET"),
		OllamaBaseURL:      getEnvOrDefault("OLLAMA_BASE_URL", "http://localhost:11434"),
		OllamaModel:        getEnvOrDefault("OLLAMA_MODEL", "llama2:7b"),
		CORSAllowedOrigins: getEnvOrDefault("CORS_ALLOWED_ORIGINS", "http://localhost:3000"),
	}

	var err error
	cfg.JWTAccessTTL, err = time.ParseDuration(getEnvOrDefault("JWT_ACCESS_TTL", "15m"))
	if err != nil {
		panic(fmt.Sprintf("invalid JWT_ACCESS_TTL: %v", err))
	}
	cfg.JWTRefreshTTL, err = time.ParseDuration(getEnvOrDefault("JWT_REFRESH_TTL", "168h"))
	if err != nil {
		panic(fmt.Sprintf("invalid JWT_REFRESH_TTL: %v", err))
	}

	return cfg
}

func requireEnv(key string) string {
	val := os.Getenv(key)
	if val == "" {
		panic(fmt.Sprintf("required environment variable %q is not set", key))
	}
	return val
}

func getEnvOrDefault(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}
