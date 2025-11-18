package policy

import (
	pg_query "github.com/pganalyze/pg_query_go/v6"
)

// UserContext holds user authentication and authorization information
type UserContext struct {
	Username string
	RoleName string
}

// QueryContext contains all parsed information about a SQL query for policy evaluation
type QueryContext struct {
	Query         string
	StatementType string
	Tables        []string
	Columns       []string
	User          *UserContext
	Statement     *pg_query.Node
}

// Evaluate determines whether a query should be allowed based on policy rules
func Evaluate(ctx *QueryContext) bool {
	// TODO:
	return true
}
