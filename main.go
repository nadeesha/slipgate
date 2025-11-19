package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/fandango/styr-core/auth"
	"github.com/fandango/styr-core/config"
	"github.com/fandango/styr-core/logger"
	"github.com/fandango/styr-core/migrations"
	"github.com/fandango/styr-core/proxy"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	configPath := "styr.yaml"
	if len(os.Args) > 1 {
		configPath = os.Args[1]
	}

	cfg, err := config.Load(configPath)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	var logMode logger.Mode
	if cfg.Mode == "production" {
		logMode = logger.ModeProd
	} else {
		logMode = logger.ModeDev
	}
	log := logger.New(logMode)

	log.Info("Running database migrations...")
	migrationRunner, err := migrations.NewRunner(cfg.Postgres.Destination)
	if err != nil {
		return fmt.Errorf("failed to create migration runner: %w", err)
	}
	defer migrationRunner.Close()

	migrationRunner.Register(migrations.NewInitialSchema())

	if err := migrationRunner.Run(); err != nil {
		return fmt.Errorf("failed to run migrations: %w", err)
	}
	log.Info("Database migrations completed successfully")

	log.Info("Loading roles and users into memory...")
	if err := auth.Load(cfg.Postgres.Destination); err != nil {
		return fmt.Errorf("failed to load auth data: %w", err)
	}
	log.Info("Auth data loaded successfully")

	srv, err := proxy.NewServer(cfg.Postgres.Listen, cfg.Postgres.Destination, log, &cfg.Policy)
	if err != nil {
		return fmt.Errorf("failed to create server: %w", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := srv.Start(ctx); err != nil {
		return fmt.Errorf("failed to start server: %w", err)
	}

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	<-sigChan

	log.Info("Shutting down gracefully...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("failed to shutdown: %w", err)
	}

	log.Info("Server stopped")
	return nil
}
