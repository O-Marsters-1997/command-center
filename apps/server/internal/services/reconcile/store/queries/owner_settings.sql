-- name: GetOwnerSettings :one
SELECT max_agents, max_commands, spend_limit_5h, followup_model, followup_effort, subscription_plan FROM owner_settings;

-- name: PutOwnerSettings :exec
INSERT INTO owner_settings (
    id, max_agents, max_commands, spend_limit_5h, followup_model, followup_effort, subscription_plan, updated_at
)
VALUES (
    true, sqlc.narg(max_agents), sqlc.narg(max_commands), sqlc.narg(spend_limit_5h),
    sqlc.narg(followup_model), sqlc.narg(followup_effort), sqlc.narg(subscription_plan), sqlc.arg(updated_at)
)
ON CONFLICT (id) DO UPDATE SET
    max_agents = EXCLUDED.max_agents,
    max_commands = EXCLUDED.max_commands,
    spend_limit_5h = EXCLUDED.spend_limit_5h,
    followup_model = EXCLUDED.followup_model,
    followup_effort = EXCLUDED.followup_effort,
    subscription_plan = EXCLUDED.subscription_plan,
    updated_at = EXCLUDED.updated_at;
