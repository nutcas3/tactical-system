.PHONY: help install dev build clean docker-up docker-down test

# Colors for output
BLUE := \033[0;34m
GREEN := \033[0;32m
YELLOW := \033[0;33m
RED := \033[0;31m
NC := \033[0m # No Color

help: ## Show this help message
	@echo "$(BLUE)Tactical Intelligence Platform - Available Commands$(NC)"
	@echo ""
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  $(GREEN)%-20s$(NC) %s\n", $$1, $$2}'

install: ## Install all dependencies
	@echo "$(BLUE)Installing dependencies...$(NC)"
	@echo "$(YELLOW)→ Go tactical engine$(NC)"
	cd services/tactical-engine && go mod download
	@echo "$(YELLOW)→ Python analytics$(NC)"
	cd services/analytics && pip install -r requirements.txt
	@echo "$(YELLOW)→ React dashboard$(NC)"
	cd services/dash && npm install
	@echo "$(GREEN)✓ All dependencies installed$(NC)"

dev: ## Run all services in development mode
	@echo "$(BLUE)Starting all services...$(NC)"
	@$(MAKE) -j4 dev-engine dev-analytics dev-dash dev-infra

dev-infra: ## Start infrastructure (NATS, TimescaleDB, Redis)
	@echo "$(YELLOW)→ Starting infrastructure...$(NC)"
	docker-compose up -d nats timescaledb redis
	@echo "$(GREEN)✓ Infrastructure running$(NC)"

dev-engine: ## Run Go tactical engine
	@echo "$(YELLOW)→ Starting tactical engine...$(NC)"
	cd services/tactical-engine && \
		export NATS_URL=nats://localhost:4222 && \
		export DB_HOST=localhost && \
		export DB_PORT=5432 && \
		export DB_NAME=tactical_intelligence && \
		export DB_USER=coach && \
		export DB_PASSWORD=tactical_pass_2024 && \
		export REDIS_URL=localhost:6379 && \
		export DEFAULT_STYLE=gegenpressing && \
		export LOG_LEVEL=info && \
		go run cmd/main.go

dev-analytics: ## Run Python analytics service
	@echo "$(YELLOW)→ Starting analytics engine...$(NC)"
	cd services/analytics && \
		export DB_HOST=localhost && \
		export DB_PORT=5432 && \
		export DB_NAME=tactical_intelligence && \
		export DB_USER=coach && \
		export DB_PASSWORD=tactical_pass_2024 && \
		export REDIS_URL=localhost:6379 && \
		export PORT=8000 && \
		python main.py

dev-dash: ## Run React dashboard
	@echo "$(YELLOW)→ Starting dashboard...$(NC)"
	cd services/dash && npm run dev

build: ## Build all services
	@echo "$(BLUE)Building all services...$(NC)"
	@echo "$(YELLOW)→ Building Go tactical engine$(NC)"
	cd services/tactical-engine && go build -o ../../bin/tactical-engine cmd/main.go
	@echo "$(YELLOW)→ Building React dashboard$(NC)"
	cd services/dash && npm run build
	@echo "$(GREEN)✓ All services built$(NC)"

docker-up: ## Start all services with Docker Compose
	@echo "$(BLUE)Starting Docker services...$(NC)"
	docker-compose up -d
	@echo "$(GREEN)✓ All services running$(NC)"
	@echo ""
	@echo "$(BLUE)Service URLs:$(NC)"
	@echo "  Dashboard:  $(GREEN)http://localhost:3000$(NC)"
	@echo "  Engine API: $(GREEN)http://localhost:8080$(NC)"
	@echo "  Analytics:  $(GREEN)http://localhost:8000$(NC)"
	@echo "  NATS:       $(GREEN)http://localhost:8222$(NC)"

docker-down: ## Stop all Docker services
	@echo "$(YELLOW)Stopping Docker services...$(NC)"
	docker-compose down
	@echo "$(GREEN)✓ Services stopped$(NC)"

docker-clean: ## Stop and remove all Docker volumes
	@echo "$(RED)Cleaning Docker services and volumes...$(NC)"
	docker-compose down -v
	@echo "$(GREEN)✓ Cleaned$(NC)"

docker-logs: ## Show logs from all services
	docker-compose logs -f

docker-ps: ## Show running Docker services
	docker-compose ps

test-engine: ## Run Go tests
	@echo "$(BLUE)Running Go tests...$(NC)"
	cd services/tactical-engine && go test ./... -v

test-analytics: ## Run Python tests
	@echo "$(BLUE)Running Python tests...$(NC)"
	cd services/analytics && pytest tests/ -v

test: test-engine test-analytics ## Run all tests

clean: ## Clean build artifacts
	@echo "$(YELLOW)Cleaning build artifacts...$(NC)"
	rm -rf bin/
	rm -rf services/dash/dist/
	rm -rf services/dash/node_modules/
	@echo "$(GREEN)✓ Cleaned$(NC)"

statsbomb-setup: ## Download StatsBomb open data
	@echo "$(BLUE)Setting up StatsBomb data...$(NC)"
	@if [ ! -d "data/statsbomb" ]; then \
		git clone https://github.com/statsbomb/open-data.git data/statsbomb; \
		echo "$(GREEN)✓ StatsBomb data downloaded$(NC)"; \
	else \
		echo "$(YELLOW)StatsBomb data already exists$(NC)"; \
	fi

metrica-setup: ## Download Metrica tracking data
	@echo "$(BLUE)Setting up Metrica data...$(NC)"
	@if [ ! -d "data/metrica" ]; then \
		git clone https://github.com/metrica-sports/sample-data.git data/metrica; \
		echo "$(GREEN)✓ Metrica data downloaded$(NC)"; \
	else \
		echo "$(YELLOW)Metrica data already exists$(NC)"; \
	fi

data-setup: statsbomb-setup metrica-setup ## Download all open data sources
	@echo "$(GREEN)✓ All data sources ready$(NC)"

init: install data-setup docker-up ## Initialize entire project
	@echo "$(GREEN)✓ Project initialized!$(NC)"
	@echo ""
	@echo "$(BLUE)Next steps:$(NC)"
	@echo "  1. Visit $(GREEN)http://localhost:3000$(NC) for the dashboard"
	@echo "  2. Run $(GREEN)make dev$(NC) to start development mode"
	@echo "  3. Check $(GREEN)make help$(NC) for more commands"

status: ## Show status of all services
	@echo "$(BLUE)Service Status:$(NC)"
	@echo ""
	@echo "$(YELLOW)Docker Services:$(NC)"
	@docker-compose ps 2>/dev/null || echo "  Not running"
	@echo ""
	@echo "$(YELLOW)Local Ports:$(NC)"
	@lsof -i :3000 -i :8000 -i :8080 -i :4222 -i :5432 -i :6379 2>/dev/null | grep LISTEN || echo "  No services listening"
