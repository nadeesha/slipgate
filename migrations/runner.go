package migrations

import (
	"database/sql"
	"fmt"
	"sort"

	"github.com/fandango/styr-core/auth"
	_ "github.com/lib/pq"
)

// Runner handles migration execution
type Runner struct {
	db         *sql.DB
	migrations []Migration
}

// NewRunner creates a new migration runner
func NewRunner(connectionString string) (*Runner, error) {
	db, err := sql.Open("postgres", connectionString)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return &Runner{
		db:         db,
		migrations: []Migration{},
	}, nil
}

// Register adds a migration to the runner
func (r *Runner) Register(m Migration) {
	r.migrations = append(r.migrations, m)
}

// Run executes all pending migrations
func (r *Runner) Run() error {
	if err := r.ensureSchema(); err != nil {
		return fmt.Errorf("failed to ensure schema: %w", err)
	}

	if err := r.ensureMigrationsTable(); err != nil {
		return fmt.Errorf("failed to ensure migrations table: %w", err)
	}

	executed, err := r.getExecutedMigrations()
	if err != nil {
		return fmt.Errorf("failed to get executed migrations: %w", err)
	}

	sort.Slice(r.migrations, func(i, j int) bool {
		return r.migrations[i].ID() < r.migrations[j].ID()
	})

	for _, migration := range r.migrations {
		if _, ok := executed[migration.ID()]; ok {
			continue
		}

		if err := r.executeMigration(migration); err != nil {
			return fmt.Errorf("failed to execute migration %s: %w", migration.ID(), err)
		}
	}

	return nil
}

// Close closes the database connection
func (r *Runner) Close() error {
	return r.db.Close()
}

// ensureSchema creates the schema if it doesn't exist
func (r *Runner) ensureSchema() error {
	query := fmt.Sprintf("CREATE SCHEMA IF NOT EXISTS %s", auth.Schema)
	_, err := r.db.Exec(query)
	return err
}

// ensureMigrationsTable creates the migrations tracking table if it doesn't exist
func (r *Runner) ensureMigrationsTable() error {
	query := fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS %s.styr_migrations (
			id TEXT PRIMARY KEY,
			executed_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
		)
	`, auth.Schema)
	_, err := r.db.Exec(query)
	return err
}

// getExecutedMigrations returns a map of executed migration IDs
func (r *Runner) getExecutedMigrations() (map[string]bool, error) {
	query := fmt.Sprintf("SELECT id FROM %s.styr_migrations", auth.Schema)
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	executed := make(map[string]bool)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		executed[id] = true
	}

	return executed, rows.Err()
}

// executeMigration runs a migration and records it
func (r *Runner) executeMigration(m Migration) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if err := m.Up(r.db); err != nil {
		return err
	}

	query := fmt.Sprintf("INSERT INTO %s.styr_migrations (id) VALUES ($1)", auth.Schema)
	if _, err := tx.Exec(query, m.ID()); err != nil {
		return err
	}

	return tx.Commit()
}
