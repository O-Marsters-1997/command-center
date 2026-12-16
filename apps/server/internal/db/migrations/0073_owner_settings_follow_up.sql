-- +goose Up
SET lock_timeout = '5s';
ALTER TABLE owner_settings
    ADD COLUMN followup_model text,
    ADD COLUMN followup_effort text
        CONSTRAINT owner_settings_followup_effort_check CHECK (followup_effort IN ('low', 'medium', 'high', 'max'));

-- +goose Down
SET lock_timeout = '5s';
ALTER TABLE owner_settings DROP COLUMN followup_effort, DROP COLUMN followup_model;
