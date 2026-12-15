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
UPDATE runs SET workflow_hash = '1d7f8f85c39feee1560c312eb0c9173ae8f543778dc0c3a04ce1945feb1309f7'
    WHERE workflow_hash = '92dbae79cf537fa1b42a130218fa6271fc7d078f520b3102df10f6b267530f7e';
UPDATE runs SET workflow_hash = '5acbdc74047b003f7bad8bb405686e2c97e92b7189feab2d4b70372c7c9eae6a'
    WHERE workflow_hash = 'ce48c99c271689f2aee7d102b3bc509b23e1cd294a69d6a1d0765b8d4b49991a';

-- +goose Down
SET lock_timeout = '5s';
UPDATE runs SET workflow_hash = '92dbae79cf537fa1b42a130218fa6271fc7d078f520b3102df10f6b267530f7e'
    WHERE workflow_hash = '1d7f8f85c39feee1560c312eb0c9173ae8f543778dc0c3a04ce1945feb1309f7';
UPDATE runs SET workflow_hash = 'ce48c99c271689f2aee7d102b3bc509b23e1cd294a69d6a1d0765b8d4b49991a'
    WHERE workflow_hash = '5acbdc74047b003f7bad8bb405686e2c97e92b7189feab2d4b70372c7c9eae6a';
DROP TABLE workflow_steps;
DROP TABLE workflow_revisions;
DROP TABLE workflows;
