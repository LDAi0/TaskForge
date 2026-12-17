package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"runtime"
	"syscall"
	"taskforge/internal/config"
	"taskforge/internal/storage/postgres"
	"taskforge/internal/worker"
)


func main(){
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	cfg, err := config.Load()
	if err != nil{
		slog.Error("load config", "error", err)
		os.Exit(1)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := postgres.NewPool(ctx, cfg.DatabaseURL)
	if err != nil{
		slog.Error("pool create", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	workerPool := worker.NewPool(postgres.NewRepository(pool), runtime.NumCPU())
	if err := workerPool.Run(ctx); err == nil{
		slog.Info("context of worker pool is closed")
	}

}