-- +goose Up
SET lock_timeout = '5s';
ALTER TABLE workflow_revisions ADD COLUMN messages text;
ALTER TABLE workflow_steps ADD COLUMN resumes boolean NOT NULL DEFAULT false;
ALTER TABLE runs ADD COLUMN input_kind text NOT NULL DEFAULT ''
    CONSTRAINT runs_input_kind_check CHECK (input_kind IN ('', 'message', 'review_comments', 'ci_log', 'conflict'));
ALTER TABLE runs ADD COLUMN input_key text NOT NULL DEFAULT '';
ALTER TABLE runs ADD COLUMN skipped boolean NOT NULL DEFAULT false;
ALTER TABLE runs ADD COLUMN commits int NOT NULL DEFAULT 0;
CREATE INDEX runs_ticket_input_key_idx ON runs (ticket_id, input_key) WHERE input_key <> '';

-- +goose Down
-- +goose StatementBegin
SET lock_timeout = '5s';
DROP INDEX runs_ticket_input_key_idx;
ALTER TABLE runs DROP COLUMN commits;
ALTER TABLE runs DROP COLUMN skipped;
ALTER TABLE runs DROP COLUMN input_key;
ALTER TABLE runs DROP COLUMN input_kind;
ALTER TABLE workflow_steps DROP COLUMN resumes;
ALTER TABLE workflow_revisions DROP COLUMN messages;
-- +goose StatementEnd
