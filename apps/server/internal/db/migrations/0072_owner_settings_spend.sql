-- +goose Up
SET lock_timeout = '5s';
ALTER TABLE owner_settings
    ADD COLUMN spend_limit_5h smallint
        CONSTRAINT owner_settings_spend_limit_5h_check CHECK (spend_limit_5h BETWEEN 0 AND 100);

-- +goose Down
SET lock_timeout = '5s';
ALTER TABLE owner_settings DROP COLUMN spend_limit_5h;
