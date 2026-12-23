-- name: LockWorkflow :one
SELECT name FROM workflows WHERE name = sqlc.arg(name) FOR UPDATE;

-- name: CurrentWorkflowRevision :one
SELECT w.revision, w.planner_revision, f.hash AS factory_hash, p.hash AS planner_hash,
    GREATEST(w.revision, w.planner_revision)::int AS latest
FROM workflows w
LEFT JOIN workflow_revisions f ON f.workflow = w.name AND f.revision = w.revision
LEFT JOIN workflow_revisions p ON p.workflow = w.name AND p.revision = w.planner_revision
WHERE w.name = sqlc.arg(name);

-- name: UpsertWorkflow :exec
INSERT INTO workflows (name, revision, planner_revision)
VALUES (sqlc.arg(name), sqlc.narg(revision), sqlc.narg(planner_revision))
ON CONFLICT (name) DO UPDATE SET revision = EXCLUDED.revision, planner_revision = EXCLUDED.planner_revision;

-- name: CurrentPlannerRefs :many
SELECT name, planner_revision::int AS revision
FROM workflows
WHERE planner_revision IS NOT NULL
ORDER BY name
LIMIT 1000;

-- name: InsertWorkflowRevision :exec
INSERT INTO workflow_revisions (workflow, revision, hash, max_fix_rounds, on_failure, messages, pull_request, source, created_at,
    format)
VALUES (sqlc.arg(workflow), sqlc.arg(revision), sqlc.arg(hash), sqlc.arg(max_fix_rounds),
    sqlc.narg(on_failure), sqlc.narg(messages), sqlc.narg(pull_request), sqlc.arg(source), sqlc.arg(created_at),
    sqlc.arg(format));

-- name: InsertWorkflowStep :exec
INSERT INTO workflow_steps (workflow, revision, section, position, name, command, model, effort, tools, prompt, writes, resumes,
    judges)
VALUES (sqlc.arg(workflow), sqlc.arg(revision), sqlc.arg(section), sqlc.arg(position), sqlc.arg(name), sqlc.narg(command),
    sqlc.narg(model), sqlc.narg(effort), sqlc.arg(tools)::text[], sqlc.narg(prompt), sqlc.arg(writes), sqlc.arg(resumes),
    sqlc.narg(judges));

-- name: InsertWorkflowRoute :exec
INSERT INTO workflow_routes (workflow, revision, section, step, position, verdict, kind, to_step, commits)
VALUES (sqlc.arg(workflow), sqlc.arg(revision), sqlc.arg(section), sqlc.arg(step), sqlc.arg(position), sqlc.arg(verdict),
    sqlc.arg(kind), sqlc.narg(to_step), sqlc.arg(commits));

-- name: CurrentWorkflows :many
SELECT w.name AS workflow, r.revision, r.hash, r.max_fix_rounds, r.on_failure, r.messages, r.pull_request,
    r.format
FROM workflows w
JOIN workflow_revisions r ON r.workflow = w.name AND r.revision = w.revision
ORDER BY w.name
LIMIT 1000;

-- name: CurrentWorkflowSteps :many
SELECT s.workflow, s.revision, s.section, s.name, s.command, s.model, s.effort, s.tools, s.prompt, s.writes, s.resumes,
    s.judges
FROM workflow_steps s
JOIN workflows w ON w.name = s.workflow AND w.revision = s.revision
ORDER BY s.workflow, s.section, s.position
LIMIT 10000;

-- name: CurrentWorkflowRoutes :many
SELECT t.workflow, t.revision, t.step, t.verdict, t.kind, t.to_step, t.commits
FROM workflow_routes t
JOIN workflows w ON w.name = t.workflow AND w.revision = t.revision
ORDER BY t.workflow, t.step, t.position
LIMIT 100000;

-- name: WorkflowRevisions :many
SELECT r.workflow, r.revision, r.hash, r.max_fix_rounds, r.on_failure, r.messages, r.pull_request,
    r.format
FROM workflow_revisions r
JOIN jsonb_to_recordset(sqlc.arg(refs)::jsonb) AS q(name text, revision int)
  ON r.workflow = q.name AND r.revision = q.revision
LIMIT 1000;

-- name: WorkflowRevisionSteps :many
SELECT s.workflow, s.revision, s.section, s.name, s.command, s.model, s.effort, s.tools, s.prompt, s.writes, s.resumes,
    s.judges
FROM workflow_steps s
JOIN jsonb_to_recordset(sqlc.arg(refs)::jsonb) AS q(name text, revision int)
  ON s.workflow = q.name AND s.revision = q.revision
ORDER BY s.workflow, s.revision, s.section, s.position
LIMIT 10000;

-- name: WorkflowRevisionRoutes :many
SELECT t.workflow, t.revision, t.step, t.verdict, t.kind, t.to_step, t.commits
FROM workflow_routes t
JOIN jsonb_to_recordset(sqlc.arg(refs)::jsonb) AS q(name text, revision int)
  ON t.workflow = q.name AND t.revision = q.revision
ORDER BY t.workflow, t.revision, t.step, t.position
LIMIT 100000;

-- name: UpsertBinding :exec
INSERT INTO bindings (level, target, workflow) VALUES (sqlc.arg(level), sqlc.arg(target), sqlc.arg(workflow))
ON CONFLICT (level, target) DO UPDATE SET workflow = EXCLUDED.workflow;

-- name: DeleteBinding :execrows
DELETE FROM bindings WHERE level = sqlc.arg(level) AND target = sqlc.arg(target);

-- name: Bindings :many
SELECT level, target, workflow FROM bindings ORDER BY level, target LIMIT 1000;
