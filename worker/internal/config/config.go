package config

import (
	"bufio"
	"errors"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	WorkerID          string
	GRPCAddr          string
	GRPCToken         string
	GRPCInsecure      bool
	Concurrency       int
	ProcessorBin      string
	TempDir           string
	FetchWaitSeconds  int32
	JobTimeout        time.Duration
	HTTPTimeout       time.Duration
	PublishRetries    int
	BackoffInitial    time.Duration
	BackoffMax        time.Duration
	MaxFullTextBytes  int
}

func LoadDotEnv(path string) error {
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	defer f.Close()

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

func LoadFromEnv() Config {
	hostname, err := os.Hostname()
	if err != nil || strings.TrimSpace(hostname) == "" {
		hostname = "worker-1"
	}

	return Config{
		WorkerID:         envString("WORKER_ID", hostname),
		GRPCAddr:         envString("WORKER_GRPC_ADDR", "127.0.0.1:9090"),
		GRPCToken:        strings.TrimSpace(os.Getenv("WORKER_GRPC_TOKEN")),
		GRPCInsecure:     envBool("WORKER_GRPC_INSECURE", true),
		Concurrency:      envInt("WORKER_CONCURRENCY", 2),
		ProcessorBin:     envString("WORKER_PROCESSOR_BIN", "/usr/local/bin/searchive-processor"),
		TempDir:          envString("WORKER_TEMP_DIR", os.TempDir()),
		FetchWaitSeconds: int32(envInt("WORKER_FETCH_WAIT_SECONDS", 30)),
		JobTimeout:       envDuration("WORKER_JOB_TIMEOUT", 4*time.Minute),
		HTTPTimeout:      envDuration("WORKER_HTTP_TIMEOUT", 2*time.Minute),
		PublishRetries:   envInt("WORKER_PUBLISH_RETRIES", 5),
		BackoffInitial:   envDuration("WORKER_BACKOFF_INITIAL", time.Second),
		BackoffMax:       envDuration("WORKER_BACKOFF_MAX", 30*time.Second),
		MaxFullTextBytes: envInt("WORKER_MAX_FULL_TEXT_BYTES", 1024*1024),
	}
}

func (c Config) Validate() error {
	if strings.TrimSpace(c.WorkerID) == "" {
		return errors.New("WORKER_ID must not be empty")
	}
	if strings.TrimSpace(c.GRPCAddr) == "" {
		return errors.New("WORKER_GRPC_ADDR must not be empty")
	}
	if strings.TrimSpace(c.GRPCToken) == "" {
		return errors.New("WORKER_GRPC_TOKEN is required")
	}
	if c.Concurrency < 1 {
		return errors.New("WORKER_CONCURRENCY must be at least 1")
	}
	if strings.TrimSpace(c.ProcessorBin) == "" {
		return errors.New("WORKER_PROCESSOR_BIN must not be empty")
	}
	if c.FetchWaitSeconds < 1 {
		return errors.New("WORKER_FETCH_WAIT_SECONDS must be at least 1")
	}
	if c.JobTimeout <= 0 {
		return errors.New("WORKER_JOB_TIMEOUT must be positive")
	}
	if c.HTTPTimeout <= 0 {
		return errors.New("WORKER_HTTP_TIMEOUT must be positive")
	}
	if c.PublishRetries < 1 {
		return errors.New("WORKER_PUBLISH_RETRIES must be at least 1")
	}
	if c.BackoffInitial <= 0 || c.BackoffMax < c.BackoffInitial {
		return errors.New("invalid backoff configuration")
	}
	if c.MaxFullTextBytes < 1024 {
		return errors.New("WORKER_MAX_FULL_TEXT_BYTES must be at least 1024")
	}
	return nil
}

func envString(key, fallback string) string {
	val := strings.TrimSpace(os.Getenv(key))
	if val == "" {
		return fallback
	}
	return val
}

func envInt(key string, fallback int) int {
	val := strings.TrimSpace(os.Getenv(key))
	if val == "" {
		return fallback
	}
	n, err := strconv.Atoi(val)
	if err != nil {
		return fallback
	}
	return n
}

func envBool(key string, fallback bool) bool {
	val := strings.TrimSpace(os.Getenv(key))
	if val == "" {
		return fallback
	}
	b, err := strconv.ParseBool(val)
	if err != nil {
		return fallback
	}
	return b
}

func envDuration(key string, fallback time.Duration) time.Duration {
	val := strings.TrimSpace(os.Getenv(key))
	if val == "" {
		return fallback
	}
	d, err := time.ParseDuration(val)
	if err != nil {
		return fallback
	}
	return d
}
