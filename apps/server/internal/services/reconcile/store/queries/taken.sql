-- name: ListTaken :many
SELECT url, taken_at FROM tickets WHERE taken_at IS NOT NULL AND withdrawn_at IS NULL LIMIT 1000;

-- name: SetTaken :exec
UPDATE tickets SET taken_at = sqlc.narg(taken_at) WHERE url = sqlc.arg(url);
