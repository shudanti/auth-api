-- +goose Up
ALTER TABLE refresh_tokens ADD COLUMN data JSONB DEFAULT '{}'::jsonb NOT NULL;

-- +goose Down
ALTER TABLE refresh_tokens DROP COLUMN data;
