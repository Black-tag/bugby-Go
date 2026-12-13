# Makefile for Bugby-Go

# Variables
APP_NAME := bugby
BUILD_DIR := bin
MAIN_FILE := cmd/main.go
DOCKER_COMPOSE := docker compose

.PHONY: all build run test lint clean docker-up docker-down db-up bootstrap sqlc migrate dev help

all: build

## help: Show this help message
help:
	@echo "Usage: make [target]"
	@echo ""
	@echo "Targets:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2}'

## build: Build the application binary
build:
	@echo "Building $(APP_NAME)..."
	@mkdir -p $(BUILD_DIR)
	@go build -o $(BUILD_DIR)/$(APP_NAME) $(MAIN_FILE)

## run: Run the application locally
run:
	@echo "Running $(APP_NAME)..."
	@go run $(MAIN_FILE)

## test: Run tests with race detection
test:
	@echo "Running tests..."
	@go test -race -v ./...

## lint: Run golangci-lint
lint:
	@echo "Running linter..."
	@golangci-lint run --no-config --verbose



## clean: Clean up build artifacts
clean:
	@echo "Cleaning up..."
	@rm -rf $(BUILD_DIR)

## db-up: Start Postgres + Redis only (local port 5433)
db-up:
	@echo "Starting Postgres and Redis..."
	@$(DOCKER_COMPOSE) up -d db redis

## bootstrap: Migrate DB, refresh schema.sql, run sqlc generate
bootstrap:
	@chmod +x scripts/local_migrate_and_generate.sh
	@./scripts/local_migrate_and_generate.sh

## sqlc: Regenerate database package from queries
sqlc:
	@sqlc generate

## migrate: Run goose migrations (uses .env DB_URL if set)
migrate:
	@goose -dir internal/db/migrations postgres "$${DB_URL:-postgres://postgres:postgres@localhost:5433/bugby?sslmode=disable}" up

## dev: Start DB, bootstrap schema/sqlc, run API
dev: db-up bootstrap run

## docker-up: Start Docker services
docker-up:
	@echo "Starting Docker services..."
	@$(DOCKER_COMPOSE) up -d --build

## docker-down: Stop Docker services
docker-down:
	@echo "Stopping Docker services..."
	@$(DOCKER_COMPOSE) down
