-- Sample roles and users for Slipgate proxy
-- Run: make seed-users

-- Roles
INSERT INTO slipgate.slipgate_roles (role_name, config) VALUES
    ('admin', ''),
    ('developer', ''),
    ('readonly', '')
ON CONFLICT (role_name) DO NOTHING;

-- Users (password: password123)
INSERT INTO slipgate.slipgate_users (user_name, password_hash, role_name) VALUES
    ('alice', '$2a$10$KKpQSP..gWIJbR1/nJ07u.szntLGHpkq3LZEPzQB1Ijm7itDaQEuu', 'admin'),
    ('bob', '$2a$10$KKpQSP..gWIJbR1/nJ07u.szntLGHpkq3LZEPzQB1Ijm7itDaQEuu', 'developer'),
    ('charlie', '$2a$10$KKpQSP..gWIJbR1/nJ07u.szntLGHpkq3LZEPzQB1Ijm7itDaQEuu', 'readonly')
ON CONFLICT (user_name) DO UPDATE 
SET password_hash = EXCLUDED.password_hash, 
    role_name = EXCLUDED.role_name;

