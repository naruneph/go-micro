-- Create users table
CREATE TABLE IF NOT EXISTS users (
    id BIGSERIAL PRIMARY KEY,
    email VARCHAR(255) NOT NULL UNIQUE,
    first_name VARCHAR(100) NOT NULL,
    last_name VARCHAR(100) NOT NULL,
    password VARCHAR(255) NOT NULL,
    active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Create index on email for faster lookups
CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);

-- Create index on active status for filtering
CREATE INDEX IF NOT EXISTS idx_users_active ON users(active);

-- Insert default admin user (password: verysecret)
INSERT INTO users (email, first_name, last_name, password, active, created_at, updated_at)
VALUES (
    'admin@example.com',
    'Admin',
    'User',
    '$2a$10$FswqvmXEmAK370yaslUx9uZpWkLMFFL7mGVR5YM6hpOM62VuA.YXO',
    true,
    NOW(),
    NOW()
) ON CONFLICT (email) DO NOTHING;
