-- +goose Up
SET lock_timeout = '5s';
ALTER TABLE owner_settings
    ADD COLUMN subscription_plan text
        CONSTRAINT owner_settings_subscription_plan_check CHECK (subscription_plan IN ('Pro', 'Max 5x', 'Max 20x'));

-- +goose Down
SET lock_timeout = '5s';
ALTER TABLE owner_settings DROP COLUMN subscription_plan;
