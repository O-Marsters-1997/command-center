-- name: AddReviewComment :one
INSERT INTO review_comments (ticket_id, tip, path, line, side, hunk, body, created_at)
VALUES (sqlc.arg(ticket_id), sqlc.arg(tip), sqlc.arg(path), sqlc.arg(line), sqlc.arg(side), sqlc.arg(hunk), sqlc.arg(body), sqlc.arg(created_at))
RETURNING id;

-- name: DeleteTicketReviewComments :exec
DELETE FROM review_comments WHERE ticket_id = sqlc.arg(ticket_id);

-- name: DeleteReviewComment :execrows
DELETE FROM review_comments WHERE ticket_id = sqlc.arg(ticket_id) AND id = sqlc.arg(id);

-- name: ListReviewComments :many
SELECT id, tip, path, line, side, hunk, body
FROM review_comments
WHERE ticket_id = sqlc.arg(ticket_id) AND deleted_at IS NULL
ORDER BY id
LIMIT 1000;

-- name: EditReviewComment :execrows
UPDATE review_comments SET body = sqlc.arg(body) WHERE ticket_id = sqlc.arg(ticket_id) AND id = sqlc.arg(id);

-- name: GetReviewComment :one
SELECT id, ticket_id, tip, path, line, side, hunk, body, (deleted_at IS NOT NULL)::boolean AS deleted
FROM review_comments
WHERE id = sqlc.arg(id);

-- name: SetReviewCommentDeleted :execrows
UPDATE review_comments
SET deleted_at = sqlc.narg(deleted_at)
WHERE id = sqlc.arg(id);
