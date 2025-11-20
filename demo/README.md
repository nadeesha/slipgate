# Slipgate Demo Setup

This directory contains everything needed to run and test Slipgate locally.

## Quick Start

1. Start PostgreSQL:

```bash
make dev-db-up
```

2. Start the proxy with demo config:

```bash
# With SSL (default, development mode)
./slipgate-proxy -config demo/slipgate.yaml -mode development

# Without SSL
./slipgate-proxy -config demo/slipgate-no-ssl.yaml -mode development

# Production mode (structured JSON logs)
./slipgate-proxy -config demo/slipgate.yaml -mode production
```

3. Connect with one of the pre-configured demo users:

```bash
# With SSL (default in demo config)
psql "postgresql://alice:password123@localhost:5433/slipgate_db?sslmode=require"

# Without SSL verification (self-signed cert)
psql "postgresql://alice:password123@localhost:5433/slipgate_db?sslmode=require&sslrootcert=/dev/null"
```

## Demo Users

The `slipgate.yaml` config includes these pre-configured users:

| Username | Password | Role | Policy Group |
|----------|----------|------|-------------|
| alice | password123 | analyst | analysts |
| bob | password123 | developer | (none) |
| charlie | password123 | readonly | (none) |

## Connecting Through the Proxy

1. Start the database:
```bash
make dev-db-up
# or manually: docker-compose -f demo/docker-compose.yml up -d
```

2. Wait for PostgreSQL to be ready:
```bash
# Check logs
make dev-db-logs
# or manually: docker-compose -f demo/docker-compose.yml logs -f postgres
```

3. Start the Slipgate proxy:
```bash
# From project root
./slipgate-proxy -config demo/slipgate.yaml -mode development
```

4. Connect using one of the pre-configured users:
```bash
# Connect as alice (analyst) - with SSL
psql "postgresql://alice:password123@localhost:5433/slipgate_db?sslmode=require"

# Connect as bob (developer) - with SSL
psql "postgresql://bob:password123@localhost:5433/slipgate_db?sslmode=require"

# Connect as charlie (readonly) - with SSL
psql "postgresql://charlie:password123@localhost:5433/slipgate_db?sslmode=require"
```

**Note:** The demo uses self-signed certificates. To bypass certificate verification, add `sslrootcert=/dev/null` to the connection string.

## Database Details

- **Host**: localhost
- **Port**: 5432 (direct) or 5433 (through proxy)
- **Database**: slipgate_db
- **Service Account**: serviceuser / servicepass
- **Schema**: slipgate

## Configuration Files

The demo includes several configuration files:
- `slipgate.yaml` - SSL/TLS enabled (default)
- `slipgate-no-ssl.yaml` - SSL/TLS disabled
- `slipgate-with-telemetry.yaml` - Production mode with OpenTelemetry logging

## SSL/TLS Configuration

SSL/TLS provides encryption for client connections to the proxy (client → proxy on port 5433).

### Certificates

Self-signed certificates are located in `demo/certs/`:
- `server.crt` - Server certificate
- `server.key` - Private key

To regenerate certificates:
```bash
cd demo/certs
openssl req -x509 -newkey rsa:4096 -keyout server.key -out server.crt -days 365 -nodes -subj "/C=US/ST=Demo/L=Demo/O=Slipgate/CN=localhost"
```

### Connection Options

For self-signed certificates, use one of these approaches:

1. **Skip certificate verification** (easiest for demo):
```bash
psql "postgresql://alice:password123@localhost:5433/slipgate_db?sslmode=require&sslrootcert=/dev/null"
```

2. **Disable SSL** (use `demo/slipgate-no-ssl.yaml`):
```bash
./slipgate-proxy -config demo/slipgate-no-ssl.yaml -mode development
```
Then connect with:
```bash
psql "postgresql://alice:password123@localhost:5433/slipgate_db?sslmode=disable"
```

### SSL Modes

- `sslmode=disable` - No SSL (requires SSL disabled in config)
- `sslmode=require` - SSL required, no certificate verification
- `sslmode=verify-ca` - SSL with CA verification
- `sslmode=verify-full` - SSL with full certificate verification

## Telemetry and Observability

The demo includes OpenTelemetry configuration for log collection:

### Running with Telemetry

```bash
# Start with telemetry-enabled config in production mode
./slipgate-proxy -config demo/slipgate-with-telemetry.yaml -mode production
```

This configuration enables OpenTelemetry semantic conventions in log output (requires production mode for structured JSON logs).

See [TELEMETRY.md](TELEMETRY.md) for detailed documentation on setting up log collection with OpenTelemetry Collector, Fluent Bit, or other log shippers.

## Adding More Users

Users are defined in the `demo/slipgate.yaml` configuration file:

1. Generate a password hash:
```bash
go run examples/hash_password.go yourpassword
```

2. Add the user to `demo/slipgate.yaml`:
```yaml
users:
  - username: newuser
    password_bcrypt: "$2a$10$...hash..."
    role: developer
```

3. Restart the proxy:
```bash
./slipgate-proxy -config demo/slipgate.yaml -mode development
```

## Stopping and Cleanup

Stop the database:
```bash
make dev-db-down
# or manually: docker-compose -f demo/docker-compose.yml down
```

Stop and remove data (WARNING: deletes all data):
```bash
make dev-db-reset
# or manually: docker-compose -f demo/docker-compose.yml down -v
```

## Direct Database Access

If you need to connect directly to PostgreSQL (bypassing the proxy):

```bash
psql "postgresql://serviceuser:servicepass@localhost:5432/slipgate_db?sslmode=disable"
```

## Troubleshooting

### Port already in use
```bash
# Check what's using port 5432
lsof -i :5432

# Stop other PostgreSQL instances
brew services stop postgresql  # if using Homebrew
```

### Reset everything
```bash
make dev-db-reset
```

### View logs
```bash
make dev-db-logs
```

