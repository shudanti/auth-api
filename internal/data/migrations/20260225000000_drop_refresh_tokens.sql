-- +goose Up
DROP TABLE IF EXISTS refresh_tokens;

-- +goose Down
CREATE TABLE IF NOT EXISTS refresh_tokens (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    refresh_token TEXT NOT NULL DEFAULT '',
    account_id UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    expires_in INTEGER NOT NULL DEFAULT 0,
    scope TEXT NOT NULL DEFAULT '',
    data JSONB DEFAULT '{}'::jsonb NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_refresh_tokens_account_id ON refresh_tokens (account_id);
CREATE INDEX IF NOT EXISTS idx_refresh_tokens_refresh_token ON refresh_tokens (refresh_token);
