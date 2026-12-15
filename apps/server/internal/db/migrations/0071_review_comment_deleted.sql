-- +goose Up
SET lock_timeout = '5s';
ALTER TABLE review_comments ADD COLUMN deleted_at timestamptz;

-- +goose Down
SET lock_timeout = '5s';
ALTER TABLE review_comments DROP COLUMN deleted_at;
