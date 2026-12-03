-- name: ListRepos :many
SELECT name, state, refusal_kind, refusal FROM repos ORDER BY name;
