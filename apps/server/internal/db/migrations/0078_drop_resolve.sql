-- +goose Up
SET lock_timeout = '5s';
UPDATE runs SET kind = 'follow_up' WHERE kind = 'resolve';
DELETE FROM intents WHERE verb = 'resolve';
ALTER TABLE runs DROP CONSTRAINT runs_kind_check;
ALTER TABLE runs ADD CONSTRAINT runs_kind_check
    CHECK (kind IN ('agent', 'follow_up', 'command', 'verify')) NOT VALID;
ALTER TABLE runs VALIDATE CONSTRAINT runs_kind_check;
ALTER TABLE intents DROP CONSTRAINT intents_verb_check;
ALTER TABLE intents ADD CONSTRAINT intents_verb_check
    CHECK (verb IN ('launch', 'kill', 're-run', 'retry-push', 'remove-worktree', 'cancel',
        'refresh', 'abort', 'follow-up', 'import', 'track', 'edit_ticket', 'raise',
        'adopt-head', 'refresh-repo', 'take-over', 'hand-back', 'pause-launch', 'resume-launch')) NOT VALID;
ALTER TABLE intents VALIDATE CONSTRAINT intents_verb_check;

-- +goose Down
SET lock_timeout = '5s';
ALTER TABLE intents DROP CONSTRAINT intents_verb_check;
ALTER TABLE intents ADD CONSTRAINT intents_verb_check
    CHECK (verb IN ('launch', 'kill', 're-run', 'retry-push', 'remove-worktree', 'cancel',
        'refresh', 'abort', 'resolve', 'follow-up', 'import', 'track', 'edit_ticket', 'raise',
        'adopt-head', 'refresh-repo', 'take-over', 'hand-back', 'pause-launch', 'resume-launch')) NOT VALID;
ALTER TABLE runs DROP CONSTRAINT runs_kind_check;
ALTER TABLE runs ADD CONSTRAINT runs_kind_check
    CHECK (kind IN ('agent', 'follow_up', 'command', 'resolve', 'verify')) NOT VALID;
ALTER TABLE runs VALIDATE CONSTRAINT runs_kind_check;
ALTER TABLE intents VALIDATE CONSTRAINT intents_verb_check;
