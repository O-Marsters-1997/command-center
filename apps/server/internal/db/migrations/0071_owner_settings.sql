-- +goose Up
SET lock_timeout = '5s';
CREATE TABLE owner_settings (
    id           boolean PRIMARY KEY DEFAULT true
        CONSTRAINT owner_settings_id_check CHECK (id),
    max_agents   smallint
        CONSTRAINT owner_settings_max_agents_check CHECK (max_agents BETWEEN 1 AND 12),
    max_verifies smallint
        CONSTRAINT owner_settings_max_verifies_check CHECK (max_verifies BETWEEN 1 AND 6),
    updated_at   timestamptz NOT NULL
);

-- +goose Down
SET lock_timeout = '5s';
DROP TABLE owner_settings;
