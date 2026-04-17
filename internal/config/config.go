package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	AppEnv            string
	HTTPPort          string
	DatabaseURL       string
	RedisAddr         string
	RedisPassword     string
	RedisDB           int
	JWTSecret         string
	JWTIssuer         string
	AccessTokenTTL    time.Duration
	MediaRoot         string
	FFmpegBin         string
	FFprobeBin        string
	MaxUploadMB       int64
	WorkerConcurrency int
	AllowedOrigins    []string
}

func Load() (Config, error) {
	redisDB, err := intFromEnv("REDIS_DB", 0)
	if err != nil {
		return Config{}, err
	}

	maxUploadMB, err := int64FromEnv("MAX_UPLOAD_MB", 2048)
	if err != nil {
		return Config{}, err
	}

	concurrency, err := intFromEnv("WORKER_CONCURRENCY", 2)
	if err != nil {
		return Config{}, err
	}

	accessTokenTTLRaw := envOrDefault("JWT_ACCESS_TOKEN_TTL", "24h")
	accessTokenTTL, err := time.ParseDuration(accessTokenTTLRaw)
	if err != nil {
		return Config{}, fmt.Errorf("parse JWT_ACCESS_TOKEN_TTL: %w", err)
	}

	cfg := Config{
		AppEnv:            envOrDefault("APP_ENV", "development"),
		HTTPPort:          envOrDefault("HTTP_PORT", "8080"),
		DatabaseURL:       envOrDefault("POSTGRES_DSN", "postgres://streaming:streaming@localhost:5432/streaming?sslmode=disable"),
		RedisAddr:         envOrDefault("REDIS_ADDR", "localhost:6379"),
		RedisPassword:     envOrDefault("REDIS_PASSWORD", ""),
		RedisDB:           redisDB,
		JWTSecret:         envOrDefault("JWT_SECRET", "dev-insecure-secret-change-me"),
		JWTIssuer:         envOrDefault("JWT_ISSUER", "streaming-go"),
		AccessTokenTTL:    accessTokenTTL,
		MediaRoot:         envOrDefault("MEDIA_ROOT", "./media"),
		FFmpegBin:         envOrDefault("FFMPEG_BIN", "ffmpeg"),
		FFprobeBin:        envOrDefault("FFPROBE_BIN", "ffprobe"),
		MaxUploadMB:       maxUploadMB,
		WorkerConcurrency: concurrency,
		AllowedOrigins:    splitCSV(envOrDefault("ALLOWED_ORIGINS", "http://localhost:5173")),
	}

	if strings.TrimSpace(cfg.DatabaseURL) == "" {
		return Config{}, fmt.Errorf("POSTGRES_DSN must not be empty")
	}

	return cfg, nil
}

func envOrDefault(key, fallback string) string {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	return v
}

func intFromEnv(key string, fallback int) (int, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback, nil
	}

	v, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("parse %s: %w", key, err)
	}

	return v, nil
}

func int64FromEnv(key string, fallback int64) (int64, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback, nil
	}

	v, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("parse %s: %w", key, err)
	}

	return v, nil
}

func splitCSV(raw string) []string {
	parts := strings.Split(raw, ",")
	res := make([]string, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			res = append(res, trimmed)
		}
	}

	if len(res) == 0 {
		return []string{"http://localhost:5173"}
	}

	return res
}
