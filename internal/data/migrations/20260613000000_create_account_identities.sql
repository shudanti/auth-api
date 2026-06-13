-- +goose Up
CREATE TABLE IF NOT EXISTS account_identities (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    account_id UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    provider VARCHAR(32) NOT NULL,
    provider_subject VARCHAR(255) NOT NULL,
    email VARCHAR(255) NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_account_identities_provider_subject
    ON account_identities (provider, provider_subject);

CREATE INDEX IF NOT EXISTS idx_account_identities_account_id
    ON account_identities (account_id);

-- +goose Down
DROP TABLE IF EXISTS account_identities;
