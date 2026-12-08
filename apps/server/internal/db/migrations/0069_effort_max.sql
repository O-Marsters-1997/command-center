-- +goose Up
SET lock_timeout = '5s';
ALTER TABLE launches DROP CONSTRAINT launches_effort_check;
ALTER TABLE launches ADD CONSTRAINT launches_effort_check
    CHECK (effort IN ('low', 'medium', 'high', 'max')) NOT VALID;
ALTER TABLE launches VALIDATE CONSTRAINT launches_effort_check;
ALTER TABLE runs DROP CONSTRAINT runs_effort_check;
ALTER TABLE runs ADD CONSTRAINT runs_effort_check
    CHECK (effort IN ('low', 'medium', 'high', 'max')) NOT VALID;
ALTER TABLE runs VALIDATE CONSTRAINT runs_effort_check;

-- +goose Down
SET lock_timeout = '5s';
UPDATE runs SET effort = 'high' WHERE effort = 'max';
UPDATE launches SET effort = 'high' WHERE effort = 'max';
ALTER TABLE runs DROP CONSTRAINT runs_effort_check;
ALTER TABLE runs ADD CONSTRAINT runs_effort_check
    CHECK (effort IN ('low', 'medium', 'high')) NOT VALID;
ALTER TABLE runs VALIDATE CONSTRAINT runs_effort_check;
ALTER TABLE launches DROP CONSTRAINT launches_effort_check;
ALTER TABLE launches ADD CONSTRAINT launches_effort_check
    CHECK (effort IN ('low', 'medium', 'high')) NOT VALID;
ALTER TABLE launches VALIDATE CONSTRAINT launches_effort_check;
