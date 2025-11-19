package policy_test

import (
	"fmt"

	"github.com/fandango/slipgate-core/config"
	"github.com/fandango/slipgate-core/policy"
	pg_query "github.com/pganalyze/pg_query_go/v6"
)

// ExampleEvaluate demonstrates how to use the policy evaluation system
func ExampleEvaluate() {
	// Define policy configuration
	policyConfig := &config.PolicyConfig{
		Groups: map[string]config.GroupConfig{
			"analyst": {
				Tables: map[string][]config.Policy{
					"users": {
						{
							Name:       "read_user_data",
							Action:     "allow",
							Operations: []string{"SELECT"},
							Columns:    []string{"id", "email", "name"},
						},
					},
				},
			},
		},
	}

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
			Group:    "analyst",
		},
	}

	// Evaluate the policy
	allowed := policy.Evaluate(ctx, policyConfig)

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
		Group:    "administrator",
	}

	fmt.Printf("User: %s, Group: %s\n", user.Username, user.Group)

	// Output: User: admin_user, Group: administrator
}

// Example of RBAC policy denying a DELETE operation
func ExampleEvaluate_rbacDeny() {
	// Define policy configuration - reader only has SELECT access
	policyConfig := &config.PolicyConfig{
		Groups: map[string]config.GroupConfig{
			"reader": {
				Tables: map[string][]config.Policy{
					"sensitive_data": {
						{
							Name:       "read_only",
							Action:     "allow",
							Operations: []string{"SELECT"},
							Columns:    []string{"*"},
						},
					},
				},
			},
		},
	}

	query := "DELETE FROM sensitive_data WHERE id = 1"
	result, _ := pg_query.Parse(query)
	stmt := result.Stmts[0].Stmt

	ctx := &policy.QueryContext{
		Query:         query,
		StatementType: "DELETE",
		Tables:        []string{"sensitive_data"},
		Columns:       []string{"*"},
		Statement:     stmt,
		User: &policy.UserContext{
			Username: "readonly_user",
			Group:    "reader",
		},
	}

	// RBAC implementation checks permissions:
	// - Does 'reader' group allow DELETE operations? No - only SELECT is allowed
	// - Result: deny by default

	allowed := policy.Evaluate(ctx, policyConfig)

	fmt.Printf("DELETE allowed for readonly user: %v\n", allowed)

	// Output: DELETE allowed for readonly user: false
}
