# Docker Setup for Slipgate Proxy

## Quick Start

1. Start PostgreSQL:

```bash
make dev-db-up
```

2. Initialize schema (run proxy once):

```bash
./slipgate-proxy
# Wait for "Auth data loaded successfully", then Ctrl+C
```

3. Seed users:

```bash
make seed-users
```

The database will be seeded with the following users:

| Username | Password | Role | Permissions |
|----------|----------|------|-------------|
| alice | password123 | admin | read, write, delete, admin |
| bob | password123 | developer | read, write |
| charlie | password123 | readonly | read |

## Connecting Through the Proxy

1. Start the database:
```bash
docker-compose up -d
```

2. Wait for PostgreSQL to be ready:
```bash
# Check logs
docker-compose logs -f postgres

# Or wait for health check
docker-compose ps
```

3. Start the Slipgate proxy:
```bash
# From project root
./slipgate-proxy
```

4. Connect using one of the pre-configured users:
```bash
# Connect as alice (admin)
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

You can add users in two ways:

### 1. Edit docker/init-users.sql and re-seed (Recommended)

Edit `docker/init-users.sql` and add your users:

```sql
INSERT INTO slipgate.slipgate_users (user_name, password_hash, role_name) VALUES
    ('newuser', '$2a$10$...hash...', 'developer');
```

Then re-run the seed command:
```bash
make seed-users
```

### 2. Add users while running

Generate a password hash:
```bash
go run examples/hash_password.go yourpassword
```

Connect directly to PostgreSQL and insert:
```bash
psql "postgresql://serviceuser:servicepass@localhost:5432/slipgate_db?sslmode=disable"
```

```sql
INSERT INTO slipgate.slipgate_users (user_name, password_hash, role_name)
VALUES ('newuser', '$2a$10$...hash...', 'developer');
```

Then reload users in the proxy (restart it):
```bash
# Stop and restart slipgate-proxy
```

## Stopping and Cleanup

Stop the database:
```bash
docker-compose down
```

Stop and remove data (WARNING: deletes all data):
```bash
docker-compose down -v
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
docker-compose down -v
docker-compose up -d
```

### View logs
```bash
docker-compose logs -f postgres
```

