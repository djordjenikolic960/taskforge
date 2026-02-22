APP_NAME=taskforge
PORT=8080

DB_URL=postgres://taskforge:taskforge@localhost:5432/taskforge?sslmode=disable

.PHONY: dev run build test fmt tidy lint migrate-up migrate-down docker-up docker-down

# One command for local development:
# 1) Start docker (postgres)
# 2) Apply migrations
# 3) Run API
dev: docker-up migrate-up run

run:
	go run ./cmd/api

build:
	go build -o bin/$(APP_NAME) ./cmd/api

test:
	go test ./...

fmt:
	go fmt ./...

tidy:
	go mod tidy

lint:
	golangci-lint run ./...

migrate-up:
	migrate -path migrations -database "$(DB_URL)" up

migrate-down:
	migrate -path migrations -database "$(DB_URL)" down

docker-up:
	docker compose up -d

docker-down:
	docker compose down