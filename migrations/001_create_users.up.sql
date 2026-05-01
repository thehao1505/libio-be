CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE TABLE users (
    id                    UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    email                 TEXT        NOT NULL UNIQUE,
    password_hash         TEXT        NOT NULL,
    role                  TEXT        NOT NULL DEFAULT 'user',
    plan                  TEXT        NOT NULL DEFAULT 'free',
    status                TEXT        NOT NULL DEFAULT 'active',
    is_verified           BOOLEAN     NOT NULL DEFAULT FALSE,
    verify_token          TEXT,
    verify_token_expiry   TIMESTAMPTZ,
    reset_token           TEXT,
    reset_token_expiry    TIMESTAMPTZ,
    failed_login_attempts INT         NOT NULL DEFAULT 0,
    locked_until          TIMESTAMPTZ,
    created_at            TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at            TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at            TIMESTAMPTZ
);

CREATE INDEX idx_users_email ON users (email);
CREATE INDEX idx_users_deleted_at ON users (deleted_at);
