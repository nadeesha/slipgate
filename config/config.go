package config

import (
	"fmt"
	"os"
	"sync"

	"gopkg.in/yaml.v3"
)

// Config represents the application configuration
type Config struct {
	Postgres  PostgresConfig  `yaml:"postgres"`
	Policy    PolicyConfig    `yaml:"policy"`
	Users     []UserConfig    `yaml:"users"`
	Telemetry TelemetryConfig `yaml:"telemetry"`
	userMap   map[string]*UserConfig
	mu        sync.RWMutex
}

// PostgresConfig holds postgres proxy configuration
type PostgresConfig struct {
	Listen      string    `yaml:"listen"`
	Destination string    `yaml:"destination"`
	TLS         TLSConfig `yaml:"tls"`
}

// TLSConfig holds TLS/SSL configuration
type TLSConfig struct {
	Enabled  bool   `yaml:"enabled"`
	CertFile string `yaml:"cert_file"`
	KeyFile  string `yaml:"key_file"`
}

// TelemetryConfig holds telemetry/observability configuration
type TelemetryConfig struct {
	Enabled        bool   `yaml:"enabled"`
	ServiceName    string `yaml:"service_name"`
	ServiceVersion string `yaml:"service_version"`
	Environment    string `yaml:"environment"`
}

// PolicyConfig holds RBAC policy configuration
type PolicyConfig struct {
	Groups map[string]GroupConfig `yaml:"groups"`
}

// GroupConfig holds policies for a single group
type GroupConfig struct {
	Tables             map[string][]Policy `yaml:"tables"`
	RateLimitPerMinute int                 `yaml:"rate_limit_per_minute"`
}

// Policy represents a single RBAC policy rule
type Policy struct {
	Name       string   `yaml:"name"`
	Action     string   `yaml:"action"`
	Operations []string `yaml:"operations"`
	Columns    []string `yaml:"columns"`
}

// UserConfig represents a user's authentication and authorization information
type UserConfig struct {
	Username       string `yaml:"username"`
	PasswordBcrypt string `yaml:"password_bcrypt"`
	Role           string `yaml:"role"`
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

	// Build user map for fast lookups
	cfg.userMap = make(map[string]*UserConfig)
	for i := range cfg.Users {
		cfg.userMap[cfg.Users[i].Username] = &cfg.Users[i]
	}

	return &cfg, nil
}

// GetUser retrieves a user by username
func (c *Config) GetUser(username string) (*UserConfig, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	user, ok := c.userMap[username]
	return user, ok
}

// GetAllUsers returns all configured users
func (c *Config) GetAllUsers() []UserConfig {
	c.mu.RLock()
	defer c.mu.RUnlock()
	users := make([]UserConfig, len(c.Users))
	copy(users, c.Users)
	return users
}
