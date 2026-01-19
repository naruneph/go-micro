.PHONY: help build test lint clean docker-build docker-up docker-down docker-logs migrate

# Default target
.DEFAULT_GOAL := help

# Variables
DOCKER_COMPOSE := docker compose -f deployments/compose.yml --env-file .env
DOCKER_COMPOSE_DEV := docker compose -f deployments/compose.yml -f deployments/compose.dev.yml --env-file .env
GO := go

# Auto-discover modules (directories containing go.mod)
MODULES := $(shell find pkg services -name go.mod -exec dirname {} \; 2>/dev/null)
SERVICES := $(shell find services -maxdepth 1 -mindepth 1 -type d 2>/dev/null)

## help: Show this help message
help:
	@echo "Usage: make [target]"
	@echo ""
	@echo "Targets:"
	@sed -n 's/^##//p' $(MAKEFILE_LIST) | column -t -s ':' | sed -e 's/^/ /'

# =============================================================================
# Development
# =============================================================================

## build: Build all services locally
build:
	@echo "Building services..."
	@for svc in $(SERVICES); do \
		if [ -f "$$svc/cmd/server/main.go" ]; then \
			echo "  Building $$(basename $$svc)..."; \
			(cd $$svc && $(GO) build -o ../../bin/$$(basename $$svc) ./cmd/server); \
		fi \
	done
	@echo "Done."

## test: Run all tests
test:
	@echo "Running tests..."
	@status=0; \
	for mod in $(MODULES); do \
		echo "  Testing $$mod..."; \
		(cd $$mod && $(GO) test -v ./...) || status=1; \
	done; \
	exit $$status

## test-coverage: Run tests with coverage
test-coverage:
	@echo "Running tests with coverage..."
	@for mod in $(MODULES); do \
		echo "  Testing $$mod..."; \
		(cd $$mod && $(GO) test -coverprofile=coverage.out ./...); \
	done

## lint: Run linters
lint:
	@echo "Running golangci-lint..."
	@for mod in $(MODULES); do \
		echo "  Linting $$mod..."; \
		(cd $$mod && golangci-lint run); \
	done

## fmt: Format code
fmt:
	@echo "Formatting code..."
	@for mod in $(MODULES); do \
		(cd $$mod && $(GO) fmt ./...); \
	done

## vet: Run go vet
vet:
	@echo "Running go vet..."
	@for mod in $(MODULES); do \
		echo "  Vetting $$mod..."; \
		(cd $$mod && $(GO) vet ./...); \
	done

## clean: Clean build artifacts
clean:
	@echo "Cleaning..."
	rm -rf bin/
	find . -name coverage.out -delete

# =============================================================================
# Docker
# =============================================================================

## docker-build: Build all Docker images
docker-build:
	@echo "Building Docker images..."
	$(DOCKER_COMPOSE) build

## docker-up: Start all services
docker-up:
	@echo "Starting services..."
	$(DOCKER_COMPOSE) up -d

## docker-up-build: Build and start all services
docker-up-build:
	@echo "Building and starting services..."
	$(DOCKER_COMPOSE) up -d --build

## docker-down: Stop all services
docker-down:
	@echo "Stopping services..."
	$(DOCKER_COMPOSE) down

## docker-down-v: Stop all services and remove volumes
docker-down-v:
	@echo "Stopping services and removing volumes..."
	$(DOCKER_COMPOSE) down -v

## docker-logs: View logs for all services
docker-logs:
	$(DOCKER_COMPOSE) logs -f

## docker-logs-svc: View logs for a specific service (usage: make docker-logs-svc SVC=auth)
docker-logs-svc:
	$(DOCKER_COMPOSE) logs -f $(SVC)-service

## docker-ps: Show running containers
docker-ps:
	$(DOCKER_COMPOSE) ps

## docker-restart: Restart all services
docker-restart:
	@echo "Restarting services..."
	$(DOCKER_COMPOSE) restart

## docker-dev: Start services in development mode
docker-dev:
	@echo "Starting services in development mode..."
	$(DOCKER_COMPOSE_DEV) up -d

# =============================================================================
# Database
# =============================================================================

## db-shell: Open PostgreSQL shell
db-shell:
	$(DOCKER_COMPOSE) exec postgres psql -U postgres -d auth_db

## db-migrate: Run database migrations (requires migrate CLI)
db-migrate:
	@echo "Running migrations..."
	migrate -path services/auth/migrations -database "postgres://postgres:postgres@localhost:5432/auth_db?sslmode=disable" up

## db-migrate-down: Rollback last migration
db-migrate-down:
	@echo "Rolling back last migration..."
	migrate -path services/auth/migrations -database "postgres://postgres:postgres@localhost:5432/auth_db?sslmode=disable" down 1

## db-reset: Reset database (WARNING destroys all data)
db-reset:
	@echo "Resetting database..."
	$(DOCKER_COMPOSE) down -v
	$(DOCKER_COMPOSE) up -d postgres
	@echo "Waiting for PostgreSQL to be ready..."
	sleep 5
	@echo "Database reset complete."

# =============================================================================
# Dependencies
# =============================================================================

## deps: Download dependencies for all modules
deps:
	@echo "Downloading dependencies..."
	@for mod in $(MODULES); do \
		echo "  $$mod..."; \
		(cd $$mod && $(GO) mod download); \
	done

## tidy: Tidy dependencies for all modules
tidy:
	@echo "Tidying dependencies..."
	@for mod in $(MODULES); do \
		echo "  $$mod..."; \
		(cd $$mod && $(GO) mod tidy); \
	done

## verify: Verify all modules
verify:
	@echo "Verifying modules..."
	@for mod in $(MODULES); do \
		echo "  $$mod..."; \
		(cd $$mod && $(GO) mod verify); \
	done

# =============================================================================
# Proto
# =============================================================================

## proto: Generate protobuf code
proto:
	@echo "Generating protobuf code..."
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		api/auth/v1/*.proto

## list-modules: List all discovered modules
list-modules:
	@echo "Discovered modules:"
	@for mod in $(MODULES); do echo "  $$mod"; done
