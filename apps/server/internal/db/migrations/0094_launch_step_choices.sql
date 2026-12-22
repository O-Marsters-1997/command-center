-- +goose Up
SET lock_timeout = '5s';
ALTER TABLE workflow_steps
    ADD COLUMN effort text CONSTRAINT workflow_steps_effort_check CHECK (effort IN ('low', 'medium', 'high', 'max'));
CREATE TABLE launch_step_choices (
    launch_id bigint NOT NULL CONSTRAINT launch_step_choices_launch_id_fkey REFERENCES launches (id) ON DELETE CASCADE,
    step      text   NOT NULL,
    model     text   NOT NULL,
    effort    text   NOT NULL CONSTRAINT launch_step_choices_effort_check CHECK (effort IN ('low', 'medium', 'high', 'max')),
    CONSTRAINT launch_step_choices_pkey PRIMARY KEY (launch_id, step)
);

-- +goose Down
SET lock_timeout = '5s';
DROP TABLE launch_step_choices;
ALTER TABLE workflow_steps DROP COLUMN effort;
