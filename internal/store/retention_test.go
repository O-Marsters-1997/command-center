package store_test

import (
	"testing"
	"time"

	storepkg "github.com/O-Marsters-1997/command-center/internal/store"
	"github.com/O-Marsters-1997/command-center/internal/store/cctest"
)

func TestStore_PruneHistory(t *testing.T) {
	t.Parallel()
	dsn := cctest.DSN(t)
	store := openStoreAt(t, dsn)
	db := openRawDB(t, dsn)

	now := time.Date(2026, 10, 13, 12, 0, 0, 0, time.UTC)
	ago := func(d time.Duration) string { return "'" + now.Add(-d).Format(time.RFC3339) + "'" }
	day := 24 * time.Hour

	tickets := []storepkg.Ticket{{URL: "sandbox://CC-1", Repo: "repo", Branch: "cc-1"}}
	if err := store.UpsertTickets(t.Context(), tickets); err != nil {
		t.Fatalf("UpsertTickets: %v", err)
	}
	const (
		consumedIntent = "INSERT INTO intents (at, ticket_id, verb, consumed_at) VALUES "
		openIntent     = "INSERT INTO intents (at, ticket_id, verb) VALUES "
	)
	const (
		memorySample = "INSERT INTO memory_samples (id, sampled_at, total_bytes, used_bytes) OVERRIDING SYSTEM VALUE VALUES "
		run          = "INSERT INTO runs (ticket_id, kind, step, workflow, workflow_hash, ended_at) VALUES "
		push         = "INSERT INTO pushes (ticket_id, pushed_tip, base_branch, base_sha_at_push, pushed_at) VALUES "
	)
	for _, stmt := range []string{
		consumedIntent + "(" + ago(60*day) + ", 'sandbox://CC-1', 'launch', " + ago(31*day) + ")",
		consumedIntent + "(" + ago(60*day) + ", 'sandbox://CC-1', 'launch', " + ago(29*day) + ")",
		openIntent + "(" + ago(60*day) + ", 'sandbox://CC-1', 'launch')",

		"INSERT INTO events (at, kind) VALUES (" + ago(31*day) + ", 'tick_error')",
		"INSERT INTO events (at, kind) VALUES (" + ago(29*day) + ", 'tick_error')",
		"INSERT INTO events (at, kind) VALUES (" + ago(400*day) + ", 'pr_merged')",

		memorySample + "(1, " + ago(8*day) + ", 10, 5)",
		memorySample + "(2, " + ago(6*day) + ", 10, 5)",

		run + "('sandbox://CC-1', 'agent', 'implement', 'v0', 'h', " + ago(500*day) + ")",
		"INSERT INTO memory_processes (sample_id, run_id, pid, name, args, rss_bytes) " +
			"SELECT 1, id, 1, 'a', 'a', 1 FROM runs",
		"INSERT INTO memory_processes (sample_id, run_id, pid, name, args, rss_bytes) " +
			"SELECT 2, id, 1, 'a', 'a', 1 FROM runs",
		push + "('sandbox://CC-1', 'a', 'main', 'b', " + ago(500*day) + ")",
	} {
		mustExec(t.Context(), t, db, stmt)
	}

	if err := store.PruneHistory(t.Context(), now); err != nil {
		t.Fatalf("PruneHistory: %v", err)
	}

	tests := []struct {
		name  string
		query string
		want  int
	}{
		{"consumed intents keep the recent and the unconsumed", "SELECT count(*) FROM intents", 2},
		{"tick errors keep the recent", "SELECT count(*) FROM events WHERE kind = 'tick_error'", 1},
		{"other event kinds survive", "SELECT count(*) FROM events WHERE kind = 'pr_merged'", 1},
		{"memory samples keep the last 7 days", "SELECT count(*) FROM memory_samples", 1},
		{"memory processes follow their sample", "SELECT count(*) FROM memory_processes", 1},
		{"runs survive", "SELECT count(*) FROM runs", 1},
		{"pushes survive", "SELECT count(*) FROM pushes", 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var got int
			if err := db.QueryRow(tt.query).Scan(&got); err != nil {
				t.Fatalf("query %q: %v", tt.query, err)
			}
			if got != tt.want {
				t.Errorf("after PruneHistory, %s = %d, want %d", tt.query, got, tt.want)
			}
		})
	}
}
