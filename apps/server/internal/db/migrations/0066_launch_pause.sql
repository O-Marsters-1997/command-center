-- +goose Up
SET lock_timeout = '5s';
CREATE TABLE launch_pause (
    id        boolean PRIMARY KEY DEFAULT true CHECK (id),
    paused_at timestamptz NOT NULL
);

-- +goose Down
SET lock_timeout = '5s';
DROP TABLE launch_pause;
