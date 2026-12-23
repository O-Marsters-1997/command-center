-- name: MergedTicketFacts :many
WITH merges AS (
    SELECT ticket_id, at AS merged_at FROM events WHERE kind = 'pr_merged'
)
SELECT t.url AS ticket_id, t.title, t.repo, t.feature, m.merged_at,
       MIN(r.proc_started_at)::timestamptz AS first_run_at,
       COALESCE(SUM(r.cost_usd), 0)::double precision AS weight_usd,
       COALESCE(SUM(COALESCE((r.metrics->>'input')::bigint, 0) + COALESCE((r.metrics->>'cache_write')::bigint, 0)
                    + COALESCE((r.metrics->>'output')::bigint, 0)), 0)::bigint AS tokens,
       COALESCE(SUM((SELECT COALESCE(SUM(v::int), 0) FROM jsonb_each_text(COALESCE(NULLIF(r.metrics->'tools', 'null'::jsonb), '{}'::jsonb)) AS e(k, v))), 0)::bigint AS tool_calls,
       (SELECT COUNT(*) FROM events e WHERE e.ticket_id = t.url AND e.at < m.merged_at
        AND e.kind IN ('refreshed', 'restacked', 'refresh_conflicted'))::bigint AS refreshes,
       (SELECT COUNT(*) FROM events e WHERE e.ticket_id = t.url AND e.at < m.merged_at
        AND e.kind = 'refresh_conflicted')::bigint AS conflicted
FROM tickets t
JOIN merges m ON m.ticket_id = t.url
JOIN runs r ON r.ticket_id = t.url AND r.ended_at IS NOT NULL AND r.ended_at < m.merged_at
WHERE (sqlc.narg(repo)::text IS NULL OR t.repo = sqlc.narg(repo))
  AND (sqlc.narg(feature)::text IS NULL OR t.feature = sqlc.narg(feature))
  AND (m.merged_at AT TIME ZONE sqlc.arg(timezone)::text)::date BETWEEN sqlc.arg(since)::date AND sqlc.arg(until)::date
GROUP BY t.url, t.title, t.repo, t.feature, m.merged_at
HAVING MIN(r.proc_started_at) IS NOT NULL
ORDER BY m.merged_at, t.url;

-- name: BreakdownRuns :many
WITH merges AS (
    SELECT ticket_id, MIN(at)::timestamptz AS merged_at FROM events WHERE kind = 'pr_merged' GROUP BY ticket_id
)
SELECT t.url AS ticket_id, m.merged_at, COALESCE(r.step, '')::text AS step, COALESCE(r.kind, '')::text AS kind,
       r.proc_started_at, r.ended_at, COALESCE(r.cost_usd, 0)::double precision AS cost_usd,
       COALESCE(r.verdict, '')::text AS verdict, COALESCE(r.input_kind, '')::text AS input_kind,
       COALESCE(r.cause_kind, '')::text AS cause_kind, COALESCE(r.cause_step, '')::text AS cause_step,
       COALESCE(r.cause_verdict, '')::text AS cause_verdict,
       launch.created_at AS launched_at
FROM tickets t
JOIN merges m ON m.ticket_id = t.url
LEFT JOIN runs r ON r.ticket_id = t.url AND r.ended_at IS NOT NULL AND r.ended_at < m.merged_at
LEFT JOIN LATERAL (
    SELECT l.created_at FROM runs f
    JOIN launches l ON l.id = f.launch_id
    WHERE f.ticket_id = t.url
    ORDER BY f.id LIMIT 1
) launch ON true
WHERE (sqlc.narg(repo)::text IS NULL OR t.repo = sqlc.narg(repo))
  AND (sqlc.narg(feature)::text IS NULL OR t.feature = sqlc.narg(feature))
  AND (m.merged_at AT TIME ZONE sqlc.arg(timezone)::text)::date BETWEEN sqlc.arg(since)::date AND sqlc.arg(until)::date
ORDER BY t.url, r.id;

-- name: BreakdownStates :many
WITH merges AS (
    SELECT ticket_id, MIN(at) AS merged_at FROM events WHERE kind = 'pr_merged' GROUP BY ticket_id
)
SELECT t.url AS ticket_id, e.at, COALESCE(e.detail, '')::text AS detail
FROM events e
JOIN tickets t ON t.url = e.ticket_id
JOIN merges m ON m.ticket_id = t.url
WHERE e.kind = 'state_entered'
  AND (sqlc.narg(repo)::text IS NULL OR t.repo = sqlc.narg(repo))
  AND (sqlc.narg(feature)::text IS NULL OR t.feature = sqlc.narg(feature))
  AND (m.merged_at AT TIME ZONE sqlc.arg(timezone)::text)::date BETWEEN sqlc.arg(since)::date AND sqlc.arg(until)::date
ORDER BY t.url, e.at, e.id;

-- name: MergedTicketPushes :many
WITH merges AS (
    SELECT ticket_id, MIN(at) AS merged_at FROM events WHERE kind = 'pr_merged' GROUP BY ticket_id
),
spans AS (
    SELECT p.ticket_id, p.id, p.pushed_at,
           COALESCE(LEAD(p.pushed_at) OVER (PARTITION BY p.ticket_id ORDER BY p.pushed_at, p.id), 'infinity'::timestamptz) AS next_at
    FROM pushes p
)
SELECT s.ticket_id, s.pushed_at,
       (CASE
           WHEN EXISTS (SELECT 1 FROM events e WHERE e.ticket_id = s.ticket_id AND e.kind = 'verdict_transition'
                        AND e.detail LIKE 'review_me:%' AND e.at >= s.pushed_at AND e.at < s.next_at) THEN 'green'
           WHEN EXISTS (SELECT 1 FROM events e WHERE e.ticket_id = s.ticket_id AND e.kind = 'verdict_transition'
                        AND e.detail LIKE 'ci_failed:%' AND e.at >= s.pushed_at AND e.at < s.next_at) THEN 'red'
           ELSE 'pending'
       END)::text AS verdict
FROM spans s
JOIN tickets t ON t.url = s.ticket_id
JOIN merges m ON m.ticket_id = s.ticket_id AND s.pushed_at < m.merged_at
WHERE (sqlc.narg(repo)::text IS NULL OR t.repo = sqlc.narg(repo))
  AND (sqlc.narg(feature)::text IS NULL OR t.feature = sqlc.narg(feature))
  AND (m.merged_at AT TIME ZONE sqlc.arg(timezone)::text)::date BETWEEN sqlc.arg(since)::date AND sqlc.arg(until)::date
ORDER BY s.ticket_id, s.pushed_at, s.id;

-- name: ParkEvents :many
SELECT t.url AS ticket_id, t.repo, e.at, COALESCE(e.detail, '')::text AS detail,
       COALESCE((SELECT SUM(COALESCE((r.metrics->>'input')::bigint, 0) + COALESCE((r.metrics->>'cache_write')::bigint, 0)
                            + COALESCE((r.metrics->>'output')::bigint, 0))
                 FROM runs r WHERE r.ticket_id = t.url AND r.ended_at IS NOT NULL AND r.ended_at <= e.at), 0)::bigint AS tokens
FROM events e
JOIN tickets t ON t.url = e.ticket_id
WHERE e.kind = 'parked'
  AND (sqlc.narg(repo)::text IS NULL OR t.repo = sqlc.narg(repo))
  AND (sqlc.narg(feature)::text IS NULL OR t.feature = sqlc.narg(feature))
  AND (e.at AT TIME ZONE sqlc.arg(timezone)::text)::date BETWEEN sqlc.arg(since)::date AND sqlc.arg(until)::date
ORDER BY e.at, e.id;

-- name: ChecksLandedEvents :many
SELECT t.url AS ticket_id, t.repo, e.at, COALESCE(e.detail, '')::text AS detail
FROM events e
JOIN tickets t ON t.url = e.ticket_id
WHERE e.kind = 'checks_landed'
  AND (sqlc.narg(repo)::text IS NULL OR t.repo = sqlc.narg(repo))
  AND (sqlc.narg(feature)::text IS NULL OR t.feature = sqlc.narg(feature))
  AND (e.at AT TIME ZONE sqlc.arg(timezone)::text)::date <= sqlc.arg(until)::date
ORDER BY e.at, e.id;

-- name: CIFixRuns :many
SELECT t.url AS ticket_id, r.proc_started_at::timestamptz AS launched_at,
       (COALESCE((r.metrics->>'input')::bigint, 0) + COALESCE((r.metrics->>'cache_write')::bigint, 0)
        + COALESCE((r.metrics->>'output')::bigint, 0))::bigint AS tokens
FROM runs r
JOIN tickets t ON t.url = r.ticket_id
WHERE r.input_kind = 'ci_log' AND r.proc_started_at IS NOT NULL
  AND (sqlc.narg(repo)::text IS NULL OR t.repo = sqlc.narg(repo))
  AND (sqlc.narg(feature)::text IS NULL OR t.feature = sqlc.narg(feature))
  AND (r.proc_started_at AT TIME ZONE sqlc.arg(timezone)::text)::date BETWEEN sqlc.arg(since)::date AND sqlc.arg(until)::date
ORDER BY r.proc_started_at, r.id;

-- name: TicketInsightRuns :many
SELECT r.id, r.step, r.kind, r.proc_started_at, r.ended_at,
       COALESCE(r.cost_usd, 0)::double precision AS cost_usd,
       COALESCE(r.metrics, '{}'::jsonb) AS metrics, COALESCE(r.outcome, '')::text AS outcome,
       COALESCE(r.verdict, '')::text AS verdict, COALESCE(r.input_kind, '')::text AS input_kind,
       COALESCE(r.cause_kind, '')::text AS cause_kind, COALESCE(r.cause_step, '')::text AS cause_step,
       COALESCE(r.cause_verdict, '')::text AS cause_verdict
FROM runs r
WHERE r.ticket_id = sqlc.arg(ticket) AND r.ended_at IS NOT NULL
  AND r.ended_at < COALESCE((SELECT MIN(e.at) FROM events e WHERE e.ticket_id = r.ticket_id AND e.kind = 'pr_merged'), 'infinity'::timestamptz)
ORDER BY r.id;

-- name: TicketInsightPushes :many
WITH spans AS (
    SELECT p.id, p.pushed_at,
           COALESCE(LEAD(p.pushed_at) OVER (ORDER BY p.pushed_at, p.id), 'infinity'::timestamptz) AS next_at
    FROM pushes p
    WHERE p.ticket_id = sqlc.arg(ticket)
)
SELECT s.pushed_at,
       (CASE
           WHEN EXISTS (SELECT 1 FROM events e WHERE e.ticket_id = sqlc.arg(ticket) AND e.kind = 'verdict_transition'
                        AND e.detail LIKE 'review_me:%' AND e.at >= s.pushed_at AND e.at < s.next_at) THEN 'green'
           WHEN EXISTS (SELECT 1 FROM events e WHERE e.ticket_id = sqlc.arg(ticket) AND e.kind = 'verdict_transition'
                        AND e.detail LIKE 'ci_failed:%' AND e.at >= s.pushed_at AND e.at < s.next_at) THEN 'red'
           ELSE 'pending'
       END)::text AS verdict
FROM spans s
ORDER BY s.pushed_at, s.id;

-- name: TicketMergedAt :many
SELECT at FROM events WHERE ticket_id = sqlc.arg(ticket) AND kind = 'pr_merged' ORDER BY at LIMIT 1;

-- name: TicketStateEvents :many
SELECT at, COALESCE(detail, '')::text AS detail FROM events
WHERE ticket_id = sqlc.arg(ticket) AND kind = 'state_entered'
ORDER BY at, id;

-- name: TicketLaunchedAt :many
SELECT l.created_at FROM runs r
JOIN launches l ON l.id = r.launch_id
WHERE r.ticket_id = sqlc.arg(ticket)
ORDER BY r.id LIMIT 1;

-- name: ConflictPathEvents :many
SELECT e.id AS event_id, t.url AS ticket_id, t.repo, t.feature, e.at, c.path, c.generated
FROM events e
JOIN conflict_paths c ON c.event_id = e.id
JOIN tickets t ON t.url = e.ticket_id
WHERE e.kind = 'refresh_conflicted'
  AND (sqlc.narg(repo)::text IS NULL OR t.repo = sqlc.narg(repo))
  AND (sqlc.narg(feature)::text IS NULL OR t.feature = sqlc.narg(feature))
  AND (e.at AT TIME ZONE sqlc.arg(timezone)::text)::date BETWEEN sqlc.arg(since)::date AND sqlc.arg(until)::date
ORDER BY e.at, e.id, c.path;

-- name: ConflictOpenSpans :many
SELECT t.url AS ticket_id, t.feature, MIN(r.proc_started_at)::timestamptz AS from_at,
       COALESCE((SELECT MIN(e.at) FROM events e WHERE e.ticket_id = t.url AND e.kind = 'pr_merged'), t.withdrawn_at) AS to_at
FROM tickets t
JOIN runs r ON r.ticket_id = t.url AND r.proc_started_at IS NOT NULL
WHERE (sqlc.narg(repo)::text IS NULL OR t.repo = sqlc.narg(repo))
  AND (sqlc.narg(feature)::text IS NULL OR t.feature = sqlc.narg(feature))
  AND EXISTS (SELECT 1 FROM events e JOIN conflict_paths c ON c.event_id = e.id
              WHERE e.ticket_id = t.url AND e.kind = 'refresh_conflicted'
                AND (e.at AT TIME ZONE sqlc.arg(timezone)::text)::date BETWEEN sqlc.arg(since)::date AND sqlc.arg(until)::date)
GROUP BY t.url, t.feature, t.withdrawn_at
ORDER BY t.url;

-- name: DailySpend :many
SELECT (r.proc_started_at AT TIME ZONE sqlc.arg(timezone)::text)::date AS day,
       COALESCE(SUM(r.cost_usd), 0)::double precision AS spend_usd
FROM runs r
JOIN tickets t ON t.url = r.ticket_id
WHERE r.proc_started_at IS NOT NULL
  AND (t.withdrawn_at IS NULL OR EXISTS (SELECT 1 FROM events e WHERE e.ticket_id = t.url AND e.kind = 'pr_merged'))
  AND (sqlc.narg(repo)::text IS NULL OR t.repo = sqlc.narg(repo))
  AND (sqlc.narg(feature)::text IS NULL OR t.feature = sqlc.narg(feature))
  AND (r.proc_started_at AT TIME ZONE sqlc.arg(timezone)::text)::date BETWEEN sqlc.arg(since)::date AND sqlc.arg(until)::date
GROUP BY day
ORDER BY day;

-- name: StepRunFacts :many
SELECT r.workflow, r.workflow_revision AS revision, r.step, r.round, COALESCE(r.verdict, '')::text AS verdict,
       COALESCE(EXTRACT(EPOCH FROM (r.ended_at - r.proc_started_at)), 0)::double precision AS seconds,
       COALESCE(r.cost_usd, 0)::double precision AS spend
FROM runs r
JOIN tickets t ON t.url = r.ticket_id
WHERE r.ended_at IS NOT NULL AND r.proc_started_at IS NOT NULL
  AND (sqlc.narg(repo)::text IS NULL OR t.repo = sqlc.narg(repo))
  AND (sqlc.narg(feature)::text IS NULL OR t.feature = sqlc.narg(feature))
  AND (r.ended_at AT TIME ZONE sqlc.arg(timezone)::text)::date BETWEEN sqlc.arg(since)::date AND sqlc.arg(until)::date
ORDER BY r.id;

-- name: StepParkFacts :many
SELECT (e.detail::jsonb->>'workflow')::text AS workflow, (e.detail::jsonb->>'revision')::int AS revision,
       COALESCE((SELECT r.step FROM runs r WHERE r.ticket_id = e.ticket_id AND r.ended_at IS NOT NULL AND r.proc_started_at IS NOT NULL AND r.ended_at <= e.at
                   AND r.workflow = e.detail::jsonb->>'workflow' AND r.workflow_revision = (e.detail::jsonb->>'revision')::int
                 ORDER BY r.ended_at DESC, r.id DESC LIMIT 1), '')::text AS step
FROM events e
JOIN tickets t ON t.url = e.ticket_id
WHERE e.kind = 'factory_parked'
  AND (sqlc.narg(repo)::text IS NULL OR t.repo = sqlc.narg(repo))
  AND (sqlc.narg(feature)::text IS NULL OR t.feature = sqlc.narg(feature))
  AND (e.at AT TIME ZONE sqlc.arg(timezone)::text)::date BETWEEN sqlc.arg(since)::date AND sqlc.arg(until)::date
ORDER BY e.id;
