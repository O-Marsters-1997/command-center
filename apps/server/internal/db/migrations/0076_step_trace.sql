-- +goose Up
SET lock_timeout = '5s';
ALTER TABLE runs ADD COLUMN round int NOT NULL DEFAULT 0;
ALTER TABLE runs ADD COLUMN verdict text
    CONSTRAINT runs_verdict_check CHECK (verdict IN ('passed', 'failed', 'skipped'));
ALTER TABLE runs DROP CONSTRAINT runs_one_owner;
ALTER TABLE runs ADD CONSTRAINT runs_owner_check CHECK (ticket_id IS NOT NULL OR launch_id IS NOT NULL) NOT VALID;
ALTER TABLE runs VALIDATE CONSTRAINT runs_owner_check;
ALTER TABLE events DROP CONSTRAINT events_kind_check;
ALTER TABLE events ADD CONSTRAINT events_kind_check
    CHECK (kind IN ('push_refused', 'push_failed', 'pushed', 'import_refused', 'remove_worktree_refused',
        'verdict_transition', 'tick_error', 'refresh_refused', 'refresh_conflicted', 'refreshed',
        'restacked', 'verification_failed', 'retargeted', 'retarget_failed', 'pr_opened',
        'pr_merged', 'checks_landed', 'run_launched', 'run_disposed', 'cut_failed',
        'spawn_failed', 'worktree_removed', 'launch_cancelled', 'merge_aborted',
        'merge_abort_failed', 'follow_up_refused', 'draft_ready', 'draft_ready_failed', 'launch',
        'resolve_started', 'resolve_refused', 'ci_log_unavailable', 'raise_refused', 'parked', 'stage_entered',
        'state_entered', 'step_queued', 'factory_done', 'factory_parked', 'input_received')) NOT VALID;
ALTER TABLE events VALIDATE CONSTRAINT events_kind_check;

-- +goose Down
-- +goose StatementBegin
SET lock_timeout = '5s';
DELETE FROM events WHERE kind IN ('step_queued', 'factory_done', 'factory_parked', 'input_received');
ALTER TABLE events DROP CONSTRAINT events_kind_check;
ALTER TABLE events ADD CONSTRAINT events_kind_check
    CHECK (kind IN ('push_refused', 'push_failed', 'pushed', 'import_refused', 'remove_worktree_refused',
        'verdict_transition', 'tick_error', 'refresh_refused', 'refresh_conflicted', 'refreshed',
        'restacked', 'verification_failed', 'retargeted', 'retarget_failed', 'pr_opened',
        'pr_merged', 'checks_landed', 'run_launched', 'run_disposed', 'cut_failed',
        'spawn_failed', 'worktree_removed', 'launch_cancelled', 'merge_aborted',
        'merge_abort_failed', 'follow_up_refused', 'draft_ready', 'draft_ready_failed', 'launch',
        'resolve_started', 'resolve_refused', 'ci_log_unavailable', 'raise_refused', 'parked', 'stage_entered',
        'state_entered')) NOT VALID;
ALTER TABLE events VALIDATE CONSTRAINT events_kind_check;
ALTER TABLE runs DROP CONSTRAINT runs_owner_check;
UPDATE runs SET launch_id = NULL WHERE ticket_id IS NOT NULL;
ALTER TABLE runs ADD CONSTRAINT runs_one_owner CHECK ((ticket_id IS NULL) <> (launch_id IS NULL));
ALTER TABLE runs DROP COLUMN verdict;
ALTER TABLE runs DROP COLUMN round;
-- +goose StatementEnd
