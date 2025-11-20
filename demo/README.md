# Slipgate Demo Setup

This directory contains everything needed to run and test Slipgate locally.

## Quick Start

1. Start PostgreSQL:

```bash
make dev-db-up
```

2. Start the proxy with demo config:

```bash
./slipgate-proxy demo/slipgate.yaml
```

3. Connect with one of the pre-configured demo users:

```bash
psql "postgresql://alice:password123@localhost:5433/slipgate_db?sslmode=disable"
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
./slipgate-proxy demo/slipgate.yaml
```

4. Connect using one of the pre-configured users:
```bash
# Connect as alice (analyst)
psql "postgresql://alice:password123@localhost:5433/slipgate_db?sslmode=disable"

# Connect as bob (developer)
psql "postgresql://bob:password123@localhost:5433/slipgate_db?sslmode=disable"

# Connect as charlie (readonly)
psql "postgresql://charlie:password123@localhost:5433/slipgate_db?sslmode=disable"
```

## Database Details

- **Host**: localhost
- **Port**: 5432 (direct) or 5433 (through proxy)
- **Database**: slipgate_db
- **Service Account**: serviceuser / servicepass
- **Schema**: slipgate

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
./slipgate-proxy demo/slipgate.yaml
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

