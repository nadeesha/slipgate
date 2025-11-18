-- Example: Creating users for Styr proxy
-- Generate hashes with: go run examples/hash_password.go <password>

-- Create roles
INSERT INTO styr.styr_roles (role_name, config)
VALUES ('admin', '{"permissions": ["read", "write", "delete"]}')
ON CONFLICT (role_name) DO NOTHING;

INSERT INTO styr.styr_roles (role_name, config)
VALUES ('readonly', '{"permissions": ["read"]}')
ON CONFLICT (role_name) DO NOTHING;

-- Create users
INSERT INTO styr.styr_users (user_name, password_hash, role_name)
VALUES (
    'admin_user',
    '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy',
    'admin'
)
ON CONFLICT (user_name) DO UPDATE 
SET password_hash = EXCLUDED.password_hash, 
    role_name = EXCLUDED.role_name;

INSERT INTO styr.styr_users (user_name, password_hash, role_name)
VALUES (
    'readonly_user',
    '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy',
    'readonly'
)
ON CONFLICT (user_name) DO UPDATE 
SET password_hash = EXCLUDED.password_hash, 
    role_name = EXCLUDED.role_name;

