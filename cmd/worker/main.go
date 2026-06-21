package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"

	"github.com/hibiken/asynq"

	"online-judge-lite/internal/config"
	"online-judge-lite/internal/judge"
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

	server := asynq.NewServer(
		asynq.RedisClientOpt{Addr: cfg.RedisAddr},
		asynq.Config{
			Concurrency: cfg.WorkerConcurrency,
			Queues:      map[string]int{"default": 1},
		},
	)
	mux := asynq.NewServeMux()
	handler := tasks.NewJudgeHandler(repository, judge.NewDockerExecutor(cfg.Judge))
	handler.Register(mux)

	go func() {
		<-ctx.Done()
		server.Shutdown()
	}()

	log.Printf("worker started with concurrency=%d", cfg.WorkerConcurrency)
	if err := server.Run(mux); err != nil {
		log.Fatalf("worker: %v", err)
	}
}
