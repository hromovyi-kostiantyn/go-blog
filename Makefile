# Makefile for Go Blog project management

# Variables
include .env
export

DOCKER_COMPOSE = docker compose
DOCKER_COMPOSE_FILE = docker-compose.yml

# Colors
GREEN = \033[0;32m
YELLOW = \033[1;33m
RED = \033[0;31m
BLUE = \033[0;34m
NC = \033[0m

.PHONY: help setup build up down restart logs clean backend frontend db migrate

help: ## Show help
	@echo "$(GREEN)Go Blog - Docker commands$(NC)"
	@echo ""
	@awk 'BEGIN {FS = ":.*##"} /^[a-zA-Z_-]+:.*##/ { printf "  $(YELLOW)%-20s$(NC) %s\n", $$1, $$2 }' $(MAKEFILE_LIST)

# =============================================================================
# Setup and configuration
# =============================================================================

setup: ## Initial setup
	@echo "$(GREEN)Setting up project...$(NC)"
	@if [ ! -f .env ]; then \
		cp .env.example .env; \
		echo "$(YELLOW).env file created. Check the settings!$(NC)"; \
	fi
	@echo "$(GREEN)Creating directory structure...$(NC)"
	@mkdir -p tmp docker/postgres docker/nginx migrations cmd/migrate

env: ## Create .env from .env.example
	@if [ ! -f .env ]; then \
		cp .env.example .env; \
		echo "$(GREEN).env file created from .env.example$(NC)"; \
	else \
		echo "$(YELLOW).env file already exists$(NC)"; \
	fi

# =============================================================================
# Docker commands
# =============================================================================

build: ## Build all images
	@echo "$(GREEN)Building Docker images...$(NC)"
	$(DOCKER_COMPOSE) build

up: ## Start all services
	@echo "$(GREEN)Starting services...$(NC)"
	$(DOCKER_COMPOSE) up -d

dev: ## Start in development mode (with logs)
	@echo "$(GREEN)Starting in development mode...$(NC)"
	$(DOCKER_COMPOSE) up

down: ## Stop all services
	@echo "$(YELLOW)Stopping services...$(NC)"
	$(DOCKER_COMPOSE) down

restart: ## Restart all services
	@echo "$(YELLOW)Restarting services...$(NC)"
	$(DOCKER_COMPOSE) restart

# =============================================================================
# Logs and debugging
# =============================================================================

logs: ## Show logs of all services
	$(DOCKER_COMPOSE) logs -f

logs-backend: ## Backend logs
	$(DOCKER_COMPOSE) logs -f backend

logs-frontend: ## Frontend logs
	$(DOCKER_COMPOSE) logs -f frontend

logs-db: ## Database logs
	$(DOCKER_COMPOSE) logs -f postgres

status: ## Container status
	@echo "$(GREEN)Container status:$(NC)"
	$(DOCKER_COMPOSE) ps

# =============================================================================
# Working with services
# =============================================================================

backend: ## Build and restart backend
	@echo "$(GREEN)Restarting backend...$(NC)"
	$(DOCKER_COMPOSE) build backend
	$(DOCKER_COMPOSE) up -d backend

frontend: ## Build and restart frontend
	@echo "$(GREEN)Restarting frontend...$(NC)"
	$(DOCKER_COMPOSE) build frontend
	$(DOCKER_COMPOSE) up -d frontend

db: ## Restart database
	@echo "$(GREEN)Restarting database...$(NC)"
	$(DOCKER_COMPOSE) restart postgres

# =============================================================================
# Connecting to containers
# =============================================================================

shell-backend: ## Enter backend container
	$(DOCKER_COMPOSE) exec backend sh

shell-frontend: ## Enter frontend container
	$(DOCKER_COMPOSE) exec frontend sh

shell-db: ## Connect to database
	$(DOCKER_COMPOSE) exec postgres psql -U $(DB_USERNAME) -d $(DB_DATABASE)

# =============================================================================
# Database migrations
# =============================================================================

migrate-up: ## Run all migrations
	@echo "$(BLUE)Running migrations...$(NC)"
	$(DOCKER_COMPOSE) exec backend migrate -path=./migrations -database "postgres://$(DB_USERNAME):$(DB_PASSWORD)@postgres:5432/$(DB_DATABASE)?sslmode=disable" up

migrate-down: ## Rollback one migration
	@echo "$(YELLOW)Rolling back migration...$(NC)"
	$(DOCKER_COMPOSE) exec backend migrate -path=./migrations -database "postgres://$(DB_USERNAME):$(DB_PASSWORD)@postgres:5432/$(DB_DATABASE)?sslmode=disable" down 1

migrate-down-all: ## Rollback all migrations (CAREFUL!)
	@echo "$(RED)WARNING: Rolling back ALL migrations!$(NC)"
	@read -p "Continue? [y/N] " confirm && [ "$$confirm" = "y" ]
	$(DOCKER_COMPOSE) exec backend migrate -path=./migrations -database "postgres://$(DB_USERNAME):$(DB_PASSWORD)@postgres:5432/$(DB_DATABASE)?sslmode=disable" down -all

migrate-version: ## Show current migration version
	@echo "$(BLUE)Checking migration version...$(NC)"
	$(DOCKER_COMPOSE) exec backend migrate -path=./migrations -database "postgres://$(DB_USERNAME):$(DB_PASSWORD)@postgres:5432/$(DB_DATABASE)?sslmode=disable" version

migrate-force: ## Force set migration version (for recovery)
	@echo "$(RED)WARNING: Force setting migration version!$(NC)"
	@read -p "Enter migration version: " version; \
	$(DOCKER_COMPOSE) exec backend migrate -path=./migrations -database "postgres://$(DB_USERNAME):$(DB_PASSWORD)@postgres:5432/$(DB_DATABASE)?sslmode=disable" force $$version

migrate-create: ## Create new migration (usage: make migrate-create NAME=create_table_name)
	@if [ -z "$(NAME)" ]; then \
		echo "$(RED)Specify migration name: make migrate-create NAME=create_table_name$(NC)"; \
		exit 1; \
	fi
	@echo "$(GREEN)Creating new migration: $(NAME)$(NC)"
	$(DOCKER_COMPOSE) exec backend migrate create -ext sql -dir ./migrations -seq $(NAME)

migrate-status: ## Show status of all migrations
	@echo "$(BLUE)Migration status:$(NC)"
	$(DOCKER_COMPOSE) exec backend sh -c "ls -la migrations/ | grep -E '\.(up|down)\.sql'"

# =============================================================================
# Local migrations (without Docker)
# =============================================================================

migrate-up-local: ## Run migrations locally
	@echo "$(BLUE)Running migrations locally...$(NC)"
	migrate -path=./migrations -database "postgres://$(DB_USERNAME):$(DB_PASSWORD)@localhost:$(FORWARD_DB_PORT)/$(DB_DATABASE)?sslmode=disable" up

migrate-down-local: ## Rollback migration locally
	@echo "$(YELLOW)Rolling back migration locally...$(NC)"
	migrate -path=./migrations -database "postgres://$(DB_USERNAME):$(DB_PASSWORD)@localhost:$(FORWARD_DB_PORT)/$(DB_DATABASE)?sslmode=disable" down 1

# =============================================================================
# Working with data
# =============================================================================

db-reset: ## Recreate database (CAREFUL!)
	@echo "$(RED)WARNING: This will delete all data!$(NC)"
	@read -p "Continue? [y/N] " confirm && [ "$$confirm" = "y" ]
	$(DOCKER_COMPOSE) exec postgres psql -U postgres -c "DROP DATABASE IF EXISTS $(DB_DATABASE);"
	$(DOCKER_COMPOSE) exec postgres psql -U postgres -c "CREATE DATABASE $(DB_DATABASE);"
	@echo "$(GREEN)Database recreated. Run migrations: make migrate-up$(NC)"

db-seed: ## Fill database with test data
	@echo "$(GREEN)Filling database with test data...$(NC)"
	$(DOCKER_COMPOSE) exec backend go run scripts/seed.go

db-backup: ## Create database backup
	@echo "$(GREEN)Creating backup...$(NC)"
	$(DOCKER_COMPOSE) exec postgres pg_dump -U $(DB_USERNAME) $(DB_DATABASE) > backup_$(shell date +%Y%m%d_%H%M%S).sql

# =============================================================================
# Testing
# =============================================================================

test: ## Run tests
	@echo "$(GREEN)Running tests...$(NC)"
	$(DOCKER_COMPOSE) exec backend go test ./...

test-coverage: ## Tests with coverage
	@echo "$(GREEN)Running tests with coverage...$(NC)"
	$(DOCKER_COMPOSE) exec backend go test -coverprofile=coverage.out ./...
	$(DOCKER_COMPOSE) exec backend go tool cover -html=coverage.out -o coverage.html

test-integration: ## Integration tests
	@echo "$(GREEN)Running integration tests...$(NC)"
	$(DOCKER_COMPOSE) exec backend go test -tags=integration ./tests/...

# =============================================================================
# Cleanup
# =============================================================================

clean: ## Clean unused resources
	@echo "$(YELLOW)Cleaning Docker resources...$(NC)"
	docker system prune -f

clean-all: ## Full cleanup (CAREFUL!)
	@echo "$(RED)WARNING: This will delete ALL Docker data!$(NC)"
	@read -p "Continue? [y/N] " confirm && [ "$$confirm" = "y" ]
	$(DOCKER_COMPOSE) down -v
	docker system prune -af
	docker volume prune -f

# =============================================================================
# Utilities
# =============================================================================

install-deps: ## Install Go dependencies
	@echo "$(GREEN)Installing Go dependencies...$(NC)"
	go mod download
	go mod tidy

update-deps: ## Update dependencies
	@echo "$(GREEN)Updating dependencies...$(NC)"
	go get -u ./...
	go mod tidy

lint: ## Check code with linter
	@echo "$(GREEN)Checking code with linter...$(NC)"
	$(DOCKER_COMPOSE) exec backend golangci-lint run

format: ## Format code
	@echo "$(GREEN)Formatting code...$(NC)"
	$(DOCKER_COMPOSE) exec backend gofmt -w .
	$(DOCKER_COMPOSE) exec backend goimports -w .

# =============================================================================
# Development
# =============================================================================

watch: ## Watch for code changes (hot reload)
	@echo "$(GREEN)Watching for changes...$(NC)"
	$(DOCKER_COMPOSE) logs -f backend

api-docs: ## Generate API documentation
	@echo "$(GREEN)Generating API documentation...$(NC)"
	$(DOCKER_COMPOSE) exec backend swag init -g cmd/server/main.go

# =============================================================================
# Health checks
# =============================================================================

health-check: ## Check health of all services
	@echo "$(BLUE)Checking service status...$(NC)"
	@curl -f http://localhost:$(BACKEND_PORT)/health || echo "$(RED)Backend unavailable$(NC)"
	@curl -f http://localhost:$(FRONTEND_PORT) || echo "$(RED)Frontend unavailable$(NC)"

# =============================================================================
# Migration usage examples
# =============================================================================

migrations-help: ## Show migration command examples
	@echo "$(BLUE)Migration command examples:$(NC)"
	@echo ""
	@echo "$(YELLOW)Creating new migration:$(NC)"
	@echo "  make migrate-create NAME=add_avatar_to_users"
	@echo ""
	@echo "$(YELLOW)Running migrations:$(NC)"
	@echo "  make migrate-up"
	@echo ""
	@echo "$(YELLOW)Rolling back migration:$(NC)"
	@echo "  make migrate-down"
	@echo ""
	@echo "$(YELLOW)Checking status:$(NC)"
	@echo "  make migrate-version"
	@echo "  make migrate-status"
	@echo ""
	@echo "$(YELLOW)In case of problems:$(NC)"
	@echo "  make migrate-force VERSION=3"