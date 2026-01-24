.PHONY: build test clean docker-build docker-push docker-build-dev run fmt lint help build-web dev-web build-all

# Variables
APP_NAME=kube-escalator
DOCKER_IMAGE=kube-escalator
DOCKER_TAG=v0.1.0
BIN_DIR=bin
CMD_DIR=cmd/server
WEB_DIR=web/kube-escalator-react
WEB_DIST=internal/server/web/dist

# Default target
all: build

# Build web UI (React/Next.js)
build-web:
	@echo "Building React web UI..."
	@cd $(WEB_DIR) && npm install && npm run build
	@echo "React web UI built to $(WEB_DIST)"

# Development server for web UI
dev-web:
	@echo "Starting React web UI development server..."
	@cd $(WEB_DIR) && npm run dev

# Build the application (backend only)
build:
	@echo "Building $(APP_NAME)..."
	@mkdir -p $(BIN_DIR)
	@go build -o $(BIN_DIR)/$(APP_NAME) ./$(CMD_DIR)
	@echo "Build complete: $(BIN_DIR)/$(APP_NAME)"

# Build all (web + backend)
build-all: clean build-web build
	@echo "Full build complete: $(BIN_DIR)/$(APP_NAME)"

# Run tests
test:
	@echo "Running tests..."
	@go test -v -cover ./...

# Clean build artifacts
clean:
	@echo "Cleaning..."
	@rm -rf $(BIN_DIR)
	@rm -rf $(WEB_DIST)
	@go clean

# Build Docker image (production - multi-stage build)
docker-build:
	@echo "Building Docker image with multi-stage build..."
	@docker build -t $(DOCKER_IMAGE):$(DOCKER_TAG) -f Dockerfile .
	@docker tag $(DOCKER_IMAGE):$(DOCKER_TAG) $(DOCKER_IMAGE):latest
	@echo "Docker image built: $(DOCKER_IMAGE):$(DOCKER_TAG)"

# Build Docker image for development (binary built on host)
docker-build-dev: build-web
	@echo "Building binary for linux/amd64..."
	@mkdir -p $(BIN_DIR)
	@GOOS=linux GOARCH=amd64 go build -o $(BIN_DIR)/$(APP_NAME) ./$(CMD_DIR)
	@echo "Building Docker image for development..."
	@docker build --platform=linux/amd64 -f Dockerfile-dev -t $(DOCKER_IMAGE):dev .
	@echo "Docker dev image built: $(DOCKER_IMAGE):dev"

# Push Docker image
docker-push:
	@echo "Pushing Docker image..."
	@docker push $(DOCKER_IMAGE):$(DOCKER_TAG)
	@docker push $(DOCKER_IMAGE):latest

# Run the application locally
run: build
	@echo "Running $(APP_NAME)..."
	@./$(BIN_DIR)/$(APP_NAME) --config examples/config.yaml

# Format code
fmt:
	@echo "Formatting code..."
	@go fmt ./...

# Run linter
lint:
	@echo "Running linter..."
	@golangci-lint run

# Download dependencies
deps:
	@echo "Downloading dependencies..."
	@go mod download
	@go mod tidy

# Help
help:
	@echo "Available targets:"
	@echo "  build          - Build backend application"
	@echo "  build-web      - Build React web UI"
	@echo "  dev-web        - Start React web UI development server"
	@echo "  build-all      - Build both web UI and backend"
	@echo "  test           - Run tests"
	@echo "  clean          - Clean build artifacts (binary and web dist)"
	@echo "  docker-build   - Build production Docker image (multi-stage)"
	@echo "  docker-push    - Push Docker image"
	@echo "  docker-build-dev - Build Docker image for development (fast, binary built on host)"
	@echo "  run            - Build and run locally"
	@echo "  fmt            - Format code"
	@echo "  lint           - Run linter"
	@echo "  deps           - Download dependencies"
	@echo "  help           - Show this help message"
