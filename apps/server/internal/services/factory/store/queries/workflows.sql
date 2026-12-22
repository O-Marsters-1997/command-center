-- name: CurrentWorkflowRevision :one
SELECT w.revision, r.hash
FROM workflows w
JOIN workflow_revisions r ON r.workflow = w.name AND r.revision = w.revision
WHERE w.name = sqlc.arg(name)
FOR UPDATE OF w;

-- name: UpsertWorkflow :exec
INSERT INTO workflows (name, revision) VALUES (sqlc.arg(name), sqlc.arg(revision))
ON CONFLICT (name) DO UPDATE SET revision = EXCLUDED.revision;

-- name: InsertWorkflowRevision :exec
INSERT INTO workflow_revisions (workflow, revision, hash, max_fix_rounds, on_failure, messages, pull_request, source, created_at)
VALUES (sqlc.arg(workflow), sqlc.arg(revision), sqlc.arg(hash), sqlc.arg(max_fix_rounds),
    sqlc.narg(on_failure), sqlc.narg(messages), sqlc.narg(pull_request), sqlc.arg(source), sqlc.arg(created_at));

-- name: InsertWorkflowStep :exec
INSERT INTO workflow_steps (workflow, revision, section, position, name, command, model, effort, tools, prompt, writes, resumes)
VALUES (sqlc.arg(workflow), sqlc.arg(revision), sqlc.arg(section), sqlc.arg(position), sqlc.arg(name), sqlc.narg(command),
    sqlc.narg(model), sqlc.narg(effort), sqlc.arg(tools)::text[], sqlc.narg(prompt), sqlc.arg(writes), sqlc.arg(resumes));

-- name: CurrentWorkflows :many
SELECT w.name, w.revision, r.hash, r.max_fix_rounds, r.on_failure, r.messages, r.pull_request
FROM workflows w
JOIN workflow_revisions r ON r.workflow = w.name AND r.revision = w.revision
ORDER BY w.name
LIMIT 1000;

-- name: CurrentWorkflowSteps :many
SELECT s.workflow, s.section, s.name, s.command, s.model, s.effort, s.tools, s.prompt, s.writes, s.resumes
FROM workflow_steps s
JOIN workflows w ON w.name = s.workflow AND w.revision = s.revision
ORDER BY s.workflow, s.section, s.position
LIMIT 10000;

-- name: WorkflowRevisions :many
SELECT r.workflow, r.revision, r.hash, r.max_fix_rounds, r.on_failure, r.messages, r.pull_request
FROM workflow_revisions r
JOIN jsonb_to_recordset(sqlc.arg(refs)::jsonb) AS q(name text, revision int)
  ON r.workflow = q.name AND r.revision = q.revision
LIMIT 1000;

-- name: WorkflowRevisionSteps :many
SELECT s.workflow, s.revision, s.section, s.name, s.command, s.model, s.effort, s.tools, s.prompt, s.writes, s.resumes
FROM workflow_steps s
JOIN jsonb_to_recordset(sqlc.arg(refs)::jsonb) AS q(name text, revision int)
  ON s.workflow = q.name AND s.revision = q.revision
ORDER BY s.workflow, s.revision, s.section, s.position
LIMIT 10000;

-- name: UpsertBinding :exec
INSERT INTO bindings (level, target, workflow) VALUES (sqlc.arg(level), sqlc.arg(target), sqlc.arg(workflow))
ON CONFLICT (level, target) DO UPDATE SET workflow = EXCLUDED.workflow;

-- name: DeleteBinding :execrows
DELETE FROM bindings WHERE level = sqlc.arg(level) AND target = sqlc.arg(target);

-- name: Bindings :many
SELECT level, target, workflow FROM bindings ORDER BY level, target LIMIT 1000;
