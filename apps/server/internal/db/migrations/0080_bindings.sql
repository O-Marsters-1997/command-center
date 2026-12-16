-- +goose Up
SET lock_timeout = '5s';
CREATE TABLE bindings (
    level    text NOT NULL,
    target   text NOT NULL,
    workflow text NOT NULL,
    CONSTRAINT bindings_pkey PRIMARY KEY (level, target),
    CONSTRAINT bindings_level_check CHECK (level IN ('feature', 'project', 'repo', 'default')),
    CONSTRAINT bindings_target_check CHECK ((level = 'default') = (target = '')),
    CONSTRAINT bindings_workflow_fkey FOREIGN KEY (workflow) REFERENCES workflows (name)
);
CREATE INDEX bindings_workflow_idx ON bindings (workflow);

-- +goose Down
SET lock_timeout = '5s';
DROP TABLE bindings;
