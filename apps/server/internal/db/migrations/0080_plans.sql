-- +goose Up
SET lock_timeout = '5s';
-- Retention: plans are kept forever (ADR 17); traces and Insights read them.
CREATE TABLE plans (
    id                bigint GENERATED ALWAYS AS IDENTITY,
    feature           text        NOT NULL,
    version           int         NOT NULL,
    spec_ref          text        NOT NULL,
    spec              text        NOT NULL,
    workflow          text        NOT NULL,
    workflow_revision int         NOT NULL,
    state             text        NOT NULL,
    plan              jsonb,
    refusal           text,
    created_at        timestamptz NOT NULL,
    decided_at        timestamptz,
    CONSTRAINT plans_pkey PRIMARY KEY (id),
    CONSTRAINT plans_feature_version_key UNIQUE (feature, version),
    CONSTRAINT plans_state_check CHECK (state IN ('planning', 'proposed', 'refused', 'approved', 'filed', 'discarded')),
    CONSTRAINT plans_workflow_revision_fkey FOREIGN KEY (workflow, workflow_revision)
        REFERENCES workflow_revisions (workflow, revision)
);
CREATE INDEX plans_workflow_revision_idx ON plans (workflow, workflow_revision);

ALTER TABLE workflow_steps
    ADD COLUMN section text NOT NULL DEFAULT 'factory',
    ADD CONSTRAINT workflow_steps_section_check CHECK (section IN ('factory', 'planner')),
    DROP CONSTRAINT workflow_steps_pkey,
    DROP CONSTRAINT workflow_steps_name_key,
    ADD CONSTRAINT workflow_steps_pkey PRIMARY KEY (workflow, revision, section, position),
    ADD CONSTRAINT workflow_steps_name_key UNIQUE (workflow, revision, section, name);

ALTER TABLE runs
    ADD COLUMN plan_id bigint,
    ADD CONSTRAINT runs_plan_id_fkey FOREIGN KEY (plan_id) REFERENCES plans (id),
    DROP CONSTRAINT runs_owner_check,
    ADD CONSTRAINT runs_owner_check CHECK (ticket_id IS NOT NULL OR launch_id IS NOT NULL OR plan_id IS NOT NULL) NOT VALID,
    ADD CONSTRAINT runs_plan_owner_check CHECK (plan_id IS NULL OR (ticket_id IS NULL AND launch_id IS NULL)) NOT VALID;
ALTER TABLE runs VALIDATE CONSTRAINT runs_owner_check;
ALTER TABLE runs VALIDATE CONSTRAINT runs_plan_owner_check;

-- +goose Down
SET lock_timeout = '5s';
-- +goose StatementBegin
SELECT 'irreversible: plan runs and planner steps have no place in the earlier schema'::int;
-- +goose StatementEnd
