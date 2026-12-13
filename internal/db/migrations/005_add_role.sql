-- +goose Up
-- Superseded by 007 (roles table + users.role_id). Kept for migration history on existing DBs.
ALTER TABLE users ADD COLUMN IF NOT EXISTS role TEXT NOT NULL DEFAULT 'user';

-- +goose Down
ALTER TABLE users DROP COLUMN IF EXISTS role;