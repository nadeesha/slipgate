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
	docker-compose up -d
	@echo "Waiting for postgres to be ready..."
	@sleep 3
	@echo ""
	@echo "PostgreSQL is ready!"
	@echo ""
	@echo "Checking for existing users..."
	@psql "postgresql://serviceuser:servicepass@localhost:5432/slipgate_db?sslmode=disable" \
		-c "SELECT user_name, role_name FROM slipgate.slipgate_users ORDER BY user_name;" 2>/dev/null \
		&& echo "" && echo "✓ Users found in database" \
		|| (echo "⚠ No users found (or schema not initialized)" && \
		    echo "" && \
		    echo "Next steps:" && \
		    echo "  1. Initialize schema: ./slipgate-proxy (Ctrl+C after 'Auth data loaded')" && \
		    echo "  2. Seed users: make seed-users" && \
		    echo "  3. Start proxy: ./slipgate-proxy")
	@echo ""
	@echo "Direct connection: postgresql://serviceuser:servicepass@localhost:5432/slipgate_db?sslmode=disable"
	@echo "Via proxy (after seeding): postgresql://alice:password123@localhost:5433/slipgate_db?sslmode=disable"

dev-db-down:
	@echo "Stopping development database..."
	docker-compose down

seed-users:
	@echo "Seeding database with sample users..."
	@psql "postgresql://serviceuser:servicepass@localhost:5432/slipgate_db?sslmode=disable" \
		-f docker/init-users.sql
	@echo ""
	@echo "✓ Users seeded successfully!"
	@echo ""
	@echo "Available users:"
	@psql "postgresql://serviceuser:servicepass@localhost:5432/slipgate_db?sslmode=disable" \
		-c "SELECT user_name, role_name FROM slipgate.slipgate_users ORDER BY user_name;"
	@echo ""
	@echo "All users have password: password123"
	@echo ""
	@echo "Connect via proxy: psql \"postgresql://alice:password123@localhost:5433/slipgate_db?sslmode=disable\""

dev-db-reset:
	@echo "Resetting development database (removes all data)..."
	docker-compose down -v
	@echo "Starting fresh database..."
	docker-compose up -d
	@sleep 3
	@echo "Database reset complete!"

dev-db-logs:
	docker-compose logs -f postgres

dev: dev-db-up build
	@echo "Starting Slipgate proxy..."
	./$(BINARY_NAME)

clean:
	$(GOCLEAN)
	rm -f $(BINARY_NAME)
	rm -f slipgate.test.yaml
	docker-compose -f docker-compose.test.yml down -v 2>/dev/null || true
	docker-compose down 2>/dev/null || true

deps:
	$(GOMOD) download
	$(GOMOD) tidy

run: build
	./$(BINARY_NAME)

