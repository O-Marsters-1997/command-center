-- +goose Up
SET lock_timeout = '5s';
ALTER TABLE owner_settings RENAME COLUMN max_verifies TO max_commands;
ALTER TABLE owner_settings RENAME CONSTRAINT owner_settings_max_verifies_check TO owner_settings_max_commands_check;

-- +goose Down
SET lock_timeout = '5s';
ALTER TABLE owner_settings RENAME CONSTRAINT owner_settings_max_commands_check TO owner_settings_max_verifies_check;
ALTER TABLE owner_settings RENAME COLUMN max_commands TO max_verifies;
