-- +goose Up
SET lock_timeout = '5s';
ALTER TABLE launches ALTER COLUMN workflow DROP DEFAULT;

-- +goose Down
SET lock_timeout = '5s';
ALTER TABLE launches ALTER COLUMN workflow SET DEFAULT 'v0';
