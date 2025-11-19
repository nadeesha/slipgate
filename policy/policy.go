package policy

import (
	"strings"

	"github.com/fandango/slipgate-core/config"
	pg_query "github.com/pganalyze/pg_query_go/v6"
)

// UserContext holds user authentication and authorization information
type UserContext struct {
	Username string
	Group    string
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
// Implements the RBAC DSL evaluation algorithm with deny-by-default principle
func Evaluate(qctx *QueryContext, policyConfig *config.PolicyConfig) bool {
	if qctx.User == nil {
		return false
	}

	// Lookup group configuration
	groupConfig, groupExists := policyConfig.Groups[qctx.User.Group]
	if !groupExists {
		return false // No group defined, deny by default
	}

	// Check each table in the query
	for _, table := range qctx.Tables {
		if !evaluateTable(qctx, groupConfig, table) {
			return false
		}
	}

	return true
}

// evaluateTable checks if access to a specific table is allowed
func evaluateTable(qctx *QueryContext, groupConfig config.GroupConfig, table string) bool {
	// Lookup table policies
	tablePolicies, tableExists := groupConfig.Tables[table]
	if !tableExists {
		return false // No policies for table, deny by default
	}

	// Filter policies by operation
	relevantPolicies := filterPoliciesByOperation(tablePolicies, qctx.StatementType)
	if len(relevantPolicies) == 0 {
		return false // No matching policies, deny by default
	}

	// Evaluate each column
	columns := qctx.Columns
	if len(columns) == 0 {
		// If no columns specified, default to wildcard
		columns = []string{"*"}
	}

	for _, column := range columns {
		if !evaluateColumn(column, relevantPolicies) {
			return false // Any denied column denies the whole query
		}
	}

	return true
}

// filterPoliciesByOperation returns policies that match the given operation
func filterPoliciesByOperation(policies []config.Policy, operation string) []config.Policy {
	var filtered []config.Policy
	for _, policy := range policies {
		for _, op := range policy.Operations {
			if op == "*" || strings.EqualFold(op, operation) {
				filtered = append(filtered, policy)
				break
			}
		}
	}
	return filtered
}

// evaluateColumn checks if access to a specific column is allowed
// Evaluation order per DSL spec:
// 1. Explicit DENY → DENY
// 2. Explicit ALLOW → ALLOW
// 3. Wildcard DENY → DENY
// 4. Wildcard ALLOW → ALLOW
// 5. No match → DENY (default)
func evaluateColumn(column string, policies []config.Policy) bool {
	hasExplicitDeny := false
	hasExplicitAllow := false
	hasWildcardDeny := false
	hasWildcardAllow := false

	// Check all policies and track what we find
	for _, policy := range policies {
		for _, policyColumn := range policy.Columns {
			if policyColumn == "*" {
				// Wildcard match
				if strings.EqualFold(policy.Action, "deny") {
					hasWildcardDeny = true
				} else if strings.EqualFold(policy.Action, "allow") {
					hasWildcardAllow = true
				}
			} else if strings.EqualFold(policyColumn, column) || column == "*" {
				// Explicit column match
				// Note: if query has "*", we need to check against explicit columns too
				if strings.EqualFold(policy.Action, "deny") {
					hasExplicitDeny = true
				} else if strings.EqualFold(policy.Action, "allow") {
					hasExplicitAllow = true
				}
			}
		}
	}

	// Handle wildcard column in query - must check all columns don't have explicit denies
	if column == "*" {
		// Collect all explicitly mentioned columns in policies
		explicitColumns := make(map[string]bool)
		for _, policy := range policies {
			for _, policyColumn := range policy.Columns {
				if policyColumn != "*" {
					explicitColumns[strings.ToLower(policyColumn)] = true
				}
			}
		}

		// Check each explicit column
		for col := range explicitColumns {
			if !evaluateColumn(col, policies) {
				return false
			}
		}

		// If we have wildcard allow and no explicit denies blocked us, allow
		if hasWildcardAllow {
			return true
		}
		return false
	}

	// Apply evaluation order
	if hasExplicitDeny {
		return false
	}
	if hasExplicitAllow {
		return true
	}
	if hasWildcardDeny {
		return false
	}
	if hasWildcardAllow {
		return true
	}

	// Default deny
	return false
}
