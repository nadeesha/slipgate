package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"testing"
	"time"

	_ "github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"

	"github.com/fandango/styr-core/auth"
	"github.com/fandango/styr-core/config"
	"github.com/fandango/styr-core/logger"
	"github.com/fandango/styr-core/migrations"
	"github.com/fandango/styr-core/proxy"
)

func TestProxyIntegration(t *testing.T) {
	backendConnStr := "postgresql://testuser:testpass@localhost:5432/testdb?sslmode=disable"

	t.Log("Verifying postgres is ready...")
	if err := waitForPostgres(backendConnStr, 30*time.Second); err != nil {
		t.Fatalf("Postgres not ready: %v (Did you run 'make integration-test'?)", err)
	}

	t.Log("Running database migrations...")
	migrationRunner, err := migrations.NewRunner(backendConnStr)
	if err != nil {
		t.Fatalf("Failed to create migration runner: %v", err)
	}
	defer migrationRunner.Close()

	migrationRunner.Register(migrations.NewInitialSchema())
	if err := migrationRunner.Run(); err != nil {
		t.Fatalf("Failed to run migrations: %v", err)
	}
	t.Log("Migrations completed successfully")

	t.Log("Setting up test users...")
	if err := setupTestUsers(backendConnStr); err != nil {
		t.Fatalf("Failed to setup test users: %v", err)
	}

	t.Log("Loading roles and users into memory...")
	if err := auth.Load(backendConnStr); err != nil {
		t.Fatalf("Failed to load auth data: %v", err)
	}
	t.Log("Auth data loaded successfully")

	testConfig := "styr.test.yaml"
	configContent := `mode: "production"
postgres:
  listen: "localhost:5433"
  destination: "postgresql://testuser:testpass@localhost:5432/testdb?sslmode=disable"
`
	if err := os.WriteFile(testConfig, []byte(configContent), 0644); err != nil {
		t.Fatalf("Failed to write test config: %v", err)
	}
	defer os.Remove(testConfig)

	cfg, err := config.Load(testConfig)
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	log := logger.New(logger.ModeProd)

	srv, err := proxy.NewServer(cfg.Postgres.Listen, cfg.Postgres.Destination, log, &cfg.Policy)
	if err != nil {
		t.Fatalf("Failed to create proxy server: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := srv.Start(ctx); err != nil {
		t.Fatalf("Failed to start proxy server: %v", err)
	}

	defer func() {
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer shutdownCancel()
		srv.Shutdown(shutdownCtx)
	}()

	time.Sleep(500 * time.Millisecond)

	t.Log("Testing valid authentication...")
	proxyDB, err := sql.Open("postgres", "postgresql://alice:alicepass@localhost:5433/testdb?sslmode=disable")
	if err != nil {
		t.Fatalf("Failed to connect through proxy: %v", err)
	}
	defer proxyDB.Close()

	proxyDB.SetConnMaxLifetime(10 * time.Second)
	proxyDB.SetMaxOpenConns(1)
	proxyDB.SetMaxIdleConns(1)

	t.Log("Executing SELECT 1 through proxy...")
	var result int
	err = proxyDB.QueryRow("SELECT 1").Scan(&result)
	if err != nil {
		t.Fatalf("Failed to execute SELECT 1: %v", err)
	}

	if result != 1 {
		t.Errorf("Expected 1, got %d", result)
	}
	t.Log("Valid authentication test passed!")

	t.Log("Testing invalid authentication...")
	invalidDB, err := sql.Open("postgres", "postgresql://alice:wrongpass@localhost:5433/testdb?sslmode=disable")
	if err != nil {
		t.Fatalf("Failed to open invalid connection: %v", err)
	}
	defer invalidDB.Close()

	invalidDB.SetConnMaxLifetime(5 * time.Second)
	invalidDB.SetMaxOpenConns(1)
	invalidDB.SetMaxIdleConns(0)

	err = invalidDB.Ping()
	if err == nil {
		t.Error("Expected authentication failure, but connection succeeded")
	} else {
		t.Logf("Authentication correctly failed: %v", err)
	}

	t.Log("Testing non-existent user...")
	nonExistentDB, err := sql.Open("postgres", "postgresql://nonexistent:somepass@localhost:5433/testdb?sslmode=disable")
	if err != nil {
		t.Fatalf("Failed to open non-existent user connection: %v", err)
	}
	defer nonExistentDB.Close()

	nonExistentDB.SetConnMaxLifetime(5 * time.Second)
	nonExistentDB.SetMaxOpenConns(1)
	nonExistentDB.SetMaxIdleConns(0)

	err = nonExistentDB.Ping()
	if err == nil {
		t.Error("Expected authentication failure for non-existent user, but connection succeeded")
	} else {
		t.Logf("Non-existent user correctly rejected: %v", err)
	}

	t.Log("Integration test passed!")
}

// setupTestUsers creates test users and roles in the database
func setupTestUsers(connStr string) error {
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}
	defer db.Close()

	// Create test role
	_, err = db.Exec("INSERT INTO styr.styr_roles (role_name, config) VALUES ($1, $2) ON CONFLICT (role_name) DO NOTHING",
		"test_role", `{"permissions": ["read", "write"]}`)
	if err != nil {
		return fmt.Errorf("failed to insert test role: %w", err)
	}

	// Hash password for test user
	aliceHash, err := bcrypt.GenerateFromPassword([]byte("alicepass"), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("failed to hash alice password: %w", err)
	}

	bobHash, err := bcrypt.GenerateFromPassword([]byte("bobpass"), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("failed to hash bob password: %w", err)
	}

	// Insert test users
	_, err = db.Exec("INSERT INTO styr.styr_users (user_name, password_hash, role_name) VALUES ($1, $2, $3) ON CONFLICT (user_name) DO UPDATE SET password_hash = $2, role_name = $3",
		"alice", string(aliceHash), "test_role")
	if err != nil {
		return fmt.Errorf("failed to insert alice: %w", err)
	}

	_, err = db.Exec("INSERT INTO styr.styr_users (user_name, password_hash, role_name) VALUES ($1, $2, $3) ON CONFLICT (user_name) DO UPDATE SET password_hash = $2, role_name = $3",
		"bob", string(bobHash), "test_role")
	if err != nil {
		return fmt.Errorf("failed to insert bob: %w", err)
	}

	return nil
}

// waitForPostgres waits for postgres to be ready
func waitForPostgres(connStr string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)

	for time.Now().Before(deadline) {
		db, err := sql.Open("postgres", connStr)
		if err == nil {
			defer db.Close()
			if err := db.Ping(); err == nil {
				return nil
			}
		}
		time.Sleep(1 * time.Second)
	}

	return fmt.Errorf("timeout waiting for postgres")
}
