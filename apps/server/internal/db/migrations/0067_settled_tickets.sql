-- +goose Up
SET lock_timeout = '5s';
CREATE TABLE settled_tickets (
    ticket_url      text PRIMARY KEY REFERENCES tickets(url) ON DELETE CASCADE,
    outcome         text NOT NULL
        CONSTRAINT settled_tickets_outcome_check CHECK (outcome IN ('merged', 'closed')),
    settled_at      timestamptz NOT NULL,
    pr_number       integer,
    launch_to_merge interval,
    pushes_to_green integer,
    runs            integer NOT NULL,
    cost_usd        numeric(12, 4) NOT NULL,
    logs_pruned_at  timestamptz
);
CREATE INDEX settled_tickets_settled_at_idx ON settled_tickets (settled_at DESC);
CREATE INDEX settled_tickets_logs_due_idx ON settled_tickets (settled_at) WHERE logs_pruned_at IS NULL;

-- +goose Down
SET lock_timeout = '5s';
DROP TABLE settled_tickets;
