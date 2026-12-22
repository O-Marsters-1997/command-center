-- +goose Up
SET lock_timeout = '5s';
ALTER TABLE workflow_revisions
    ADD COLUMN format text NOT NULL DEFAULT ''
        CONSTRAINT workflow_revisions_format_check CHECK (format IN ('', 'ccx/v2')),
    ADD COLUMN red_ci_step text,
    ADD COLUMN review_comments_step text,
    ADD COLUMN conflicts_step text;

ALTER TABLE workflow_steps
    ADD COLUMN judges text CONSTRAINT workflow_steps_judges_check CHECK (judges IN ('commit', 'change')),
    ADD CONSTRAINT workflow_steps_revision_name_key UNIQUE (workflow, revision, name);

CREATE TABLE workflow_routes (
    workflow text    NOT NULL,
    revision int     NOT NULL,
    step     text    NOT NULL,
    position int     NOT NULL,
    verdict  text    NOT NULL,
    kind     text    NOT NULL CONSTRAINT workflow_routes_kind_check CHECK (kind IN ('step', 'done', 'park')),
    to_step  text    CONSTRAINT workflow_routes_to_step_check CHECK ((kind = 'step') = (to_step IS NOT NULL)),
    commits  boolean NOT NULL DEFAULT false,
    CONSTRAINT workflow_routes_pkey PRIMARY KEY (workflow, revision, step, verdict),
    CONSTRAINT workflow_routes_step_fkey FOREIGN KEY (workflow, revision, step)
        REFERENCES workflow_steps (workflow, revision, name),
    CONSTRAINT workflow_routes_to_step_fkey FOREIGN KEY (workflow, revision, to_step)
        REFERENCES workflow_steps (workflow, revision, name)
);
CREATE INDEX workflow_routes_to_step_idx ON workflow_routes (workflow, revision, to_step);

-- +goose Down
SET lock_timeout = '5s';
DROP TABLE workflow_routes;
ALTER TABLE workflow_steps
    DROP CONSTRAINT workflow_steps_revision_name_key,
    DROP COLUMN judges;
ALTER TABLE workflow_revisions
    DROP COLUMN conflicts_step,
    DROP COLUMN review_comments_step,
    DROP COLUMN red_ci_step,
    DROP COLUMN format;
