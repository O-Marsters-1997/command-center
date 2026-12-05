-- name: GetLaunchPause :one
SELECT paused_at FROM launch_pause;

-- name: PutLaunchPause :exec
INSERT INTO launch_pause (paused_at) VALUES (sqlc.arg(paused_at))
ON CONFLICT (id) DO UPDATE SET paused_at = EXCLUDED.paused_at;

-- name: DeleteLaunchPause :exec
DELETE FROM launch_pause;
