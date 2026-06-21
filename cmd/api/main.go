package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"online-judge-lite/internal/ai"
	"online-judge-lite/internal/config"
	"online-judge-lite/internal/httpapi"
	"online-judge-lite/internal/migrations"
	"online-judge-lite/internal/store"
	"online-judge-lite/internal/tasks"
)

func main() {
	cfg := config.Load()
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if cfg.AutoMigrate {
		if err := migrations.Up(cfg.DatabaseURL); err != nil {
			log.Fatalf("run migrations: %v", err)
		}
	}

	repository, err := store.New(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("connect postgres: %v", err)
	}
	defer repository.Close()

	queue := tasks.NewQueue(cfg.RedisAddr)
	defer queue.Close()

	handler := httpapi.New(httpapi.Options{
		Store:      repository,
		Queue:      queue,
		AIProvider: ai.MockProvider{},
		AdminToken: cfg.AdminToken,
	})

	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("api listening on %s", cfg.HTTPAddr)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("api server: %v", err)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown api: %v", err)
	}
}
