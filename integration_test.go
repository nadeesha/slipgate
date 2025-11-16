package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"testing"
	"time"

	_ "github.com/lib/pq"

	"github.com/fandango/styr-core/config"
	"github.com/fandango/styr-core/logger"
	"github.com/fandango/styr-core/proxy"
)

func TestProxyIntegration(t *testing.T) {
	t.Log("Verifying postgres is ready...")
	if err := waitForPostgres("postgresql://testuser:testpass@localhost:5432/testdb?sslmode=disable", 30*time.Second); err != nil {
		t.Fatalf("Postgres not ready: %v (Did you run 'make integration-test'?)", err)
	}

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

	srv, err := proxy.NewServer(cfg.Postgres.Listen, cfg.Postgres.Destination, log)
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

	t.Log("Connecting through proxy...")
	proxyDB, err := sql.Open("postgres", "postgresql://testuser:testpass@localhost:5433/testdb?sslmode=disable")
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

	t.Log("Integration test passed!")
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
