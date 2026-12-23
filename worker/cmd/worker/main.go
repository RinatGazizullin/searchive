package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/RinatGazizullin/searchive/worker/internal/client"
	"github.com/RinatGazizullin/searchive/worker/internal/config"
	"github.com/RinatGazizullin/searchive/worker/internal/pipeline"
	"github.com/RinatGazizullin/searchive/worker/internal/runner"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	if err := config.LoadDotEnv(".env"); err != nil {
		logger.Error("failed to load .env", "error", err)
		os.Exit(1)
	}

	cfg := config.LoadFromEnv()
	if err := cfg.Validate(); err != nil {
		logger.Error("invalid worker configuration", "error", err)
		os.Exit(1)
	}

	pool, err := runner.NewPool(runner.PoolConfig{
		BinaryPath:     cfg.ProcessorBin,
		Workers:        cfg.Concurrency,
		DefaultTimeout: cfg.JobTimeout,
		Logger:         logger,
	})
	if err != nil {
		logger.Error("failed to start C++ processor pool", "error", err)
		os.Exit(1)
	}
	defer func() {
		_ = pool.Close()
	}()

	grpcClient, err := client.NewGRPCClient(cfg.GRPCAddr, cfg.GRPCToken, cfg.GRPCInsecure)
	if err != nil {
		logger.Error("failed to create gRPC client", "error", err)
		os.Exit(1)
	}
	defer func() {
		_ = grpcClient.Close()
	}()

	objectClient := client.NewObjectClient(cfg.HTTPTimeout)
	p := pipeline.New(grpcClient, objectClient, pool, cfg, logger)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	logger.Info(
		"searchive worker started",
		"worker_id", cfg.WorkerID,
		"grpc_addr", cfg.GRPCAddr,
		"concurrency", cfg.Concurrency,
		"processor_bin", cfg.ProcessorBin,
	)

	_ = p.Run(ctx)
	logger.Info("searchive worker stopped")
}
