# Styr RBAC DSL Specification

## Overview

This document describes the YAML-based Domain Specific Language (DSL) for defining Role-Based Access Control (RBAC) policies for PostgreSQL databases. The DSL enables fine-grained control over database operations at the group, table, operation, and column level.

## Design Principles

### Principle of Least Privilege

The RBAC system operates on the **principle of least privilege**: users and groups are granted the minimum permissions necessary to perform their tasks. This is enforced through:

1. **Deny by Default**: Any permission not explicitly granted is denied
2. **Explicit Grants**: All permissions must be explicitly defined
3. **Granular Control**: Permissions can be restricted to specific operations and columns
4. **Hierarchical Overrides**: More specific rules override general ones

## YAML Structure

### Root Level

```yaml
global:
  tables:
    <table_name>:
      - <policy>

groups:
  <group_name>:
    extends: <parent_group>  # Optional
    tables:
      <table_name>:
        - <policy>
    default:
      - <policy>
```

### Policy Object

Each policy is defined with the following structure:

```yaml
- name: <optional_policy_name>      # Optional: Human-readable identifier
  action: <allow|deny>               # Required: Permission action
  operations: [<operation>, ...]     # Required: Database operations
  columns: [<column>, ...]           # Required: Column names or wildcards
```

#### Fields

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `name` | string | No | Human-readable policy name for documentation and debugging |
| `action` | enum | Yes | Either `allow` or `deny` |
| `operations` | array | Yes | List of SQL operations: `SELECT`, `INSERT`, `UPDATE`, `DELETE`, or `*` |
| `columns` | array | Yes | List of column names or `*` for all columns |

### Wildcards

- `*` in operations: Applies to all SQL operations
- `*` in columns: Applies to all columns in the table
- `*` in table names: Applies to all tables (only in `global` and group-level rules)

## Policy Evaluation

### Evaluation Order

Policies are evaluated in the following order:

1. **Global Policies**: Applied to all groups unless overridden
2. **Parent Group Policies**: If `extends` is used, parent policies are inherited
3. **Group-Specific Policies**: Policies defined directly in the group
4. **Default Policies**: Applied to tables not explicitly mentioned

### Resolution Rules

When multiple policies apply to the same resource:

1. **Explicit Deny Wins**: If any policy denies access, access is denied
2. **Most Specific Match**: Column-specific rules override wildcard rules
3. **Last Match Wins** (within same specificity): Later policies override earlier ones
4. **Deny by Default**: If no explicit `allow` matches, access is denied

### Evaluation Algorithm

```
For a given (group, table, operation, column) request:

1. Check global deny policies
   → If matched: DENY

2. Collect all applicable policies:
   - Global allow policies
   - Parent group policies (if extends)
   - Group-specific policies
   - Default policies (if table not explicitly defined)

3. Filter policies by table and operation

4. For each column in the request:
   a. Check for explicit DENY on that column
      → If matched: DENY column
   
   b. Check for explicit ALLOW on that column
      → If matched: ALLOW column
   
   c. Check for wildcard DENY on '*'
      → If matched: DENY column
   
   d. Check for wildcard ALLOW on '*'
      → If matched: ALLOW column
   
   e. No match found: DENY column (default deny)

5. If ALL columns are allowed: GRANT operation
   If ANY column is denied: DENY operation
```

## Examples

### Example 1: Basic Read-Only Access

```yaml
groups:
  analysts:
    tables:
      users:
        - name: read_user_data
          action: allow
          operations: [SELECT]
          columns: [id, name, email, created_at]
        - name: block_modifications
          action: deny
          operations: [INSERT, UPDATE, DELETE]
          columns: ['*']
```

**Effect**: Group `analysts` can only read specific columns from the `users` table.

**Query Results**:
- `SELECT id, name FROM users` → ✅ ALLOWED
- `SELECT * FROM users` → ❌ DENIED (password column not in allow list)
- `UPDATE users SET name = 'John'` → ❌ DENIED
- `SELECT id FROM orders` → ❌ DENIED (table not defined, deny by default)

### Example 2: Column-Level Restrictions

```yaml
groups:
  api_service:
    tables:
      payment_info:
        - name: read_safe_fields
          action: allow
          operations: [SELECT]
          columns: ['id, user_id, last_four, payment_type']
        - name: block_sensitive_fields
          action: deny
          operations: [SELECT]
          columns: [full_card_number, cvv]
        - name: prevent_modifications
          action: deny
          operations: [INSERT, UPDATE, DELETE]
          columns: ['*']
```

**Effect**: The `api_service` can read non-sensitive payment information but cannot access full card numbers or CVV codes.

**Query Results**:
- `SELECT id, last_four FROM payment_info` → ✅ ALLOWED
- `SELECT full_card_number FROM payment_info` → ❌ DENIED (explicit deny)
- `INSERT INTO payment_info VALUES (...)` → ❌ DENIED

### Example 3: Inheritance

```yaml
groups:
  analysts:
    tables:
      users:
        - name: read_basic_info
          action: allow
          operations: [SELECT]
          columns: [id, name, email]
    default:
      - name: deny_all
        action: deny
        operations: ['*']
        columns: ['*']

  senior_analysts:
    extends: analysts
    tables:
      users:
        - name: read_additional_fields
          action: allow
          operations: [SELECT]
          columns: [phone, address, salary]
      financial_reports:
        - name: read_reports
          action: allow
          operations: [SELECT]
          columns: ['*']
```

**Effect**: `senior_analysts` inherits all `analysts` permissions and adds more.

**Query Results for senior_analysts**:
- `SELECT id, name FROM users` → ✅ ALLOWED (inherited)
- `SELECT salary FROM users` → ✅ ALLOWED (additional permission)
- `SELECT * FROM financial_reports` → ✅ ALLOWED (new table access)
- `INSERT INTO users VALUES (...)` → ❌ DENIED (not granted)

### Example 4: Global Policies

```yaml
global:
  tables:
    secrets:
      - name: block_all_access
        action: deny
        operations: ['*']
        columns: ['*']
    audit_logs:
      - name: prevent_modifications
        action: deny
        operations: [INSERT, UPDATE, DELETE]
        columns: ['*']

groups:
  admins:
    tables:
      '*':
        - name: admin_full_access
          action: allow
          operations: ['*']
          columns: ['*']
```

**Effect**: Even admins with full access cannot access the `secrets` table due to global deny.

**Query Results for admins**:
- `SELECT * FROM users` → ✅ ALLOWED
- `DELETE FROM orders` → ✅ ALLOWED
- `SELECT * FROM secrets` → ❌ DENIED (global policy overrides)
- `INSERT INTO audit_logs VALUES (...)` → ❌ DENIED (global policy)

### Example 5: Mixed Allow/Deny on Same Operation

```yaml
groups:
  developers:
    tables:
      users:
        - name: read_most_fields
          action: allow
          operations: [SELECT]
          columns: ['*']
        - name: hide_sensitive_fields
          action: deny
          operations: [SELECT]
          columns: [ssn, credit_card, password_hash]
```

**Effect**: Developers can read all user fields except sensitive ones.

**Query Results**:
- `SELECT id, name, email FROM users` → ✅ ALLOWED
- `SELECT * FROM users` → ❌ DENIED (includes ssn, credit_card, password_hash)
- `SELECT ssn FROM users` → ❌ DENIED (explicit deny overrides wildcard allow)

## Schema Validation

Use this JSON Schema to validate YAML configurations:

```json
{
  "$schema": "http://json-schema.org/draft-07/schema#",
  "type": "object",
  "properties": {
    "global": {
      "type": "object",
      "properties": {
        "tables": {
          "type": "object",
          "patternProperties": {
            ".*": {
              "type": "array",
              "items": { "$ref": "#/definitions/policy" }
            }
          }
        }
      }
    },
    "groups": {
      "type": "object",
      "patternProperties": {
        ".*": {
          "type": "object",
          "properties": {
            "extends": { "type": "string" },
            "tables": {
              "type": "object",
              "patternProperties": {
                ".*": {
                  "type": "array",
                  "items": { "$ref": "#/definitions/policy" }
                }
              }
            },
            "default": {
              "type": "array",
              "items": { "$ref": "#/definitions/policy" }
            }
          }
        }
      }
    }
  },
  "definitions": {
    "policy": {
      "type": "object",
      "required": ["action", "operations", "columns"],
      "properties": {
        "name": { "type": "string" },
        "action": { "enum": ["allow", "deny"] },
        "operations": {
          "type": "array",
          "items": {
            "enum": ["SELECT", "INSERT", "UPDATE", "DELETE", "*"]
          }
        },
        "columns": {
          "type": "array",
          "items": { "type": "string" }
        }
      }
    }
  }
}
```