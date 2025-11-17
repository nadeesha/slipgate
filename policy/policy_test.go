package policy

import (
	"testing"

	pg_query "github.com/pganalyze/pg_query_go/v6"
)

func TestEvaluate_AllowsAllQueries(t *testing.T) {
	tests := []struct {
		name          string
		query         string
		statementType string
		tables        []string
		columns       []string
	}{
		{
			name:          "SELECT query",
			query:         "SELECT id, name FROM users",
			statementType: "SELECT",
			tables:        []string{"users"},
			columns:       []string{"id", "name"},
		},
		{
			name:          "INSERT query",
			query:         "INSERT INTO users (name) VALUES ('test')",
			statementType: "INSERT",
			tables:        []string{"users"},
			columns:       []string{},
		},
		{
			name:          "UPDATE query",
			query:         "UPDATE users SET name = 'updated'",
			statementType: "UPDATE",
			tables:        []string{"users"},
			columns:       []string{},
		},
		{
			name:          "DELETE query",
			query:         "DELETE FROM users WHERE id = 1",
			statementType: "DELETE",
			tables:        []string{"users"},
			columns:       []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := pg_query.Parse(tt.query)
			if err != nil {
				t.Fatalf("Failed to parse query: %v", err)
			}

			var stmt *pg_query.Node
			if len(result.Stmts) > 0 {
				stmt = result.Stmts[0].Stmt
			}

			ctx := &QueryContext{
				Query:         tt.query,
				StatementType: tt.statementType,
				Tables:        tt.tables,
				Columns:       tt.columns,
				Statement:     stmt,
				User: &UserContext{
					Username: "testuser",
					RoleName: "testrole",
				},
			}

			allowed := Evaluate(ctx)
			if !allowed {
				t.Errorf("Expected query to be allowed, but it was denied")
			}
		})
	}
}

func TestUserContext(t *testing.T) {
	user := &UserContext{
		Username: "testuser",
		RoleName: "admin",
	}

	if user.Username != "testuser" {
		t.Errorf("Expected username 'testuser', got '%s'", user.Username)
	}
	if user.RoleName != "admin" {
		t.Errorf("Expected role 'admin', got '%s'", user.RoleName)
	}
}

func TestQueryContext(t *testing.T) {
	ctx := &QueryContext{
		Query:         "SELECT * FROM users",
		StatementType: "SELECT",
		Tables:        []string{"users"},
		Columns:       []string{"*"},
		User: &UserContext{
			Username: "testuser",
			RoleName: "reader",
		},
	}

	if ctx.Query != "SELECT * FROM users" {
		t.Errorf("Expected query to be preserved")
	}
	if ctx.StatementType != "SELECT" {
		t.Errorf("Expected statement type 'SELECT'")
	}
	if len(ctx.Tables) != 1 || ctx.Tables[0] != "users" {
		t.Errorf("Expected tables to contain 'users'")
	}
	if ctx.User.Username != "testuser" {
		t.Errorf("Expected user context to be preserved")
	}
}
