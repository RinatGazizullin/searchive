package config

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	HTTPAddr           string
	GRPCAddr           string
	DatabaseURL        string
	DatabaseSchema     string
	DBMaxConns         int32
	WorkerGRPCToken    string
	MinIOEndpoint      string
	MinIOPublicURL     string
	MinIOAccessKey     string
	MinIOSecretKey     string
	MinIOBucket        string
	MinIORegion        string
	MinIOUseSSL        bool
	SessionTTL         time.Duration
	DefaultQuotaBytes  int64
	TrashRetentionDays int
	CookieSecure       bool
	LogLevel           string
}

func Load(envFile string) (Config, error) {
	if envFile != "" {
		if err := loadDotEnv(envFile); err != nil && !os.IsNotExist(err) {
			return Config{}, fmt.Errorf("load env file %s: %w", envFile, err)
		}
	}

	cfg := Config{
		HTTPAddr:           getEnv("HTTP_ADDR", "127.0.0.1:8080"),
		GRPCAddr:           getEnv("GRPC_ADDR", "127.0.0.1:9090"),
		DatabaseURL:        os.Getenv("DATABASE_URL"),
		DatabaseSchema:     getEnv("DATABASE_SCHEMA", "searchive"),
		DBMaxConns:         int32(getEnvInt("DB_MAX_CONNS", 10)),
		WorkerGRPCToken:    os.Getenv("WORKER_GRPC_TOKEN"),
		MinIOEndpoint:      getEnv("MINIO_ENDPOINT", "localhost:9000"),
		MinIOPublicURL:     os.Getenv("MINIO_PUBLIC_URL"),
		MinIOAccessKey:     os.Getenv("MINIO_ACCESS_KEY"),
		MinIOSecretKey:     os.Getenv("MINIO_SECRET_KEY"),
		MinIOBucket:        getEnv("MINIO_BUCKET", "searchive"),
		MinIORegion:        getEnv("MINIO_REGION", "us-east-1"),
		MinIOUseSSL:        getEnvBool("MINIO_USE_SSL", false),
		SessionTTL:         time.Duration(getEnvInt("SESSION_TTL_HOURS", 720)) * time.Hour,
		DefaultQuotaBytes:  getEnvInt64("DEFAULT_QUOTA_BYTES", 2*1024*1024*1024),
		TrashRetentionDays: getEnvInt("TRASH_RETENTION_DAYS", 30),
		CookieSecure:       getEnvBool("COOKIE_SECURE", false),
		LogLevel:           getEnv("LOG_LEVEL", "info"),
	}

	if cfg.DatabaseURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is required")
	}
	return cfg, nil
}

func loadDotEnv(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		val = strings.Trim(strings.TrimSpace(val), `"'`)
		if _, exists := os.LookupEnv(key); !exists {
			_ = os.Setenv(key, val)
		}
	}
	return scanner.Err()
}

func getEnv(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}

func getEnvInt64(key string, fallback int64) int64 {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		return fallback
	}
	return n
}

func getEnvBool(key string, fallback bool) bool {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return fallback
	}
	return b
}
