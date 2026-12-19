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

-- name: ListSettledTickets :many
SELECT t.url, t.repo, t.branch, t.title, t.feature,
       s.outcome, s.settled_at, s.pr_number, s.pushes_to_green, s.runs,
       (s.launch_to_merge IS NOT NULL)::bool AS has_launch_to_merge,
       COALESCE(EXTRACT(EPOCH FROM s.launch_to_merge), 0)::float8 AS launch_to_merge_secs,
       s.cost_usd::float8 AS cost_usd,
       s.logs_pruned_at
FROM settled_tickets s JOIN tickets t ON t.url = s.ticket_url
WHERE (jsonb_array_length(sqlc.arg(repos)::jsonb) = 0 OR t.repo IN (SELECT jsonb_array_elements_text(sqlc.arg(repos)::jsonb)))
  AND (sqlc.arg(feature)::text = '' OR t.feature = sqlc.arg(feature)::text)
  AND (sqlc.narg(since)::timestamptz IS NULL OR s.settled_at >= sqlc.narg(since)::timestamptz)
  AND (sqlc.arg(search)::text = ''
       OR strpos(lower(t.title || ' ' || t.feature || ' ' || t.repo || ' #' || regexp_replace(t.url, '^.*/', '')),
                 lower(sqlc.arg(search)::text)) > 0)
ORDER BY s.settled_at DESC, t.url
LIMIT sqlc.arg(row_limit) OFFSET sqlc.arg(row_offset);

-- name: SettledTicketStats :one
SELECT count(*)::int AS total,
       (count(*) FILTER (WHERE s.outcome = 'merged'))::int AS merged,
       (count(*) FILTER (WHERE s.outcome = 'closed'))::int AS closed,
       COALESCE(sum(s.cost_usd) FILTER (WHERE s.outcome = 'merged'), 0)::float8 AS cost_usd,
       (count(s.launch_to_merge) > 0)::bool AS has_median,
       COALESCE(percentile_cont(0.5) WITHIN GROUP (ORDER BY EXTRACT(EPOCH FROM s.launch_to_merge)), 0)::float8 AS median_secs
FROM settled_tickets s JOIN tickets t ON t.url = s.ticket_url
WHERE (jsonb_array_length(sqlc.arg(repos)::jsonb) = 0 OR t.repo IN (SELECT jsonb_array_elements_text(sqlc.arg(repos)::jsonb)))
  AND (sqlc.arg(feature)::text = '' OR t.feature = sqlc.arg(feature)::text)
  AND (sqlc.narg(since)::timestamptz IS NULL OR s.settled_at >= sqlc.narg(since)::timestamptz)
  AND (sqlc.arg(search)::text = ''
       OR strpos(lower(t.title || ' ' || t.feature || ' ' || t.repo || ' #' || regexp_replace(t.url, '^.*/', '')),
                 lower(sqlc.arg(search)::text)) > 0);

-- name: ListSettledFeatures :many
SELECT DISTINCT t.feature
FROM settled_tickets s JOIN tickets t ON t.url = s.ticket_url
WHERE t.feature <> ''
  AND (jsonb_array_length(sqlc.arg(repos)::jsonb) = 0 OR t.repo IN (SELECT jsonb_array_elements_text(sqlc.arg(repos)::jsonb)))
ORDER BY t.feature;
