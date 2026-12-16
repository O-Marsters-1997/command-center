-- +goose Up
SET lock_timeout = '5s';
ALTER TABLE launch_members RENAME TO launch_tickets;
ALTER INDEX launch_members_ticket_id_idx RENAME TO launch_tickets_ticket_id_idx;
ALTER TABLE launches ADD COLUMN workflow_revision int NOT NULL DEFAULT 1;
ALTER TABLE launches ALTER COLUMN workflow_revision DROP DEFAULT;
ALTER TABLE launches ADD CONSTRAINT launches_workflow_revision_fkey
    FOREIGN KEY (workflow, workflow_revision) REFERENCES workflow_revisions (workflow, revision) NOT VALID;
ALTER TABLE runs ADD COLUMN workflow_revision int NOT NULL DEFAULT 1;
ALTER TABLE runs ALTER COLUMN workflow_revision DROP DEFAULT;
ALTER TABLE runs DROP COLUMN workflow_hash;
ALTER TABLE runs ADD CONSTRAINT runs_workflow_revision_fkey
    FOREIGN KEY (workflow, workflow_revision) REFERENCES workflow_revisions (workflow, revision) NOT VALID;

-- +goose Down
SET lock_timeout = '5s';
ALTER TABLE runs DROP CONSTRAINT runs_workflow_revision_fkey;
ALTER TABLE runs ADD COLUMN workflow_hash text NOT NULL DEFAULT '';
UPDATE runs SET workflow_hash = r.hash
    FROM workflow_revisions r WHERE r.workflow = runs.workflow AND r.revision = runs.workflow_revision;
ALTER TABLE runs ALTER COLUMN workflow_hash DROP DEFAULT;
ALTER TABLE runs DROP COLUMN workflow_revision;
ALTER TABLE launches DROP CONSTRAINT launches_workflow_revision_fkey;
ALTER TABLE launches DROP COLUMN workflow_revision;
ALTER INDEX launch_tickets_ticket_id_idx RENAME TO launch_members_ticket_id_idx;
ALTER TABLE launch_tickets RENAME TO launch_members;
