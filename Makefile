.PHONY: fmt test build run-api run-worker migrate-up docker-runner dev-up dev-down

fmt:
	gofmt -w cmd internal

test:
	go test ./...

build:
	go build ./cmd/api ./cmd/worker ./cmd/migrate

run-api:
	go run ./cmd/api

run-worker:
	go run ./cmd/worker

migrate-up:
	go run ./cmd/migrate

docker-runner:
	docker build -t online-judge-lite-runner-cpp17:local docker/runner-cpp17

dev-up:
	docker compose up -d postgres redis

dev-down:
	docker compose down

