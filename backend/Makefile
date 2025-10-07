.PHONY: run build test clean fmt lint install-deps

# Variables
BINARY_NAME=durianpay-dashboard
MAIN_PATH=./cmd/main.go
BUILD_DIR=./bin

# Default target
all: clean fmt lint test build

# Install dependencies
install-deps:
	go mod download
	go mod tidy

# Run the application
run:
	go run $(MAIN_PATH)

# Build the application
build:
	mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(BINARY_NAME) $(MAIN_PATH)

# Run tests
test:
	TMPDIR=/tmp go test -v -race -coverprofile=coverage.out ./...

# Show test coverage
coverage: test
	TMPDIR=/tmp go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Format code
fmt:
	go fmt ./...

# Run linter
lint:
	golangci-lint run

# Clean build artifacts
clean:
	rm -rf $(BUILD_DIR)
	rm -f coverage.out coverage.html

# Development server with auto-reload (requires air)
dev:
	cd cmd && air

# Install development tools
install-tools:
	go install github.com/cosmtrek/air@latest
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	go install github.com/swaggo/swag/cmd/swag@latest

# Generate swagger documentation
swagger:
	swag init -g cmd/main.go -o docs

# Generate swagger and run
run-swagger: swagger run

# Docker build
docker-build:
	docker build -t $(BINARY_NAME) .

# Run tests with verbose output
test-verbose:
	go test -v ./...

# Generate mocks (if using mockery)
generate-mocks:
	mockery --all --dir=./internal/domain --output=./test/mocks

# Start server in background
start:
	nohup go run $(MAIN_PATH) > server.log 2>&1 &
	@echo "Server started in background. Check server.log for output."

# Stop background server
stop:
	pkill -f "go run $(MAIN_PATH)" || true

# Health check
health:
	@curl -s http://localhost:8080/health || echo "Server not running"