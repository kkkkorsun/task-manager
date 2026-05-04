CREATE TABLE links (
    id BIGSERIAL PRIMARY KEY,
    code TEXT UNIQUE,
    original_url TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
