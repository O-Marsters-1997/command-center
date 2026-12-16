-- +goose Up
SET lock_timeout = '5s';
DELETE FROM runs WHERE kind = 'verify';
DELETE FROM events WHERE kind = 'verification_failed';
UPDATE runs SET cause = NULL WHERE cause = 'verify_failed';
ALTER TABLE runs DROP CONSTRAINT runs_cause_check;
ALTER TABLE runs ADD CONSTRAINT runs_cause_check CHECK (cause IS NULL OR cause = 'ci_failed') NOT VALID;
ALTER TABLE runs VALIDATE CONSTRAINT runs_cause_check;
ALTER TABLE runs DROP CONSTRAINT runs_kind_check;
ALTER TABLE runs ADD CONSTRAINT runs_kind_check
    CHECK (kind IN ('agent', 'follow_up', 'command')) NOT VALID;
ALTER TABLE runs VALIDATE CONSTRAINT runs_kind_check;
ALTER TABLE events DROP CONSTRAINT events_kind_check;
ALTER TABLE events ADD CONSTRAINT events_kind_check
    CHECK (kind IN ('push_refused', 'push_failed', 'pushed', 'import_refused', 'remove_worktree_refused',
        'verdict_transition', 'tick_error', 'refresh_refused', 'refresh_conflicted', 'refreshed',
        'restacked', 'retargeted', 'retarget_failed', 'pr_opened',
        'pr_merged', 'checks_landed', 'run_launched', 'run_disposed', 'cut_failed',
        'spawn_failed', 'worktree_removed', 'launch_cancelled', 'merge_aborted',
        'merge_abort_failed', 'follow_up_refused', 'draft_ready', 'draft_ready_failed', 'launch',
        'resolve_started', 'resolve_refused', 'ci_log_unavailable', 'raise_refused', 'parked', 'stage_entered',
        'state_entered', 'step_queued', 'factory_done', 'factory_parked', 'input_received')) NOT VALID;
ALTER TABLE events VALIDATE CONSTRAINT events_kind_check;

-- +goose Down
-- +goose StatementBegin
SELECT 'irreversible: the deleted verify runs and verification_failed events cannot be restored'::int;
-- +goose StatementEnd
