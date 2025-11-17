package policy_test

import (
	"fmt"

	"github.com/fandango/styr-core/policy"
	pg_query "github.com/pganalyze/pg_query_go/v6"
)

// ExampleEvaluate demonstrates how to use the policy evaluation system
func ExampleEvaluate() {
	// Parse a SQL query
	query := "SELECT id, email FROM users WHERE id = 1"
	result, _ := pg_query.Parse(query)
	stmt := result.Stmts[0].Stmt

	// Create a query context with metadata
	ctx := &policy.QueryContext{
		Query:         query,
		StatementType: "SELECT",
		Tables:        []string{"users"},
		Columns:       []string{"id", "email"},
		Statement:     stmt,
		User: &policy.UserContext{
			Username: "john_doe",
			RoleName: "analyst",
		},
	}

	// Evaluate the policy
	allowed := policy.Evaluate(ctx)

	if allowed {
		fmt.Println("Query allowed")
	} else {
		fmt.Println("Query denied")
	}

	// Output: Query allowed
}

// ExampleUserContext demonstrates creating user context for policy evaluation
func ExampleUserContext() {
	user := &policy.UserContext{
		Username: "admin_user",
		RoleName: "administrator",
	}

	fmt.Printf("User: %s, Role: %s\n", user.Username, user.RoleName)

	// Output: User: admin_user, Role: administrator
}

// Example of how future RBAC policy might work
func ExampleEvaluate_futureRBAC() {
	// This is a conceptual example of how RBAC could be implemented

	query := "DELETE FROM sensitive_data WHERE id = 1"
	result, _ := pg_query.Parse(query)
	stmt := result.Stmts[0].Stmt

	ctx := &policy.QueryContext{
		Query:         query,
		StatementType: "DELETE",
		Tables:        []string{"sensitive_data"},
		Columns:       []string{},
		Statement:     stmt,
		User: &policy.UserContext{
			Username: "readonly_user",
			RoleName: "reader",
		},
	}

	// Future implementation would check permissions here:
	// - Does 'reader' role allow DELETE operations?
	// - Does 'reader' role have access to 'sensitive_data' table?
	// - Are there any time-based restrictions?

	allowed := policy.Evaluate(ctx)

	// Currently returns true, but future implementation would return false
	// for a readonly_user attempting a DELETE operation
	fmt.Printf("DELETE allowed for readonly user: %v\n", allowed)

	// Output: DELETE allowed for readonly user: true
}
