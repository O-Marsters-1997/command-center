-- +goose Up
SET lock_timeout = '5s';
CREATE TABLE workflows (
    name     text PRIMARY KEY,
    revision int  NOT NULL
);
CREATE TABLE workflow_revisions (
    workflow       text        NOT NULL,
    revision       int         NOT NULL,
    hash           text        NOT NULL,
    max_fix_rounds int         NOT NULL DEFAULT 0,
    on_failure     text,
    source         text        NOT NULL,
    created_at     timestamptz NOT NULL,
    CONSTRAINT workflow_revisions_pkey PRIMARY KEY (workflow, revision),
    CONSTRAINT workflow_revisions_workflow_fkey FOREIGN KEY (workflow) REFERENCES workflows (name)
        DEFERRABLE INITIALLY DEFERRED
);
CREATE TABLE workflow_steps (
    workflow text    NOT NULL,
    revision int     NOT NULL,
    position int     NOT NULL,
    name     text    NOT NULL,
    command  text,
    model    text,
    tools    text[]  NOT NULL DEFAULT '{}',
    prompt   text,
    writes   boolean NOT NULL DEFAULT false,
    CONSTRAINT workflow_steps_pkey PRIMARY KEY (workflow, revision, position),
    CONSTRAINT workflow_steps_name_key UNIQUE (workflow, revision, name),
    CONSTRAINT workflow_steps_command_check CHECK (command IN ('setup', 'verify')),
    CONSTRAINT workflow_steps_revision_fkey FOREIGN KEY (workflow, revision)
        REFERENCES workflow_revisions (workflow, revision)
);

-- +goose Down
SET lock_timeout = '5s';
DROP TABLE workflow_steps;
DROP TABLE workflow_revisions;
DROP TABLE workflows;
