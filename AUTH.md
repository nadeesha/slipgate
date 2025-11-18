# Authentication

## Overview

The Styr proxy implements a custom authentication layer that validates client credentials against an internal user database before establishing connections to the PostgreSQL backend.

## How It Works

### Authentication Flow

1. **Client Connection**: Client connects to the proxy with their credentials
2. **Startup Message**: Proxy reads the PostgreSQL startup message and extracts the username
3. **Password Request**: Proxy sends an `AuthenticationCleartextPassword` request to the client
4. **Password Validation**: Client sends their password, which the proxy validates against bcrypt hashes stored in `styr.styr_users` table
5. **Backend Connection**: If valid, proxy connects to the backend using service account credentials
6. **Session Establishment**: Proxy forwards backend ready messages to client and enters normal proxy mode

### User Storage

Users are stored in the `styr.styr_users` table with:
- `user_name`: The username
- `password_hash`: bcrypt-hashed password
- `role_name`: The role assigned to the user (used for policy evaluation)

### Password Hashing

Passwords must be hashed using bcrypt. Example in Go:

```go
import "golang.org/x/crypto/bcrypt"

hash, err := bcrypt.GenerateFromPassword([]byte("password"), bcrypt.DefaultCost)
```

### Startup Behavior

On proxy startup (in `main.go`):
1. Database migrations run to create `styr.styr_roles` and `styr.styr_users` tables
2. All users and roles are loaded into memory via `auth.Load()`
3. Proxy starts listening for connections

### Connection Authentication

For each new connection:
1. Client sends startup message with username
2. Proxy validates credentials against in-memory user map
3. Valid users: Proxy establishes backend connection using service account
4. Invalid users: Connection rejected with PostgreSQL error message

## Security Notes

- Client-to-proxy authentication uses cleartext password (consider using SSL/TLS in production)
- Proxy-to-backend can use any PostgreSQL authentication method (trust, password, md5, etc.)
- Passwords stored as bcrypt hashes (cost factor 10 by default)
- Service account credentials stored in configuration file

## Logging

Detailed logging is enabled for the authentication startup phase:
- Client address and protocol version
- All startup parameters (database, encoding, etc.)
- User lookup results
- Password validation (not the actual password)
- Backend connection attempts
- Authentication success/failure

## Testing

Run integration tests with:
```bash
make integration-test
```

This will:
1. Start PostgreSQL in Docker
2. Run migrations
3. Create test users (alice, bob)
4. Test valid authentication
5. Test invalid password rejection
6. Test non-existent user rejection

## Configuration

Backend connection is configured in `styr.yaml`:

```yaml
postgres:
  listen: "localhost:5433"  # Proxy listen address
  destination: "postgresql://serviceuser:servicepass@localhost:5432/mydb?sslmode=disable"
```

The `destination` URL contains the service account credentials that the proxy uses to connect to the backend.

