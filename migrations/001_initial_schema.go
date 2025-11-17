package migrations

import (
	"database/sql"
	"fmt"

	"github.com/fandango/styr-core/auth"
)

// InitialSchema creates the initial schema and tables
type InitialSchema struct{}

// NewInitialSchema creates a new initial schema migration
func NewInitialSchema() *InitialSchema {
	return &InitialSchema{}
}

// ID returns the migration identifier
func (m *InitialSchema) ID() string {
	return "001_initial_schema"
}

// Up creates the schema and tables
func (m *InitialSchema) Up(db *sql.DB) error {
	rolesTableQuery := fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS %s.%s (
			role_name TEXT PRIMARY KEY,
			config JSONB
		)
	`, auth.Schema, auth.RolesTable)

	if _, err := db.Exec(rolesTableQuery); err != nil {
		return fmt.Errorf("failed to create roles table: %w", err)
	}

	usersTableQuery := fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS %s.%s (
			user_name TEXT PRIMARY KEY,
			password_hash TEXT NOT NULL,
			role_name TEXT NOT NULL,
			FOREIGN KEY (role_name) REFERENCES %s.%s(role_name)
		)
	`, auth.Schema, auth.UsersTable, auth.Schema, auth.RolesTable)

	if _, err := db.Exec(usersTableQuery); err != nil {
		return fmt.Errorf("failed to create users table: %w", err)
	}

	return nil
}

// Down drops the tables
func (m *InitialSchema) Down(db *sql.DB) error {
	// Drop users table first (due to foreign key constraint)
	usersDropQuery := fmt.Sprintf("DROP TABLE IF EXISTS %s.%s CASCADE", auth.Schema, auth.UsersTable)
	if _, err := db.Exec(usersDropQuery); err != nil {
		return fmt.Errorf("failed to drop users table: %w", err)
	}

	rolesDropQuery := fmt.Sprintf("DROP TABLE IF EXISTS %s.%s CASCADE", auth.Schema, auth.RolesTable)
	if _, err := db.Exec(rolesDropQuery); err != nil {
		return fmt.Errorf("failed to drop roles table: %w", err)
	}

	return nil
}
