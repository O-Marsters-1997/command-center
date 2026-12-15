-- name: GetOwnerSettings :one
SELECT max_agents, max_verifies FROM owner_settings;

-- name: PutOwnerSettings :exec
INSERT INTO owner_settings (id, max_agents, max_verifies, updated_at)
VALUES (true, sqlc.narg(max_agents), sqlc.narg(max_verifies), sqlc.arg(updated_at))
ON CONFLICT (id) DO UPDATE SET
    max_agents = EXCLUDED.max_agents,
    max_verifies = EXCLUDED.max_verifies,
    updated_at = EXCLUDED.updated_at;
