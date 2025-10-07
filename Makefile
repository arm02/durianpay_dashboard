.PHONY: help install dev build test clean docker-build docker-up docker-down backend frontend lint health

# Default target
.DEFAULT_GOAL := help

# Colors for output
GREEN := \033[32m
YELLOW := \033[33m
RED := \033[31m
RESET := \033[0m

help: ## Show this help message
	@echo "$(GREEN)Durianpay Dashboard - Available Commands$(RESET)"
	@echo ""
	@awk 'BEGIN {FS = ":.*##"} /^[a-zA-Z_-]+:.*?##/ { printf "  $(YELLOW)%-15s$(RESET) %s\n", $$1, $$2 }' $(MAKEFILE_LIST)

# Development commands
install: 
	@echo "$(GREEN)Installing backend dependencies...$(RESET)"
	cd backend && go mod download && go mod tidy
	@echo "$(GREEN)Installing frontend dependencies...$(RESET)"
	cd frontend && npm install

dev: ## Start both backend and frontend in development mode
	@echo "$(GREEN)Starting development servers...$(RESET)"
	@echo "$(YELLOW)Backend will start on http://localhost:8080$(RESET)"
	@echo "$(YELLOW)Frontend will start on http://localhost:3000$(RESET)"
	@echo "$(YELLOW)Press Ctrl+C to stop all servers$(RESET)"
	@echo ""
	@trap 'kill %1 %2 2>/dev/null; exit' INT; \
	cd backend && make run & \
	cd frontend && make dev & \
	wait

# Individual service commands
backend: 
	@echo "$(GREEN)Starting backend server...$(RESET)"
	cd backend && make run

frontend:
	@echo "$(GREEN)Starting frontend server...$(RESET)"
	cd frontend && make dev

# Build commands
build: 
	@echo "$(GREEN)Building backend...$(RESET)"
	cd backend && make build
	@echo "$(GREEN)Building frontend...$(RESET)"
	cd frontend && make build

build-backend:
	cd backend && make build

build-frontend:
	cd frontend && make build

# Test commands
test: 
	@echo "$(GREEN)Running backend tests...$(RESET)"
	cd backend && make test
	@echo "$(GREEN)Running frontend tests...$(RESET)"
	cd frontend && make test

test-backend:
	cd backend && make test

test-frontend:
	cd frontend && make test

test-coverage:
	@echo "$(GREEN)Generating backend coverage...$(RESET)"
	cd backend && make coverage
	@echo "$(GREEN)Generating frontend coverage...$(RESET)"
	cd frontend && make test-coverage

# Code quality commands
lint: 
	@echo "$(GREEN)Linting backend...$(RESET)"
	cd backend && make lint
	@echo "$(GREEN)Linting frontend...$(RESET)"
	cd frontend && make lint

fmt: ## Format code for both backend and frontend
	@echo "$(GREEN)Formatting backend code...$(RESET)"
	cd backend && make fmt
	@echo "$(GREEN)Formatting frontend code...$(RESET)"
	cd frontend && make lint-fix

# Docker commands
docker-build:
	@echo "$(GREEN)Building Docker images...$(RESET)"
	docker-compose build

docker-up:
	@echo "$(GREEN)Starting services with Docker Compose...$(RESET)"
	docker-compose up -d
	@echo "$(YELLOW)Services started:$(RESET)"
	@echo "  Backend:  http://localhost:8080"
	@echo "  Frontend: http://localhost:3000"

docker-down:
	@echo "$(GREEN)Stopping Docker services...$(RESET)"
	docker-compose down

docker-logs:
	docker-compose logs -f

docker-clean:
	@echo "$(GREEN)Cleaning up Docker resources...$(RESET)"
	docker-compose down -v --remove-orphans
	docker system prune -f

# Environment setup
setup:
	@echo "$(GREEN)Setting up development environment...$(RESET)"
	@echo "Checking prerequisites..."
	@command -v go >/dev/null 2>&1 || { echo "$(RED)Go is required but not installed$(RESET)"; exit 1; }
	@command -v node >/dev/null 2>&1 || { echo "$(RED)Node.js is required but not installed$(RESET)"; exit 1; }
	@command -v npm >/dev/null 2>&1 || { echo "$(RED)npm is required but not installed$(RESET)"; exit 1; }
	@echo "$(GREEN)Prerequisites check passed!$(RESET)"
	@echo "Installing dependencies..."
	$(MAKE) install
	@echo "$(GREEN)Environment setup complete!$(RESET)"
	@echo ""
	@echo "$(YELLOW)Next steps:$(RESET)"
	@echo "  1. Run 'make dev' to start development servers"
	@echo "  2. Open http://localhost:3000 in your browser"
	@echo "  3. Use these demo credentials:"
	@echo "     CS User: cs@durianpay.com / password123"
	@echo "     Operation User: operation@durianpay.com / password123"

# Health and status checks
health:
	@echo "$(GREEN)Checking service health...$(RESET)"
	@echo -n "Backend: "
	@curl -s http://localhost:8080/health > /dev/null && echo "$(GREEN)✓ Running$(RESET)" || echo "$(RED)✗ Not running$(RESET)"
	@echo -n "Frontend: "
	@curl -s http://localhost:3000 > /dev/null && echo "$(GREEN)✓ Running$(RESET)" || echo "$(RED)✗ Not running$(RESET)"

status: health

# Cleanup commands
clean:
	@echo "$(GREEN)Cleaning build artifacts...$(RESET)"
	cd backend && make clean
	cd frontend && make clean

clean-all: clean docker-clean ## Clean everything including Docker resources

# Production deployment helpers
deploy-build:
	@echo "$(GREEN)Building for production...$(RESET)"
	$(MAKE) clean
	$(MAKE) test
	$(MAKE) build

# Development utilities
logs:
	@echo "$(YELLOW)Use Ctrl+C to stop viewing logs$(RESET)"
	@tail -f backend/server.log frontend/dev.log 2>/dev/null || echo "No log files found. Start services first."

# Quick start command
start: setup dev 

# Production start
prod: 
	@echo "$(GREEN)Starting production environment...$(RESET)"
	docker-compose -f docker-compose.yml --profile production up -d

# Stop all services
stop:
	@echo "$(GREEN)Stopping all services...$(RESET)"
	@-pkill -f "go run.*main.go" 2>/dev/null || true
	@-pkill -f "vite" 2>/dev/null || true
	@-docker-compose down 2>/dev/null || true
	@echo "$(GREEN)All services stopped$(RESET)"