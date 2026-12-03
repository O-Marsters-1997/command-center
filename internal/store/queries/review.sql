-- name: DeleteReviewComments :exec
DELETE FROM review_comments WHERE ticket_id = sqlc.arg(ticket_id);
