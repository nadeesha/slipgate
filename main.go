package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/fandango/slipgate-core/config"
	"github.com/fandango/slipgate-core/logger"
	"github.com/fandango/slipgate-core/proxy"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	configPath := flag.String("config", "slipgate.yaml", "Path to configuration file")
	mode := flag.String("mode", "production", "Mode to run in (development or production)")
	flag.Parse()

	if *mode != "development" && *mode != "production" {
		return fmt.Errorf("invalid mode: %s (must be 'development' or 'production')", *mode)
	}

	cfg, err := config.Load(*configPath)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	var logMode logger.Mode
	if *mode == "production" {
		logMode = logger.ModeProd
	} else {
		logMode = logger.ModeDev
	}

	telemetry := logger.TelemetryConfig{
		Enabled:        cfg.Telemetry.Enabled,
		ServiceName:    cfg.Telemetry.ServiceName,
		ServiceVersion: cfg.Telemetry.ServiceVersion,
		Environment:    cfg.Telemetry.Environment,
	}
	log := logger.NewWithTelemetry(logMode, telemetry)

	log.Info("Users loaded from configuration")

	srv, err := proxy.NewServer(cfg.Postgres.Listen, cfg.Postgres.Destination, log, cfg)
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
