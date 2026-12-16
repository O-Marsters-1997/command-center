-- name: InsertPlan :one
INSERT INTO plans (feature, version, spec_ref, spec, workflow, workflow_revision, state, created_at)
SELECT sqlc.arg(feature), COALESCE(MAX(version), 0) + 1, sqlc.arg(spec_ref), sqlc.arg(spec),
    sqlc.arg(workflow), sqlc.arg(workflow_revision), 'planning', sqlc.arg(created_at)
FROM plans WHERE feature = sqlc.arg(feature)
RETURNING id, version;

-- name: SetPlanProposed :execrows
UPDATE plans SET state = 'proposed', plan = sqlc.arg(plan)::jsonb
WHERE id = sqlc.arg(id) AND state = 'planning';

-- name: SetPlanRefused :execrows
UPDATE plans SET state = 'refused', refusal = sqlc.arg(refusal), decided_at = sqlc.arg(decided_at)
WHERE id = sqlc.arg(id) AND state = 'planning';

-- name: DecidePlan :execrows
UPDATE plans SET state = sqlc.arg(state), decided_at = sqlc.arg(decided_at)
WHERE id = sqlc.arg(id) AND state = sqlc.arg(from_state);

-- name: LatestPlan :one
SELECT id, feature, version, spec_ref, spec, workflow, workflow_revision, state,
    COALESCE(plan, 'null'::jsonb)::jsonb AS plan, refusal, created_at, decided_at
FROM plans WHERE feature = sqlc.arg(feature) ORDER BY version DESC LIMIT 1;

-- name: PlanningPlans :many
SELECT id, feature, version, spec_ref, spec, workflow, workflow_revision
FROM plans WHERE state = 'planning' ORDER BY id LIMIT 100;

-- name: PlanRuns :many
SELECT r.id, r.plan_id, r.step, r.pgid, r.proc_started_at, r.log_path, r.outcome
FROM runs r JOIN plans p ON p.id = r.plan_id
WHERE p.state = 'planning' ORDER BY r.id LIMIT 1000;

-- name: InsertPlanRun :one
INSERT INTO runs (plan_id, kind, prompt_hash, step, workflow, workflow_revision)
VALUES (sqlc.arg(plan_id), 'agent', '', sqlc.arg(step), sqlc.arg(workflow), sqlc.arg(workflow_revision))
RETURNING id;

-- name: PlanVersions :many
SELECT version, state FROM plans WHERE feature = sqlc.arg(feature) ORDER BY version DESC LIMIT 100;

-- name: PlanRunsOf :many
SELECT id, step, proc_started_at, outcome FROM runs WHERE plan_id = sqlc.arg(plan_id) ORDER BY id LIMIT 100;
