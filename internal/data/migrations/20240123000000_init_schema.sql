-- +goose Up
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE IF NOT EXISTS accounts (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    name VARCHAR(255) NOT NULL DEFAULT '',
    username VARCHAR(50) NOT NULL DEFAULT '',
    password TEXT NOT NULL DEFAULT '',
    email VARCHAR(255) NOT NULL DEFAULT '',
    phone VARCHAR(20) NOT NULL DEFAULT '',
    kind SMALLINT NOT NULL DEFAULT 0,
    plan SMALLINT NOT NULL DEFAULT 0,
    status SMALLINT NOT NULL DEFAULT 0,
    scopes TEXT[] DEFAULT '{}',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_accounts_username_kind ON accounts (username, kind) WHERE username != '' AND deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS idx_accounts_email_kind ON accounts (email, kind) WHERE email != '' AND deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS idx_accounts_phone_kind ON accounts (phone, kind) WHERE phone != '' AND deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS refresh_tokens (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    refresh_token TEXT NOT NULL DEFAULT '',
    account_id UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    expires_in INTEGER NOT NULL DEFAULT 0,
    scope TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_refresh_tokens_account_id ON refresh_tokens (account_id);
CREATE INDEX IF NOT EXISTS idx_refresh_tokens_refresh_token ON refresh_tokens (refresh_token);

-- +goose Down
DROP TABLE IF EXISTS refresh_tokens;
DROP TABLE IF EXISTS accounts;
DROP EXTENSION IF EXISTS "uuid-ossp";
