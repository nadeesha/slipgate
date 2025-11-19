# Pre-configured Users

After seeding (`make seed-users`), the database will have three users for testing:

## User Credentials

| Username | Password | Role | Permissions |
|----------|----------|------|-------------|
| **alice** | `password123` | admin | read, write, delete, admin |
| **bob** | `password123` | developer | read, write |
| **charlie** | `password123` | readonly | read |

## Quick Connect

### Via Proxy (Port 5433)
```bash
# Alice (admin)
psql "postgresql://alice:password123@localhost:5433/slipgate_db?sslmode=disable"

# Bob (developer)
psql "postgresql://bob:password123@localhost:5433/slipgate_db?sslmode=disable"

# Charlie (readonly)
psql "postgresql://charlie:password123@localhost:5433/slipgate_db?sslmode=disable"
```

### Direct to PostgreSQL (Port 5432)
```bash
# Service account
psql "postgresql://serviceuser:servicepass@localhost:5432/slipgate_db?sslmode=disable"
```

## Setup & Test Connection

1. Start the database:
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

4. Start the proxy:
```bash
./slipgate-proxy
```

5. Connect with alice:
```bash
psql "postgresql://alice:password123@localhost:5433/slipgate_db?sslmode=disable"
```

6. Run a test query:
```sql
SELECT current_user, session_user;
```

Note: You'll see `testuser` as the actual PostgreSQL user because the proxy connects to the backend using the service account, while authenticating the client as `alice`.

## Adding More Users

See [docker/README.md](docker/README.md) for instructions on adding more users.

