.PHONY: all build test integration-test docker-up docker-down dev-db-up dev-db-down seed-users dev-db-reset dev-db-logs dev clean

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOTEST=$(GOCMD) test
GOCLEAN=$(GOCMD) clean
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod

# Binary name
BINARY_NAME=slipgate-proxy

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

dev-db-up:
	@echo "Starting development database..."
	docker-compose -f demo/docker-compose.yml up -d
	@echo "Waiting for postgres to be ready..."
	@sleep 3
	@echo ""
	@echo "PostgreSQL is ready!"
	@echo ""
	@echo "Direct connection: postgresql://serviceuser:servicepass@localhost:5432/slipgate_db?sslmode=disable"
	@echo "Via proxy: postgresql://alice:password123@localhost:5433/slipgate_db?sslmode=disable"
	@echo ""
	@echo "Next steps:"
	@echo "  1. Start proxy: ./slipgate-proxy demo/slipgate.yaml"
	@echo "  2. Connect: psql \"postgresql://alice:password123@localhost:5433/slipgate_db?sslmode=disable\""

dev-db-down:
	@echo "Stopping development database..."
	docker-compose -f demo/docker-compose.yml down

dev-db-reset:
	@echo "Resetting development database (removes all data)..."
	docker-compose -f demo/docker-compose.yml down -v
	@echo "Starting fresh database..."
	docker-compose -f demo/docker-compose.yml up -d
	@sleep 3
	@echo "Database reset complete!"

dev-db-logs:
	docker-compose -f demo/docker-compose.yml logs -f postgres

dev: dev-db-up build
	@echo "Starting Slipgate proxy..."
	./$(BINARY_NAME) demo/slipgate.yaml

clean:
	$(GOCLEAN)
	rm -f $(BINARY_NAME)
	rm -f slipgate.test.yaml
	docker-compose -f docker-compose.test.yml down -v 2>/dev/null || true
	docker-compose -f demo/docker-compose.yml down 2>/dev/null || true

deps:
	$(GOMOD) download
	$(GOMOD) tidy

run: build
	./$(BINARY_NAME)

