-- +goose Up
SET lock_timeout = '5s';
ALTER TABLE runs DROP CONSTRAINT runs_verdict_check;

-- +goose Down
SET lock_timeout = '5s';
ALTER TABLE runs
    ADD CONSTRAINT runs_verdict_check CHECK (verdict IN ('passed', 'failed', 'skipped')) NOT VALID;
