package proxy

import (
	"reflect"
	"testing"

	pg_query "github.com/pganalyze/pg_query_go/v6"
)

func TestExtractColumns(t *testing.T) {
	tests := []struct {
		name         string
		query        string
		expectedCols []string
	}{
		{
			name:         "SELECT specific columns",
			query:        "SELECT id, name, email FROM users",
			expectedCols: []string{"id", "name", "email"},
		},
		{
			name:         "SELECT wildcard",
			query:        "SELECT * FROM users",
			expectedCols: []string{"*"},
		},
		{
			name:         "SELECT with alias",
			query:        "SELECT id, name as user_name FROM users",
			expectedCols: []string{"id", "user_name"},
		},
		{
			name:         "SELECT with table prefix",
			query:        "SELECT users.id, users.name FROM users",
			expectedCols: []string{"id", "name"},
		},
		{
			name:         "INSERT with specific columns",
			query:        "INSERT INTO users (name) VALUES ('test')",
			expectedCols: []string{"name"},
		},
		{
			name:         "INSERT without columns",
			query:        "INSERT INTO users VALUES (1, 'test')",
			expectedCols: []string{"*"},
		},
		{
			name:         "UPDATE statement",
			query:        "UPDATE users SET name = 'updated', email = 'new@email.com' WHERE id = 1",
			expectedCols: []string{"name", "email"},
		},
		{
			name:         "DELETE statement",
			query:        "DELETE FROM users WHERE id = 1",
			expectedCols: []string{"*"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := pg_query.Parse(tt.query)
			if err != nil {
				t.Fatalf("Failed to parse query: %v", err)
			}

			if len(result.Stmts) == 0 {
				t.Fatalf("No statements found in parsed query")
			}

			stmt := result.Stmts[0].Stmt
			columns := extractColumns(stmt)

			if !reflect.DeepEqual(columns, tt.expectedCols) {
				t.Errorf("Expected columns %v, got %v", tt.expectedCols, columns)
			}
		})
	}
}

func TestExtractTables(t *testing.T) {
	tests := []struct {
		name           string
		query          string
		expectedTables []string
	}{
		{
			name:           "SELECT from single table",
			query:          "SELECT * FROM users",
			expectedTables: []string{"users"},
		},
		{
			name:           "INSERT into table",
			query:          "INSERT INTO users (name) VALUES ('test')",
			expectedTables: []string{"users"},
		},
		{
			name:           "UPDATE table",
			query:          "UPDATE users SET name = 'updated'",
			expectedTables: []string{"users"},
		},
		{
			name:           "DELETE from table",
			query:          "DELETE FROM users WHERE id = 1",
			expectedTables: []string{"users"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := pg_query.Parse(tt.query)
			if err != nil {
				t.Fatalf("Failed to parse query: %v", err)
			}

			if len(result.Stmts) == 0 {
				t.Fatalf("No statements found in parsed query")
			}

			stmt := result.Stmts[0].Stmt
			tables := extractTables(stmt)

			if !reflect.DeepEqual(tables, tt.expectedTables) {
				t.Errorf("Expected tables %v, got %v", tt.expectedTables, tables)
			}
		})
	}
}

func TestGetStatementType(t *testing.T) {
	tests := []struct {
		name         string
		query        string
		expectedType string
	}{
		{
			name:         "SELECT statement",
			query:        "SELECT * FROM users",
			expectedType: "SELECT",
		},
		{
			name:         "INSERT statement",
			query:        "INSERT INTO users (name) VALUES ('test')",
			expectedType: "INSERT",
		},
		{
			name:         "UPDATE statement",
			query:        "UPDATE users SET name = 'updated'",
			expectedType: "UPDATE",
		},
		{
			name:         "DELETE statement",
			query:        "DELETE FROM users WHERE id = 1",
			expectedType: "DELETE",
		},
		{
			name:         "CREATE TABLE statement",
			query:        "CREATE TABLE test (id INTEGER)",
			expectedType: "CREATE TABLE",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := pg_query.Parse(tt.query)
			if err != nil {
				t.Fatalf("Failed to parse query: %v", err)
			}

			if len(result.Stmts) == 0 {
				t.Fatalf("No statements found in parsed query")
			}

			stmt := result.Stmts[0].Stmt
			stmtType := getStatementType(stmt)

			if stmtType != tt.expectedType {
				t.Errorf("Expected statement type %s, got %s", tt.expectedType, stmtType)
			}
		})
	}
}
