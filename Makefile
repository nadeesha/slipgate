.PHONY: all build test integration-test docker-up docker-down clean

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOTEST=$(GOCMD) test
GOCLEAN=$(GOCMD) clean
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod

# Binary name
BINARY_NAME=styr-proxy

all: build test

build:
	$(GOBUILD) -o $(BINARY_NAME) -v

test:
	$(GOTEST) -v -short ./...

integration-test:
	@echo "Starting Docker Compose..."
	@docker-compose -f docker-compose.test.yml up -d
	@echo "Waiting for postgres to be ready..."
	@sleep 5
	@echo "Running integration tests..."
	@$(GOTEST) -v -run TestProxyIntegration -timeout 2m || (echo "Tests failed, cleaning up..."; docker-compose -f docker-compose.test.yml down -v; exit 1)
	@echo "Integration tests completed successfully"
	@echo "Stopping Docker Compose..."
	@docker-compose -f docker-compose.test.yml down -v
	@echo "Cleanup complete"

docker-up:
	@echo "Starting Docker Compose..."
	docker-compose -f docker-compose.test.yml up -d
	@echo "Waiting for postgres to be ready..."
	@sleep 5

docker-down:
	@echo "Stopping Docker Compose..."
	docker-compose -f docker-compose.test.yml down -v

clean:
	$(GOCLEAN)
	rm -f $(BINARY_NAME)
	rm -f styr.test.yaml
	docker-compose -f docker-compose.test.yml down -v 2>/dev/null || true

deps:
	$(GOMOD) download
	$(GOMOD) tidy

run: build
	./$(BINARY_NAME)

