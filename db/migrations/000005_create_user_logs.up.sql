CREATE TABLE user_logs (
    id SERIAL PRIMARY KEY,
    user_id TEXT,
    action TEXT,
    ip_address TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW()
);