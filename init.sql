-- Create users table for performance testing
CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    full_name VARCHAR(255) NOT NULL,
    phone VARCHAR(20) NOT NULL UNIQUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Create index on phone for faster lookups
CREATE INDEX IF NOT EXISTS idx_users_phone ON users(phone);

-- Insert test data
INSERT INTO users (full_name, phone) VALUES 
    ('John Doe', '+84900074692'),
    ('Jane Smith', '+84900074693'),
    ('Bob Johnson', '+84900074694'),
    ('Alice Brown', '+84900074695'),
    ('Charlie Wilson', '+84900074696')
ON CONFLICT (phone) DO NOTHING;

-- Insert additional test data for performance testing
INSERT INTO users (full_name, phone) 
SELECT 
    'Test User ' || generate_series,
    '+849000' || LPAD(generate_series::text, 6, '0')
FROM generate_series(100000, 199999)
ON CONFLICT (phone) DO NOTHING;
