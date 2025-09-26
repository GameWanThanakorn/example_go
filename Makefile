# Variables
BINARY_NAME=api
BUILD_DIR=bin
CMD_DIR=cmd/api

# Colors for terminal output
RED=\033[0;31m
GREEN=\033[0;32m
YELLOW=\033[1;33m
BLUE=\033[0;34m
NC=\033[0m # No Color

.PHONY: help build run test clean docker-up docker-down dev tidy

# Default target
help: ## Show this help message
	@echo "$(BLUE)Backend Challenge - Available Commands:$(NC)"
	@echo ""
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "$(GREEN)%-15s$(NC) %s\n", $$1, $$2}'

build: ## Build the application binary
	@echo "$(YELLOW)Building $(BINARY_NAME)...$(NC)"
	@mkdir -p $(BUILD_DIR)
	@go build -o $(BUILD_DIR)/$(BINARY_NAME) ./$(CMD_DIR)
	@echo "$(GREEN)✅ Build complete: $(BUILD_DIR)/$(BINARY_NAME)$(NC)"

run: build ## Build and run the application
	@echo "$(YELLOW)Starting $(BINARY_NAME)...$(NC)"
	@./$(BUILD_DIR)/$(BINARY_NAME)

dev: ## Run the application with hot reload (requires air: go install github.com/cosmtrek/air@latest)
	@echo "$(YELLOW)Starting development server with hot reload...$(NC)"
	@air -c .air.toml

test: ## Run all tests
	@echo "$(YELLOW)Running tests...$(NC)"
	@go test -v ./...

test-coverage: ## Run tests with coverage report
	@echo "$(YELLOW)Running tests with coverage...$(NC)"
	@go test -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "$(GREEN)✅ Coverage report generated: coverage.html$(NC)"

tidy: ## Tidy up go modules
	@echo "$(YELLOW)Tidying up modules...$(NC)"
	@go mod tidy
	@echo "$(GREEN)✅ Modules tidied$(NC)"

clean: ## Clean build artifacts
	@echo "$(YELLOW)Cleaning build artifacts...$(NC)"
	@rm -rf $(BUILD_DIR)
	@rm -f coverage.out coverage.html
	@echo "$(GREEN)✅ Clean complete$(NC)"

docker-up: ## Start Docker services
	@echo "$(YELLOW)Starting Docker services...$(NC)"
	@docker-compose up -d
	@echo "$(GREEN)✅ Docker services started$(NC)"

docker-down: ## Stop Docker services
	@echo "$(YELLOW)Stopping Docker services...$(NC)"
	@docker-compose down
	@echo "$(GREEN)✅ Docker services stopped$(NC)"

docker-logs: ## View Docker logs
	@echo "$(YELLOW)Viewing Docker logs...$(NC)"
	@docker-compose logs -f

docker-build: ## Build Docker image
	@echo "$(YELLOW)Building Docker image...$(NC)"
	@docker build -t backend-challenge:latest .
	@echo "$(GREEN)✅ Docker image built$(NC)"

docker-restart: docker-down docker-up ## Restart Docker services

format: ## Format Go code
	@echo "$(YELLOW)Formatting code...$(NC)"
	@go fmt ./...
	@echo "$(GREEN)✅ Code formatted$(NC)"

lint: ## Run linter (requires golangci-lint)
	@echo "$(YELLOW)Running linter...$(NC)"
	@golangci-lint run
	@echo "$(GREEN)✅ Linting complete$(NC)"

deps: ## Download dependencies
	@echo "$(YELLOW)Downloading dependencies...$(NC)"
	@go mod download
	@echo "$(GREEN)✅ Dependencies downloaded$(NC)"

install-tools: ## Install development tools
	@echo "$(YELLOW)Installing development tools...$(NC)"
	@go install github.com/cosmtrek/air@latest
	@go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	@echo "$(GREEN)✅ Development tools installed$(NC)"

all: clean tidy build test ## Clean, tidy, build and test

# Database commands
db-seed: ## Seed database with sample data
	@echo "$(YELLOW)Seeding database...$(NC)"
	@go run scripts/seed.go
	@echo "$(GREEN)✅ Database seeded$(NC)"

db-reset: ## Reset database
	@echo "$(YELLOW)Resetting database...$(NC)"
	@docker-compose exec mongodb mongo userdb --eval "db.dropDatabase()"
	@echo "$(GREEN)✅ Database reset$(NC)"

# API testing commands
api-test: ## Test API endpoints (requires curl)
	@echo "$(YELLOW)Testing API endpoints...$(NC)"
	@./scripts/test-api.sh

health-check: ## Check API health
	@echo "$(YELLOW)Checking API health...$(NC)"
	@curl -s http://localhost:8080/health | jq .

# Documentation
docs: ## Generate API documentation
	@echo "$(YELLOW)Generating API documentation...$(NC)"
	@echo "$(BLUE)Open README.md for API documentation$(NC)"