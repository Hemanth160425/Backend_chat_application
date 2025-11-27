CREATE TABLE IF NOT EXISTS posts (
    id SERIAL PRIMARY KEY,
    user_email TEXT NOT NULL,
    content TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);
