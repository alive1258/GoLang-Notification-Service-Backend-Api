.PHONY: run-api run-worker build test docker-up docker-down tidy

tidy:
	go mod tidy

run-api:
	go run ./cmd/api

run-worker:
	go run ./cmd/worker

build:
	go build -o bin/api ./cmd/api
	go build -o bin/worker ./cmd/worker

test:
	go test ./... -race -count=1

docker-up:
	docker compose -f deployments/docker/docker-compose.yml up --build

docker-down:
	docker compose -f deployments/docker/docker-compose.yml down -v