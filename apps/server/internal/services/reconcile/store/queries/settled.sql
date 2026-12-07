-- name: InsertSettledTicket :exec
INSERT INTO settled_tickets (ticket_url, outcome, settled_at, pr_number, launch_to_merge, pushes_to_green, runs, cost_usd)
VALUES (
    sqlc.arg(ticket_url), sqlc.arg(outcome), sqlc.arg(settled_at), sqlc.narg(pr_number),
    make_interval(secs => sqlc.narg(launch_to_merge_secs)::float8),
    sqlc.narg(pushes_to_green), sqlc.arg(runs), sqlc.arg(cost_usd)::float8
);

-- name: GetSettledTicket :one
SELECT t.url, t.repo, t.branch, t.title, t.feature,
       s.outcome, s.settled_at, s.pr_number, s.pushes_to_green, s.runs,
       (s.launch_to_merge IS NOT NULL)::bool AS has_launch_to_merge,
       COALESCE(EXTRACT(EPOCH FROM s.launch_to_merge), 0)::float8 AS launch_to_merge_secs,
       s.cost_usd::float8 AS cost_usd,
       s.logs_pruned_at
FROM settled_tickets s JOIN tickets t ON t.url = s.ticket_url
WHERE s.ticket_url = sqlc.arg(url);

-- name: ClaimExpiredRunLogs :many
WITH due AS (
    UPDATE settled_tickets SET logs_pruned_at = sqlc.arg(now)
    WHERE ticket_url IN (
        SELECT d.ticket_url FROM settled_tickets d
        WHERE d.logs_pruned_at IS NULL AND d.settled_at < sqlc.arg(before)
        ORDER BY d.settled_at LIMIT sqlc.arg(batch)
    )
    RETURNING ticket_url
)
SELECT r.id FROM runs r JOIN due ON r.ticket_id = due.ticket_url ORDER BY r.id;

-- name: ClearSettledTickets :exec
DELETE FROM settled_tickets
WHERE ticket_url IN (SELECT jsonb_array_elements_text(sqlc.arg(urls)::jsonb));
