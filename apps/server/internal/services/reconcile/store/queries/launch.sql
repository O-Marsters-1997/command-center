-- name: ClaimLaunchIntents :many
UPDATE intents SET consumed_at = sqlc.arg(at)
WHERE verb = 'launch' AND consumed_at IS NULL
RETURNING id, ticket_id, payload;

-- name: InsertLaunch :one
INSERT INTO launches (created_at, state, context, model, effort, workflow, workflow_revision)
SELECT sqlc.arg(created_at), 'active', sqlc.arg(context), sqlc.narg(model), sqlc.narg(effort), r.workflow, r.revision
FROM workflow_revisions r
WHERE r.workflow = sqlc.arg(workflow) AND r.revision = sqlc.arg(workflow_revision)
RETURNING id;

-- name: RefuseLaunchIntents :exec
UPDATE intents SET outcome = 'failed', detail = sqlc.arg(detail), finished_at = sqlc.arg(at)
WHERE id IN (SELECT jsonb_array_elements_text(sqlc.arg(ids)::jsonb)::bigint);

-- name: InsertLaunchTickets :exec
INSERT INTO launch_tickets (launch_id, ticket_id, prompt_hash)
SELECT sqlc.arg(launch_id)::bigint, m.ticket_id, m.prompt_hash
FROM jsonb_to_recordset(sqlc.arg(tickets)::jsonb) AS m(ticket_id text, prompt_hash text);

-- name: InsertLaunchStepChoices :exec
INSERT INTO launch_step_choices (launch_id, step, model, effort)
SELECT sqlc.arg(launch_id)::bigint, c.step, c.model, c.effort
FROM jsonb_to_recordset(sqlc.arg(choices)::jsonb) AS c(step text, model text, effort text);

-- name: ListLaunchStepChoices :many
SELECT c.launch_id, c.step, c.model, c.effort
FROM launch_step_choices c
JOIN launches l ON l.id = c.launch_id
WHERE l.state = 'active'
ORDER BY c.launch_id DESC, c.step
LIMIT sqlc.arg(max_rows);

-- name: InsertLaunchEvent :exec
INSERT INTO events (at, ticket_id, kind, detail) VALUES (sqlc.arg(at), NULL, 'launch', sqlc.arg(detail));

-- name: ListLaunchTickets :many
SELECT lm.ticket_id, lm.launch_id, l.state, lm.prompt_hash, l.context, l.model, l.effort, l.workflow, l.workflow_revision,
       COUNT(*) OVER (PARTITION BY lm.launch_id) AS tickets
FROM launch_tickets lm
JOIN launches l ON l.id = lm.launch_id
WHERE l.state IN ('active', 'cancelled')
ORDER BY (l.state = 'active') DESC, lm.launch_id DESC, lm.ticket_id
LIMIT sqlc.arg(max_rows);

-- name: ArmedDependent :one
SELECT lm.ticket_id
FROM launch_tickets lm
JOIN launches l ON l.id = lm.launch_id
JOIN tickets t ON t.url = lm.ticket_id
WHERE l.state = 'active' AND t.blocked_by @> to_jsonb(sqlc.arg(ticket_id)::text)
  AND NOT EXISTS (SELECT 1 FROM runs r WHERE r.ticket_id = lm.ticket_id)
ORDER BY lm.ticket_id
LIMIT 1;

-- name: DisarmMember :exec
DELETE FROM launch_tickets lm USING launches l
WHERE l.id = lm.launch_id AND l.state = 'active' AND lm.ticket_id = sqlc.arg(ticket_id);

-- name: CancelEmptyLaunches :exec
UPDATE launches SET state = 'cancelled'
WHERE state = 'active' AND NOT EXISTS (SELECT 1 FROM launch_tickets WHERE launch_id = launches.id);

-- name: FeatureFirstLaunch :one
SELECT l.created_at
FROM launches l
JOIN launch_tickets lm ON lm.launch_id = l.id
JOIN tickets t ON t.url = lm.ticket_id
WHERE t.feature = sqlc.arg(feature) AND l.state <> 'cancelled'
ORDER BY l.created_at
LIMIT 1;
