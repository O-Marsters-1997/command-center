-- +goose Up
SET lock_timeout = '5s';
ALTER TABLE runs VALIDATE CONSTRAINT runs_plan_id_fkey;
ALTER TABLE runs VALIDATE CONSTRAINT runs_owner_check;
ALTER TABLE runs VALIDATE CONSTRAINT runs_plan_owner_check;

-- +goose Down
-- +goose StatementBegin
SELECT 'irreversible: validation cannot be undone, and 0083 is itself irreversible'::int;
-- +goose StatementEnd
