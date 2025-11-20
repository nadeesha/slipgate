# Pre-configured Demo Users

The `demo/slipgate.yaml` config includes three pre-configured users for testing:

## User Credentials

| Username | Password | Role | Policy Group |
|----------|----------|------|-------------|
| **alice** | `password123` | analyst | analysts (restricted columns on users table) |
| **bob** | `password123` | developer | (no policy restrictions) |
| **charlie** | `password123` | readonly | (no policy restrictions) |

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

2. Start the proxy with demo config:
```bash
./slipgate-proxy demo/slipgate.yaml
```

3. Connect with alice:
```bash
psql "postgresql://alice:password123@localhost:5433/slipgate_db?sslmode=disable"
```

4. Run a test query:
```sql
SELECT current_user, session_user;
```

Note: You'll see `serviceuser` as the actual PostgreSQL user because the proxy connects to the backend using the service account, while authenticating the client as `alice`.

## Adding More Users

See [demo/README.md](README.md) for instructions on adding more users.

