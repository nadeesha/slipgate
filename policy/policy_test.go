package policy

import (
	"testing"

	"github.com/fandango/slipgate-core/config"
)

func TestUserContext(t *testing.T) {
	user := &UserContext{
		Username: "testuser",
		Group:    "admin",
	}

	if user.Username != "testuser" {
		t.Errorf("Expected username 'testuser', got '%s'", user.Username)
	}
	if user.Group != "admin" {
		t.Errorf("Expected group 'admin', got '%s'", user.Group)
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
			Group:    "reader",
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

func TestEvaluate_BasicAllow(t *testing.T) {
	policyConfig := &config.PolicyConfig{
		Groups: map[string]config.GroupConfig{
			"analysts": {
				Tables: map[string][]config.Policy{
					"users": {
						{
							Name:       "read_user_data",
							Action:     "allow",
							Operations: []string{"SELECT"},
							Columns:    []string{"id", "name", "email"},
						},
					},
				},
			},
		},
	}

	tests := []struct {
		name     string
		query    string
		columns  []string
		expected bool
	}{
		{
			name:     "allowed columns",
			query:    "SELECT id, name FROM users",
			columns:  []string{"id", "name"},
			expected: true,
		},
		{
			name:     "denied column",
			query:    "SELECT password FROM users",
			columns:  []string{"password"},
			expected: false,
		},
		{
			name:     "mixed allowed and denied",
			query:    "SELECT id, password FROM users",
			columns:  []string{"id", "password"},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := &QueryContext{
				Query:         tt.query,
				StatementType: "SELECT",
				Tables:        []string{"users"},
				Columns:       tt.columns,
				User: &UserContext{
					Username: "testuser",
					Group:    "analysts",
				},
			}

			allowed := Evaluate(ctx, policyConfig)
			if allowed != tt.expected {
				t.Errorf("Expected %v, got %v for query: %s", tt.expected, allowed, tt.query)
			}
		})
	}
}

func TestEvaluate_WildcardColumns(t *testing.T) {
	policyConfig := &config.PolicyConfig{
		Groups: map[string]config.GroupConfig{
			"developers": {
				Tables: map[string][]config.Policy{
					"users": {
						{
							Name:       "read_most_fields",
							Action:     "allow",
							Operations: []string{"SELECT"},
							Columns:    []string{"*"},
						},
						{
							Name:       "hide_sensitive_fields",
							Action:     "deny",
							Operations: []string{"SELECT"},
							Columns:    []string{"password", "ssn"},
						},
					},
				},
			},
		},
	}

	tests := []struct {
		name     string
		columns  []string
		expected bool
	}{
		{
			name:     "allowed columns",
			columns:  []string{"id", "name", "email"},
			expected: true,
		},
		{
			name:     "denied password",
			columns:  []string{"password"},
			expected: false,
		},
		{
			name:     "wildcard denied due to explicit deny",
			columns:  []string{"*"},
			expected: false,
		},
		{
			name:     "mix of allowed and denied",
			columns:  []string{"name", "password"},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := &QueryContext{
				Query:         "SELECT FROM users",
				StatementType: "SELECT",
				Tables:        []string{"users"},
				Columns:       tt.columns,
				User: &UserContext{
					Username: "testuser",
					Group:    "developers",
				},
			}

			allowed := Evaluate(ctx, policyConfig)
			if allowed != tt.expected {
				t.Errorf("Expected %v, got %v for columns: %v", tt.expected, allowed, tt.columns)
			}
		})
	}
}

func TestEvaluate_DenyOperation(t *testing.T) {
	policyConfig := &config.PolicyConfig{
		Groups: map[string]config.GroupConfig{
			"analysts": {
				Tables: map[string][]config.Policy{
					"users": {
						{
							Name:       "read_user_data",
							Action:     "allow",
							Operations: []string{"SELECT"},
							Columns:    []string{"id", "name", "email"},
						},
						{
							Name:       "block_modifications",
							Action:     "deny",
							Operations: []string{"INSERT", "UPDATE", "DELETE"},
							Columns:    []string{"*"},
						},
					},
				},
			},
		},
	}

	tests := []struct {
		name      string
		operation string
		columns   []string
		expected  bool
	}{
		{
			name:      "SELECT allowed",
			operation: "SELECT",
			columns:   []string{"id", "name"},
			expected:  true,
		},
		{
			name:      "INSERT denied",
			operation: "INSERT",
			columns:   []string{"name"},
			expected:  false,
		},
		{
			name:      "UPDATE denied",
			operation: "UPDATE",
			columns:   []string{"name"},
			expected:  false,
		},
		{
			name:      "DELETE denied",
			operation: "DELETE",
			columns:   []string{"*"},
			expected:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := &QueryContext{
				Query:         "query",
				StatementType: tt.operation,
				Tables:        []string{"users"},
				Columns:       tt.columns,
				User: &UserContext{
					Username: "testuser",
					Group:    "analysts",
				},
			}

			allowed := Evaluate(ctx, policyConfig)
			if allowed != tt.expected {
				t.Errorf("Expected %v, got %v for operation: %s", tt.expected, allowed, tt.operation)
			}
		})
	}
}

func TestEvaluate_WildcardOperation(t *testing.T) {
	policyConfig := &config.PolicyConfig{
		Groups: map[string]config.GroupConfig{
			"admin": {
				Tables: map[string][]config.Policy{
					"users": {
						{
							Name:       "full_access",
							Action:     "allow",
							Operations: []string{"*"},
							Columns:    []string{"*"},
						},
					},
				},
			},
		},
	}

	tests := []struct {
		name      string
		operation string
		columns   []string
		expected  bool
	}{
		{
			name:      "SELECT allowed",
			operation: "SELECT",
			columns:   []string{"id"},
			expected:  true,
		},
		{
			name:      "INSERT allowed",
			operation: "INSERT",
			columns:   []string{"name"},
			expected:  true,
		},
		{
			name:      "UPDATE allowed",
			operation: "UPDATE",
			columns:   []string{"email"},
			expected:  true,
		},
		{
			name:      "DELETE allowed",
			operation: "DELETE",
			columns:   []string{"*"},
			expected:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := &QueryContext{
				Query:         "query",
				StatementType: tt.operation,
				Tables:        []string{"users"},
				Columns:       tt.columns,
				User: &UserContext{
					Username: "testuser",
					Group:    "admin",
				},
			}

			allowed := Evaluate(ctx, policyConfig)
			if allowed != tt.expected {
				t.Errorf("Expected %v, got %v for operation: %s", tt.expected, allowed, tt.operation)
			}
		})
	}
}

func TestEvaluate_DefaultDeny(t *testing.T) {
	policyConfig := &config.PolicyConfig{
		Groups: map[string]config.GroupConfig{
			"analysts": {
				Tables: map[string][]config.Policy{
					"users": {
						{
							Name:       "read_user_data",
							Action:     "allow",
							Operations: []string{"SELECT"},
							Columns:    []string{"id", "name"},
						},
					},
				},
			},
		},
	}

	tests := []struct {
		name     string
		group    string
		table    string
		expected bool
	}{
		{
			name:     "undefined group",
			group:    "unknown_group",
			table:    "users",
			expected: false,
		},
		{
			name:     "undefined table",
			group:    "analysts",
			table:    "orders",
			expected: false,
		},
		{
			name:     "defined group and table",
			group:    "analysts",
			table:    "users",
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := &QueryContext{
				Query:         "SELECT id FROM table",
				StatementType: "SELECT",
				Tables:        []string{tt.table},
				Columns:       []string{"id"},
				User: &UserContext{
					Username: "testuser",
					Group:    tt.group,
				},
			}

			allowed := Evaluate(ctx, policyConfig)
			if allowed != tt.expected {
				t.Errorf("Expected %v, got %v for group: %s, table: %s", tt.expected, allowed, tt.group, tt.table)
			}
		})
	}
}

func TestEvaluate_MultipleTables(t *testing.T) {
	policyConfig := &config.PolicyConfig{
		Groups: map[string]config.GroupConfig{
			"analysts": {
				Tables: map[string][]config.Policy{
					"users": {
						{
							Name:       "read_users",
							Action:     "allow",
							Operations: []string{"SELECT"},
							Columns:    []string{"*"},
						},
					},
					"orders": {
						{
							Name:       "read_orders",
							Action:     "allow",
							Operations: []string{"SELECT"},
							Columns:    []string{"*"},
						},
					},
				},
			},
		},
	}

	tests := []struct {
		name     string
		tables   []string
		expected bool
	}{
		{
			name:     "both tables allowed",
			tables:   []string{"users", "orders"},
			expected: true,
		},
		{
			name:     "one table not allowed",
			tables:   []string{"users", "payments"},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := &QueryContext{
				Query:         "SELECT FROM tables",
				StatementType: "SELECT",
				Tables:        tt.tables,
				Columns:       []string{"id"},
				User: &UserContext{
					Username: "testuser",
					Group:    "analysts",
				},
			}

			allowed := Evaluate(ctx, policyConfig)
			if allowed != tt.expected {
				t.Errorf("Expected %v, got %v for tables: %v", tt.expected, allowed, tt.tables)
			}
		})
	}
}

func TestEvaluate_NilUser(t *testing.T) {
	policyConfig := &config.PolicyConfig{
		Groups: map[string]config.GroupConfig{},
	}

	ctx := &QueryContext{
		Query:         "SELECT * FROM users",
		StatementType: "SELECT",
		Tables:        []string{"users"},
		Columns:       []string{"*"},
		User:          nil,
	}

	allowed := Evaluate(ctx, policyConfig)
	if allowed {
		t.Errorf("Expected query to be denied for nil user")
	}
}
