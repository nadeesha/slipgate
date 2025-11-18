-- Sample roles and users for Styr proxy
-- Run: make seed-users

-- Roles
INSERT INTO styr.styr_roles (role_name, config) VALUES
    ('admin', '{"permissions": ["read", "write", "delete", "admin"]}'),
    ('developer', '{"permissions": ["read", "write"]}'),
    ('readonly', '{"permissions": ["read"]}')
ON CONFLICT (role_name) DO NOTHING;

-- Users (password: password123)
INSERT INTO styr.styr_users (user_name, password_hash, role_name) VALUES
    ('alice', '$2a$10$KKpQSP..gWIJbR1/nJ07u.szntLGHpkq3LZEPzQB1Ijm7itDaQEuu', 'admin'),
    ('bob', '$2a$10$KKpQSP..gWIJbR1/nJ07u.szntLGHpkq3LZEPzQB1Ijm7itDaQEuu', 'developer'),
    ('charlie', '$2a$10$KKpQSP..gWIJbR1/nJ07u.szntLGHpkq3LZEPzQB1Ijm7itDaQEuu', 'readonly')
ON CONFLICT (user_name) DO UPDATE 
SET password_hash = EXCLUDED.password_hash, 
    role_name = EXCLUDED.role_name;

