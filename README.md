# Slipgate Core - Postgres Protocol Proxy

A protocol-aware PostgreSQL proxy written in Go that intercepts, parses, and forwards PostgreSQL wire protocol messages with built-in authentication, authorization, and query policy enforcement.

## Features

- **Custom Authentication**: Validate client credentials defined in YAML config with bcrypt password hashing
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
git clone https://github.com/yourusername/slipgate-core
cd slipgate-core

# Install dependencies
go mod download

# Build the proxy
make build
```

### Quick Start

The easiest way to get started:

```bash
# 1. Start PostgreSQL (backend database)
make dev-db-up

# 2. Build the proxy
make build

# 3. Start proxy (users are pre-configured in demo/slipgate.yaml)
./slipgate-proxy -config demo/slipgate.yaml -mode development
```

Now connect with one of the sample users defined in `demo/slipgate.yaml`:
- **alice** / password123 (analyst role)
- **bob** / password123 (developer role)  
- **charlie** / password123 (readonly role)

```bash
psql "postgresql://alice:password123@localhost:5433/slipgate_db?sslmode=disable"
```

See [demo/USERS.md](demo/USERS.md) for complete connection details.

### Manual Setup

If you prefer to set up your own users:

1. Create a bcrypt hash for your password:

```bash
go run examples/hash_password.go yourpassword
```

2. Create your own `slipgate.yaml` config file (see `demo/slipgate.yaml` for an example):

```yaml
postgres:
  listen: "localhost:5433"
  destination: "postgresql://serviceuser:servicepass@localhost:5432/mydb?sslmode=disable"

users:
  - username: myuser
    password_bcrypt: "$2a$10$...your-hash-here..."
    role: admin

policy:
  groups:
    admin:
      tables:
        # Your policy rules here
```

3. Start your PostgreSQL database and run the proxy:

```bash
./slipgate-proxy -config slipgate.yaml -mode production
```

4. Connect through the proxy:

```bash
psql "postgresql://myuser:yourpassword@localhost:5433/mydb?sslmode=disable"
```

## Authentication

Slipgate implements a custom authentication layer:

1. Clients connect with username/password
2. Proxy validates against users defined in `slipgate.yaml` (bcrypt verification)
3. Valid users: Proxy connects to backend using service account
4. Invalid users: Connection rejected with PostgreSQL error

The destination database is **read-only** from Slipgate's perspective - no schemas or tables are created.

See [AUTH.md](AUTH.md) for detailed authentication documentation.

## Policy Evaluation

The proxy evaluates queries before forwarding them to the backend. Policies can check:
- Statement type (SELECT, INSERT, UPDATE, DELETE)
- Tables accessed
- Columns accessed
- User roles

Currently, all queries are allowed by default. Policy rules can be customized in the `policy` package.

## Telemetry and Observability

Slipgate supports optional OpenTelemetry-compatible structured logging for integration with observability platforms.

### Enabling OpenTelemetry Logging

Add the `telemetry` section to your `slipgate.yaml`:

```yaml
telemetry:
  enabled: true
  service_name: slipgate-proxy
  service_version: 1.0.0
  environment: production

postgres:
  listen: "localhost:5433"
  destination: "postgresql://serviceuser:servicepass@localhost:5432/mydb"
```

Then run with production mode (structured logs only work in production mode):

```bash
./slipgate-proxy -mode production -config slipgate.yaml
```

When enabled, logs will include OpenTelemetry semantic conventions:
- `severity_number`: Numeric severity level (INFO=9, WARN=13, ERROR=17)
- `body`: Log message body
- `resource`: Service metadata (name, version, environment)

### Log Collection

Slipgate writes logs to stdout following the [12-factor app](https://12factor.net/logs) methodology. Use an external log collector to ship logs to your observability backend:

The OpenTelemetry Collector is vendor-neutral and works with Grafana Loki, Jaeger, Prometheus, Datadog, and other backends. Slipgate's structured JSON logs are also compatible with Fluent Bit, Vector, Logstash, and Promtail.

See `demo/otel-collector-config.yaml` for an example collector configuration and `demo/TELEMETRY.md` for detailed setup instructions.

### Development Mode

In development mode (`-mode development`), logs use human-readable colored output. OpenTelemetry format only applies in production mode (`-mode production`).

### Disabling Telemetry

Telemetry is **disabled by default**. Omit the `telemetry` section or set `telemetry.enabled: false` to use standard JSON logs.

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
slipgate-core/
├── config/         # Configuration loading and user management
├── logger/         # Logging utilities
├── policy/         # Query policy evaluation
├── proxy/          # PostgreSQL proxy implementation
├── examples/       # Example scripts
└── main.go         # Entry point
```

### Adding New Features

1. Wire protocol changes: Modify `proxy/proxy.go`
2. User management: Update `config/config.go` and `slipgate.yaml`
3. Policy rules: Modify `policy/policy.go`

## License

[Your License Here]
