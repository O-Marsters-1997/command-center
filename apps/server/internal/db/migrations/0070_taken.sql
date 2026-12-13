-- +goose Up
SET lock_timeout = '5s';
ALTER TABLE tickets ADD COLUMN taken_at timestamptz;
ALTER TABLE intents DROP CONSTRAINT intents_verb_check;
ALTER TABLE intents ADD CONSTRAINT intents_verb_check
    CHECK (verb IN ('launch', 'kill', 're-run', 'retry-push', 'remove-worktree', 'cancel',
        'refresh', 'abort', 'resolve', 'follow-up', 'import', 'track', 'edit_ticket', 'raise',
        'adopt-head', 'refresh-repo', 'take-over', 'hand-back')) NOT VALID;
ALTER TABLE intents VALIDATE CONSTRAINT intents_verb_check;

-- +goose Down
SET lock_timeout = '5s';
DELETE FROM intents WHERE verb IN ('take-over', 'hand-back');
ALTER TABLE intents DROP CONSTRAINT intents_verb_check;
ALTER TABLE intents ADD CONSTRAINT intents_verb_check
    CHECK (verb IN ('launch', 'kill', 're-run', 'retry-push', 'remove-worktree', 'cancel',
        'refresh', 'abort', 'resolve', 'follow-up', 'import', 'track', 'edit_ticket', 'raise',
        'adopt-head', 'refresh-repo')) NOT VALID;
ALTER TABLE tickets DROP COLUMN taken_at;
