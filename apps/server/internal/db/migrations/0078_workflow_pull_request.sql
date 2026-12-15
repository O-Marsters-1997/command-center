-- +goose Up
SET lock_timeout = '5s';
ALTER TABLE workflow_revisions ADD COLUMN pull_request text;

-- +goose Down
SET lock_timeout = '5s';
ALTER TABLE workflow_revisions DROP COLUMN pull_request;
