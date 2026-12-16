-- +goose Up
SET lock_timeout = '5s';
ALTER TABLE runs DROP COLUMN cause;

-- +goose Down
-- +goose StatementBegin
SELECT 'irreversible: the dropped cause values cannot be restored'::int;
-- +goose StatementEnd
