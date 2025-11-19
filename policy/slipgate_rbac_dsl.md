# Slipgate RBAC DSL Specification

## Overview

This document describes the YAML-based Domain Specific Language (DSL) for defining Role-Based Access Control (RBAC) policies for PostgreSQL databases. The DSL enables fine-grained control over database operations at the group, table, operation, and column level.

## Design Principles

### Principle of Least Privilege

The RBAC system operates on the **principle of least privilege**: users and groups are granted the minimum permissions necessary to perform their tasks. This is enforced through:

1. **Deny by Default**: Any permission not explicitly granted is denied
2. **Explicit Grants**: All permissions must be explicitly defined
3. **Granular Control**: Permissions can be restricted to specific operations and columns

## YAML Structure

### Root Level

```yaml
groups:
  <group_name>:
    tables:
      <table_name>:
        - <policy>
```

### Policy Object

Each policy is defined with the following structure:

```yaml
- name: <policy_name>                # Required: Human-readable identifier
  action: <allow|deny>               # Required: Permission action
  operations: [<operation>, ...]     # Required: Database operations
  columns: [<column>, ...]           # Required: Column names or wildcards
```

#### Fields

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `name` | string | Yes | Human-readable policy name for documentation and debugging |
| `action` | enum | Yes | Either `allow` or `deny` |
| `operations` | array | Yes | List of SQL operations: `SELECT`, `INSERT`, `UPDATE`, `DELETE`, or `*` |
| `columns` | array | Yes | List of column names or `*` for all columns |

### Wildcards

- `*` in operations: Applies to all SQL operations
- `*` in columns: Applies to all columns in the table

## Policy Evaluation

### Resolution Rules

When multiple policies apply to the same resource:

1. **Explicit Deny Wins**: If any policy denies access, access is denied
2. **Most Specific Match**: Column-specific rules override wildcard rules
3. **Last Match Wins** (within same specificity): Later policies override earlier ones
4. **Deny by Default**: If no explicit `allow` matches, access is denied

### Evaluation Algorithm

```
For a given (group, table, operation, column) request:

1. Lookup the group's policies for the specified table
   → If table not defined in group: DENY (no policies exist)

2. Filter policies by operation

3. For each column in the request:
   a. Check for explicit DENY on that column
      → If matched: DENY column
   
   b. Check for explicit ALLOW on that column
      → If matched: ALLOW column
   
   c. Check for wildcard DENY on '*'
      → If matched: DENY column
   
   d. Check for wildcard ALLOW on '*'
      → If matched: ALLOW column
   
   e. No match found: DENY column (default deny)

4. If ALL columns are allowed: GRANT operation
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

### Example 3: Mixed Allow/Deny on Same Operation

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

## Complete Example with Sample Schema

This section provides a complete example with a sample database schema and common role configurations.

### Sample Database Schema

```sql
-- users table
CREATE TABLE users (
  id SERIAL PRIMARY KEY,
  username VARCHAR(100) NOT NULL,
  email VARCHAR(255) NOT NULL,
  password_hash VARCHAR(255) NOT NULL,
  full_name VARCHAR(255),
  phone VARCHAR(20),
  created_at TIMESTAMP DEFAULT NOW(),
  updated_at TIMESTAMP DEFAULT NOW()
);

-- orders table
CREATE TABLE orders (
  id SERIAL PRIMARY KEY,
  user_id INTEGER REFERENCES users(id),
  total_amount DECIMAL(10, 2),
  status VARCHAR(50),
  created_at TIMESTAMP DEFAULT NOW(),
  updated_at TIMESTAMP DEFAULT NOW()
);

-- payments table
CREATE TABLE payments (
  id SERIAL PRIMARY KEY,
  order_id INTEGER REFERENCES orders(id),
  amount DECIMAL(10, 2),
  payment_method VARCHAR(50),
  card_last_four VARCHAR(4),
  full_card_number VARCHAR(19),
  cvv VARCHAR(4),
  transaction_id VARCHAR(255),
  status VARCHAR(50),
  created_at TIMESTAMP DEFAULT NOW()
);

-- audit_logs table
CREATE TABLE audit_logs (
  id SERIAL PRIMARY KEY,
  user_id INTEGER,
  action VARCHAR(100),
  table_name VARCHAR(100),
  record_id INTEGER,
  changes JSONB,
  created_at TIMESTAMP DEFAULT NOW()
);
```

### Common Role Examples

#### Role: read_all

Read-only access to all tables and columns.

```yaml
groups:
  read_all:
    tables:
      users:
        - name: read_users
          action: allow
          operations: [SELECT]
          columns: ['*']
      orders:
        - name: read_orders
          action: allow
          operations: [SELECT]
          columns: ['*']
      payments:
        - name: read_payments
          action: allow
          operations: [SELECT]
          columns: ['*']
      audit_logs:
        - name: read_audit_logs
          action: allow
          operations: [SELECT]
          columns: ['*']
```

**Query Results for read_all**:
- `SELECT * FROM users` → ✅ ALLOWED
- `SELECT * FROM payments` → ✅ ALLOWED
- `INSERT INTO users VALUES (...)` → ❌ DENIED (not granted)
- `UPDATE orders SET status = 'shipped'` → ❌ DENIED (not granted)

#### Role: read_write_all

Full CRUD access to all tables.

```yaml
groups:
  read_write_all:
    tables:
      users:
        - name: full_access_users
          action: allow
          operations: ['*']
          columns: ['*']
      orders:
        - name: full_access_orders
          action: allow
          operations: ['*']
          columns: ['*']
      payments:
        - name: full_access_payments
          action: allow
          operations: ['*']
          columns: ['*']
      audit_logs:
        - name: full_access_audit_logs
          action: allow
          operations: ['*']
          columns: ['*']
```

**Query Results for read_write_all**:
- `SELECT * FROM users` → ✅ ALLOWED
- `INSERT INTO orders VALUES (...)` → ✅ ALLOWED
- `UPDATE payments SET status = 'completed'` → ✅ ALLOWED
- `DELETE FROM audit_logs WHERE id = 1` → ✅ ALLOWED

#### Role: rev_ops_team

Revenue operations team with specific access patterns:
- Read orders and payments (excluding sensitive payment details)
- Limited user information (no passwords or sensitive data)
- Full access to audit logs
- No write access to any table

```yaml
groups:
  rev_ops_team:
    tables:
      users:
        - name: read_user_basics
          action: allow
          operations: [SELECT]
          columns: [id, username, email, full_name, created_at]
      orders:
        - name: read_all_orders
          action: allow
          operations: [SELECT]
          columns: ['*']
      payments:
        - name: read_safe_payment_info
          action: allow
          operations: [SELECT]
          columns: [id, order_id, amount, payment_method, card_last_four, transaction_id, status, created_at]
        - name: block_sensitive_payment_data
          action: deny
          operations: [SELECT]
          columns: [full_card_number, cvv]
      audit_logs:
        - name: read_all_audit_logs
          action: allow
          operations: [SELECT]
          columns: ['*']
```

**Query Results for rev_ops_team**:
- `SELECT id, email FROM users` → ✅ ALLOWED
- `SELECT password_hash FROM users` → ❌ DENIED (not in allow list)
- `SELECT * FROM orders` → ✅ ALLOWED
- `SELECT amount, card_last_four FROM payments` → ✅ ALLOWED
- `SELECT full_card_number FROM payments` → ❌ DENIED (explicit deny)
- `SELECT * FROM audit_logs` → ✅ ALLOWED
- `UPDATE orders SET status = 'shipped'` → ❌ DENIED (no write access)

#### Role: customer_support

Customer support team with user management capabilities but limited financial access:
- Read and update user information (except passwords)
- Read orders
- No access to payment details
- Read audit logs

```yaml
groups:
  customer_support:
    tables:
      users:
        - name: manage_user_info
          action: allow
          operations: [SELECT, UPDATE]
          columns: [id, username, email, full_name, phone, created_at, updated_at]
        - name: block_password_access
          action: deny
          operations: ['*']
          columns: [password_hash]
      orders:
        - name: read_orders
          action: allow
          operations: [SELECT]
          columns: ['*']
        - name: update_order_status
          action: allow
          operations: [UPDATE]
          columns: [status, updated_at]
      audit_logs:
        - name: read_audit_logs
          action: allow
          operations: [SELECT]
          columns: ['*']
```

**Query Results for customer_support**:
- `SELECT * FROM users` → ❌ DENIED (includes password_hash which is denied)
- `SELECT id, email, full_name FROM users` → ✅ ALLOWED
- `UPDATE users SET email = 'new@example.com' WHERE id = 1` → ✅ ALLOWED
- `UPDATE users SET password_hash = 'xyz' WHERE id = 1` → ❌ DENIED (explicit deny)
- `SELECT * FROM orders` → ✅ ALLOWED
- `UPDATE orders SET status = 'cancelled' WHERE id = 100` → ✅ ALLOWED
- `DELETE FROM orders WHERE id = 100` → ❌ DENIED (not granted)
- `SELECT * FROM payments` → ❌ DENIED (table not defined, deny by default)

#### Role: analytics_read_only

Analytics team with read access to non-sensitive data:
- Read users (excluding password)
- Read all orders
- Read payment amounts and methods (no card details)
- Read audit logs

```yaml
groups:
  analytics_read_only:
    tables:
      users:
        - name: read_user_data
          action: allow
          operations: [SELECT]
          columns: [id, username, email, full_name, created_at, updated_at]
      orders:
        - name: read_orders
          action: allow
          operations: [SELECT]
          columns: ['*']
      payments:
        - name: read_payment_analytics
          action: allow
          operations: [SELECT]
          columns: [id, order_id, amount, payment_method, status, created_at]
      audit_logs:
        - name: read_audit_logs
          action: allow
          operations: [SELECT]
          columns: ['*']
```

**Query Results for analytics_read_only**:
- `SELECT COUNT(*) FROM users` → ✅ ALLOWED
- `SELECT AVG(total_amount) FROM orders` → ✅ ALLOWED
- `SELECT amount, payment_method FROM payments` → ✅ ALLOWED
- `SELECT card_last_four FROM payments` → ❌ DENIED (not in allow list)
- `INSERT INTO users VALUES (...)` → ❌ DENIED (not granted)

## Schema Validation

Use this JSON Schema to validate YAML configurations:

```json
{
  "$schema": "http://json-schema.org/draft-07/schema#",
  "type": "object",
  "properties": {
    "groups": {
      "type": "object",
      "patternProperties": {
        ".*": {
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
          },
          "required": ["tables"]
        }
      }
    }
  },
  "required": ["groups"],
  "definitions": {
    "policy": {
      "type": "object",
      "required": ["name", "action", "operations", "columns"],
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