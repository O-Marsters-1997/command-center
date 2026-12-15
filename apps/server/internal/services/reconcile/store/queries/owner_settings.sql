-- name: GetOwnerSettings :one
SELECT max_agents, max_verifies, spend_limit_5h FROM owner_settings;

-- name: PutOwnerSettings :exec
INSERT INTO owner_settings (id, max_agents, max_verifies, spend_limit_5h, updated_at)
VALUES (true, sqlc.narg(max_agents), sqlc.narg(max_verifies), sqlc.narg(spend_limit_5h), sqlc.arg(updated_at))
ON CONFLICT (id) DO UPDATE SET
    max_agents = EXCLUDED.max_agents,
    max_verifies = EXCLUDED.max_verifies,
    spend_limit_5h = EXCLUDED.spend_limit_5h,
    updated_at = EXCLUDED.updated_at;
