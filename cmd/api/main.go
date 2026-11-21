package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"taskforge/internal/config"
	"taskforge/internal/handler"
	"taskforge/internal/httpserver"
	"taskforge/internal/storage/postgres"
	"taskforge/internal/task"
	"time"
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

	service := task.NewService(postgres.NewRepository(pool))
	handlers := handler.New(service)
	server := httpserver.New(handlers)
	server.Addr = ":"+cfg.HTTPaddress

	serverErrors := make(chan error, 1)
	go func ()  {
		slog.Info("server opened", "address", server.Addr)
		serverErrors <- server.ListenAndServe()
	}()

	select{
	case err := <- serverErrors:
		if !errors.Is(err, http.ErrServerClosed){
			slog.Error("http server closed", "error", err)
			os.Exit(1)
		}
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil{
			slog.Error("http server do not gracefully shutdowned! killing server", "error", err)
			os.Exit(1)
		}
	}
}