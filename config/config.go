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
	Policy   PolicyConfig   `yaml:"policy"`
}

// PostgresConfig holds postgres proxy configuration
type PostgresConfig struct {
	Listen      string `yaml:"listen"`
	Destination string `yaml:"destination"`
}

// PolicyConfig holds RBAC policy configuration
type PolicyConfig struct {
	Groups map[string]GroupConfig `yaml:"groups"`
}

// GroupConfig holds policies for a single group
type GroupConfig struct {
	Tables map[string][]Policy `yaml:"tables"`
}

// Policy represents a single RBAC policy rule
type Policy struct {
	Name       string   `yaml:"name"`
	Action     string   `yaml:"action"`
	Operations []string `yaml:"operations"`
	Columns    []string `yaml:"columns"`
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
