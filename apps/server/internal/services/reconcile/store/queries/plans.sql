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

-- name: PlanVersions :many
SELECT version, state FROM plans WHERE feature = sqlc.arg(feature) ORDER BY version DESC LIMIT 100;
