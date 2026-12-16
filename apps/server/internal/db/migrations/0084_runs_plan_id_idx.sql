-- +goose NO TRANSACTION
-- +goose Up
CREATE INDEX CONCURRENTLY runs_plan_id_idx ON runs (plan_id) WHERE plan_id IS NOT NULL;

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS runs_plan_id_idx;
