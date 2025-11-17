package migrations

import "database/sql"

// Migration represents a database migration
type Migration interface {
	// ID returns the unique identifier for this migration
	ID() string
	// Up executes the migration
	Up(db *sql.DB) error
	// Down rolls back the migration
	Down(db *sql.DB) error
}
