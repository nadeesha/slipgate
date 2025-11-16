package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Config represents the application configuration
type Config struct {
	Postgres PostgresConfig `yaml:"postgres"`
	Mode     string         `yaml:"mode"`
}

// PostgresConfig holds postgres proxy configuration
type PostgresConfig struct {
	Listen      string `yaml:"listen"`
	Destination string `yaml:"destination"`
}

// Load reads and parses the configuration file
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	if cfg.Postgres.Listen == "" {
		return nil, fmt.Errorf("postgres.listen is required")
	}
	if cfg.Postgres.Destination == "" {
		return nil, fmt.Errorf("postgres.destination is required")
	}

	if cfg.Mode == "" {
		cfg.Mode = "development"
	}

	return &cfg, nil
}
