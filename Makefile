export MAKEFLAGS+=--no-print-directory

APP_NAME := ylotdle-tools
APP_IMPORT := github.com/davidaburns/$(APP_NAME)
BUILD_VERSION := $(shell git describe --tags --abbrev=0)
BUILD_NUMBER := $(shell git rev-list --count HEAD)
BUILD_COMMIT := $(shell git rev-parse --short HEAD)

# Colors for terminal output
GREEN := \033[0;32m
YELLOW := \033[1;33m
NC := \033[0m # No Color

.PHONY: help
help: ## Show this help message
	@echo 'Usage:'
	@echo '  make [target]'
	@echo ''
	@echo 'Targets:'
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  $(GREEN)%-15s$(NC) %s\n", $$1, $$2}'

.PHONY: build
build: ## Build Application
	@echo "$(YELLOW)Building...$(NC)"
	@go build \
		-ldflags="-w -s -X $(APP_IMPORT)/build.name=$(APP_NAME) -X $(APP_IMPORT)/build.version=$(BUILD_VERSION) -X $(APP_IMPORT)/build.buildNumber=$(BUILD_NUMBER) -X $(APP_IMPORT)/build.buildCommit=$(BUILD_COMMIT)" \
		-o ./dist/$(APP_NAME) ./cmd/$(APP_NAME)
	@echo "$(GREEN)Build complete!$(NC)"

.PHONY: run
run: ## Run Application
	@make build && \
	./dist/$(APP_NAME) --path ./dist/ --out ./dist/

.PHONY: clean
clean: ## Remove Docker images
	docker rmi -f $(DOCKER_IMAGE):$(BUILD_VERSION) $(DOCKER_IMAGE):latest 2>/dev/null || true

.PHONY: fmt
fmt:   ## Format files via Golangs formatter
	go fmt ./...

.PHONY: tidy
tidy:  ## Tidy up the module
	go mod tidy

.PHONY: test
test:  ## Run unit tests
	go test ./...
