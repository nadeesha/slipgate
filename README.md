# Styr Core - Postgres Protocol Proxy

A protocol-aware PostgreSQL proxy written in Go that intercepts, parses, and forwards PostgreSQL wire protocol messages with built-in authentication, authorization, and query policy enforcement.

## Features

- **Custom Authentication**: Validate client credentials against internal user database with bcrypt password hashing
- **Policy-Based Authorization**: Evaluate queries before execution based on configurable policies
- **Query Logging**: Log all queries with fingerprinting for analysis
- **Protocol-Aware**: Full PostgreSQL wire protocol support for transparent proxying
- **Service Account Backend**: Connect to backend using service account credentials
- **Detailed Logging**: Comprehensive logging for debugging and audit trails

## Quick Start

### Prerequisites

- Go 1.24+ (due to bcrypt dependency)
- PostgreSQL database
- Docker (for testing)

### Installation

```bash
# Clone the repository
git clone https://github.com/yourusername/styr-core
cd styr-core

# Install dependencies
go mod download

# Build the proxy
make build
```

### Quick Start with Sample Users

The easiest way to get started:

```bash
# 1. Start PostgreSQL
make dev-db-up

# 2. Build and initialize schema
make build
./styr-proxy
# Wait for "Auth data loaded successfully", then Ctrl+C

# 3. Seed sample users
make seed-users

# 4. Start proxy
./styr-proxy
```

Now connect with one of the sample users:
- **alice** / password123 (admin)
- **bob** / password123 (developer)  
- **charlie** / password123 (readonly)

```bash
psql "postgresql://alice:password123@localhost:5433/styr_db?sslmode=disable"
```

See [USERS.md](USERS.md) for complete connection details.

**Note:** `make dev-db-up` will show you whether users already exist, so you know if you need to run `make seed-users`.

### Manual Setup

If you prefer to set up your own users:

1. Configure `styr.yaml`:

```yaml
mode: "development"  # or "production"

postgres:
  listen: "localhost:5433"  # Proxy listen address
  destination: "postgresql://serviceuser:servicepass@localhost:5432/mydb?sslmode=disable"
```

2. Start your PostgreSQL database and run the proxy once to create tables:

```bash
./styr-proxy
```

3. Create a bcrypt hash for your password:

```bash
go run examples/hash_password.go yourpassword
```

4. Insert a user into the database:

```sql
-- Create a role
INSERT INTO styr.styr_roles (role_name, config)
VALUES ('admin', '{"permissions": ["read", "write"]}');

-- Create a user (use the hash from step 3)
INSERT INTO styr.styr_users (user_name, password_hash, role_name)
VALUES ('myuser', '$2a$10$...your-hash-here...', 'admin');
```

5. Connect through the proxy:

```bash
psql "postgresql://myuser:yourpassword@localhost:5433/mydb?sslmode=disable"
```

## Authentication

Styr implements a custom authentication layer:

1. Clients connect with username/password
2. Proxy validates against `styr.styr_users` table (bcrypt verification)
3. Valid users: Proxy connects to backend using service account
4. Invalid users: Connection rejected with PostgreSQL error

See [AUTH.md](AUTH.md) for detailed authentication documentation.

## Policy Evaluation

The proxy evaluates queries before forwarding them to the backend. Policies can check:
- Statement type (SELECT, INSERT, UPDATE, DELETE)
- Tables accessed
- Columns accessed
- User roles

Currently, all queries are allowed by default. Policy rules can be customized in the `policy` package.

## Testing

Run unit tests:

```bash
make test
```

Run integration tests (requires Docker):

```bash
make integration-test
```

## Development

### Project Structure

```
styr-core/
├── auth/           # User and role management
├── config/         # Configuration loading
├── logger/         # Logging utilities
├── migrations/     # Database migrations
├── policy/         # Query policy evaluation
├── proxy/          # PostgreSQL proxy implementation
├── examples/       # Example scripts and SQL
└── main.go         # Entry point
```

### Adding New Features

1. Wire protocol changes: Modify `proxy/proxy.go`
2. Authentication: Modify `auth/auth.go`
3. Policy rules: Modify `policy/policy.go`
4. Database schema: Add new migration in `migrations/`

## License

[Your License Here]
