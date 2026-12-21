package config

import (
	"testing"
	"time"
)

func TestLoadFromEnvAndValidate(t *testing.T) {
	t.Setenv("WORKER_ID", "node-a")
	t.Setenv("WORKER_GRPC_ADDR", "127.0.0.1:19090")
	t.Setenv("WORKER_GRPC_TOKEN", "secret-token")
	t.Setenv("WORKER_GRPC_INSECURE", "false")
	t.Setenv("WORKER_CONCURRENCY", "4")
	t.Setenv("WORKER_PROCESSOR_BIN", "/opt/bin/proc")
	t.Setenv("WORKER_FETCH_WAIT_SECONDS", "25")
	t.Setenv("WORKER_JOB_TIMEOUT", "3m")
	t.Setenv("WORKER_HTTP_TIMEOUT", "90s")
	t.Setenv("WORKER_PUBLISH_RETRIES", "3")
	t.Setenv("WORKER_BACKOFF_INITIAL", "500ms")
	t.Setenv("WORKER_BACKOFF_MAX", "10s")
	t.Setenv("WORKER_MAX_FULL_TEXT_BYTES", "65536")

	cfg := LoadFromEnv()
	if err := cfg.Validate(); err != nil {
		t.Fatalf("unexpected validation error: %v", err)
	}
	if cfg.WorkerID != "node-a" || cfg.GRPCAddr != "127.0.0.1:19090" || cfg.GRPCToken != "secret-token" {
		t.Fatalf("unexpected core fields: %+v", cfg)
	}
	if cfg.GRPCInsecure {
		t.Fatal("expected GRPCInsecure=false")
	}
	if cfg.Concurrency != 4 || cfg.FetchWaitSeconds != 25 || cfg.PublishRetries != 3 {
		t.Fatalf("unexpected numeric fields: %+v", cfg)
	}
	if cfg.JobTimeout != 3*time.Minute || cfg.HTTPTimeout != 90*time.Second {
		t.Fatalf("unexpected duration fields: %+v", cfg)
	}
}

func TestValidateRejectsInvalidConfig(t *testing.T) {
	cfg := LoadFromEnv()
	cfg.GRPCToken = ""
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected error when WORKER_GRPC_TOKEN is empty")
	}

	cfg.GRPCToken = "tok"
	cfg.Concurrency = 0
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected error when Concurrency < 1")
	}

	cfg.Concurrency = 2
	cfg.BackoffInitial = 5 * time.Second
	cfg.BackoffMax = time.Second
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected error when BackoffMax < BackoffInitial")
	}
}
