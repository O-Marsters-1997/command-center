-- +goose Up
SET lock_timeout = '5s';
ALTER TABLE runs
    ADD COLUMN cause_kind text,
    ADD COLUMN cause_step text,
    ADD COLUMN cause_verdict text,
    ADD CONSTRAINT runs_cause_kind_check CHECK (cause_kind IN ('start', 'round', 'stale', 'input')) NOT VALID;
ALTER TABLE runs VALIDATE CONSTRAINT runs_cause_kind_check;

-- +goose Down
SET lock_timeout = '5s';
ALTER TABLE runs
    DROP COLUMN cause_kind,
    DROP COLUMN cause_step,
    DROP COLUMN cause_verdict;
