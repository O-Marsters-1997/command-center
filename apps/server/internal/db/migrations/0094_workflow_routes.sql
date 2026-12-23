-- +goose Up
SET lock_timeout = '5s';
ALTER TABLE workflows
    ADD COLUMN planner_revision int,
    ALTER COLUMN revision DROP NOT NULL,
    ADD CONSTRAINT workflows_revision_check CHECK (revision IS NOT NULL OR planner_revision IS NOT NULL);
UPDATE workflows w SET planner_revision = w.revision
WHERE EXISTS (
    SELECT 1 FROM workflow_steps s
    WHERE s.workflow = w.name AND s.revision = w.revision AND s.section = 'planner'
);
UPDATE workflows w SET revision = NULL
WHERE w.name = 'planner' AND w.planner_revision IS NOT NULL
    AND NOT EXISTS (SELECT 1 FROM bindings b WHERE b.workflow = w.name);

ALTER TABLE workflow_revisions
    ADD COLUMN format text NOT NULL DEFAULT ''
        CONSTRAINT workflow_revisions_format_check CHECK (format IN ('', 'ccx/v2'));

ALTER TABLE workflow_steps
    ADD COLUMN judges text CONSTRAINT workflow_steps_judges_check CHECK (judges IN ('commit', 'change')),
    DROP CONSTRAINT workflow_steps_section_check,
    ADD CONSTRAINT workflow_steps_section_check CHECK (section IN ('factory', 'planner', 'event'));

CREATE TABLE workflow_routes (
    workflow   text    NOT NULL,
    revision   int     NOT NULL,
    section    text    NOT NULL CONSTRAINT workflow_routes_section_check CHECK (section IN ('factory', 'event')),
    step       text    NOT NULL,
    position   int     NOT NULL,
    verdict    text    NOT NULL,
    kind       text    NOT NULL CONSTRAINT workflow_routes_kind_check CHECK (kind IN ('step', 'done', 'park')),
    to_section text    NOT NULL GENERATED ALWAYS AS ('factory') STORED,
    to_step    text    CONSTRAINT workflow_routes_to_step_check CHECK ((kind = 'step') = (to_step IS NOT NULL)),
    commits    boolean NOT NULL DEFAULT false,
    CONSTRAINT workflow_routes_pkey PRIMARY KEY (workflow, revision, section, step, verdict),
    CONSTRAINT workflow_routes_step_fkey FOREIGN KEY (workflow, revision, section, step)
        REFERENCES workflow_steps (workflow, revision, section, name),
    CONSTRAINT workflow_routes_to_step_fkey FOREIGN KEY (workflow, revision, to_section, to_step)
        REFERENCES workflow_steps (workflow, revision, section, name)
);
CREATE INDEX workflow_routes_to_step_idx ON workflow_routes (workflow, revision, to_section, to_step);

-- +goose Down
-- +goose StatementBegin
SELECT 'irreversible: factory and planner revisions of one name cannot share one pointer'::int;
-- +goose StatementEnd
