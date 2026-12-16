-- +goose Up
SET lock_timeout = '5s';
ALTER TABLE intents DROP CONSTRAINT intents_verb_check;
ALTER TABLE intents ADD CONSTRAINT intents_verb_check
    CHECK (verb IN ('launch', 'kill', 're-run', 'retry-push', 'remove-worktree', 'cancel',
        'refresh', 'abort', 'follow-up', 'import', 'track', 'edit_ticket', 'raise',
        'adopt-head', 'refresh-repo', 'take-over', 'hand-back', 'pause-launch', 'resume-launch',
        'approve-plan', 'request-plan-changes', 'discard-plan')) NOT VALID;
ALTER TABLE intents VALIDATE CONSTRAINT intents_verb_check;

-- +goose Down
SET lock_timeout = '5s';
DELETE FROM intents WHERE verb IN ('approve-plan', 'request-plan-changes', 'discard-plan');
ALTER TABLE intents DROP CONSTRAINT intents_verb_check;
ALTER TABLE intents ADD CONSTRAINT intents_verb_check
    CHECK (verb IN ('launch', 'kill', 're-run', 'retry-push', 'remove-worktree', 'cancel',
        'refresh', 'abort', 'follow-up', 'import', 'track', 'edit_ticket', 'raise',
        'adopt-head', 'refresh-repo', 'take-over', 'hand-back', 'pause-launch', 'resume-launch')) NOT VALID;
ALTER TABLE intents VALIDATE CONSTRAINT intents_verb_check;
