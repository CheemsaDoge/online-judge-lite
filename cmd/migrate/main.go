package main

import (
	"log"

	"online-judge-lite/internal/config"
	"online-judge-lite/internal/migrations"
)

func main() {
	cfg := config.Load()
	if err := migrations.Up(cfg.DatabaseURL); err != nil {
		log.Fatalf("run migrations: %v", err)
	}
	log.Println("migrations applied")
}
