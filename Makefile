.PHONY: help build run-api run-worker test lint migrate-up migrate-down seed docker-up docker-down

# ── Variables ──────────────────────────────────────────────────
DATABASE_URL ?= postgres://walletpay:walletpay@localhost:5432/walletpay?sslmode=disable
REDIS_ADDR   ?= localhost:6379
MIGRATIONS   ?= ./migrations

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

# ── Build ──────────────────────────────────────────────────────
build: ## Build API and Worker binaries
	@mkdir -p bin
	go build -o bin/api    ./cmd/api
	go build -o bin/worker ./cmd/worker

# ── Run (local) ───────────────────────────────────────────────
run-api: ## Run the API server locally
	go run ./cmd/api

run-worker: ## Run the background worker locally
	go run ./cmd/worker

# ── Test ───────────────────────────────────────────────────────
test: ## Run all tests with race detection
	go test -race -count=1 -cover ./...

test-coverage: ## Run tests and generate HTML coverage
	go test -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

# ── Lint ───────────────────────────────────────────────────────
lint: ## Run golangci-lint
	golangci-lint run ./...

# ── Database ───────────────────────────────────────────────────
migrate-up: ## Apply all pending migrations
	migrate -path $(MIGRATIONS) -database "$(DATABASE_URL)" up

migrate-down: ## Rollback the last migration
	migrate -path $(MIGRATIONS) -database "$(DATABASE_URL)" down 1

migrate-create: ## Create a new migration (usage: make migrate-create NAME=add_foo)
	migrate create -ext sql -dir $(MIGRATIONS) -seq $(NAME)

# ── Seed ───────────────────────────────────────────────────────
seed: ## Seed dev data (merchant, keys, addresses)
	@bash scripts/seed_dev.sh

# ── Docker ─────────────────────────────────────────────────────
docker-up: ## Start all services via Docker Compose
	docker compose up --build -d

docker-down: ## Stop all services
	docker compose down

docker-logs: ## Tail all service logs
	docker compose logs -f

# ── Clean ──────────────────────────────────────────────────────
clean: ## Remove build artifacts
	rm -rf bin/ coverage.out coverage.html tmp/
