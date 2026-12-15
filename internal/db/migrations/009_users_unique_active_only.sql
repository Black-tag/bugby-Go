-- +goose Up
-- Allow re-using email/username after soft delete (uniqueness only among active rows).
ALTER TABLE users DROP CONSTRAINT IF EXISTS users_email_key;
ALTER TABLE users DROP CONSTRAINT IF EXISTS users_username_key;

CREATE UNIQUE INDEX users_email_unique_active ON users (email) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX users_username_unique_active ON users (username) WHERE deleted_at IS NULL;

-- +goose Down
DROP INDEX IF EXISTS users_email_unique_active;
DROP INDEX IF EXISTS users_username_unique_active;

ALTER TABLE users ADD CONSTRAINT users_email_key UNIQUE (email);
ALTER TABLE users ADD CONSTRAINT users_username_key UNIQUE (username);