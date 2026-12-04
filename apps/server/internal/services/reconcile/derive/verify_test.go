package derive_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
)

func TestSnapshot_Overdue(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	run := func(id derive.RunID, kind derive.RunKind, age time.Duration) derive.RunSummary {
		return derive.RunSummary{
			ID: id, Kind: kind, Pgid: option.Some(int(id)),
			ProcStartedAt: option.Some(now.Add(-age)),
		}
	}
	finished := run(5, derive.RunKindCommand, time.Hour)
	finished.Outcome = option.Some(derive.OutcomeFailed)

	tests := []struct {
		name string
		runs []derive.RunSummary
		want []derive.RunID
	}{
		{
			name: "a command run past the deadline",
			runs: []derive.RunSummary{run(1, derive.RunKindCommand, derive.CommandDeadline+time.Second)},
			want: []derive.RunID{1},
		},
		{
			name: "a command run at the deadline",
			runs: []derive.RunSummary{run(1, derive.RunKindCommand, derive.CommandDeadline)},
		},
		{name: "a finished command run", runs: []derive.RunSummary{finished}},
		{
			name: "agent, follow-up and resolve runs never expire",
			runs: []derive.RunSummary{
				run(1, derive.RunKindAgent, time.Hour),
				run(2, derive.RunKindFollowUp, time.Hour),
				run(3, derive.RunKindResolve, time.Hour),
			},
		},
		{
			name: "overdue runs come back in id order",
			runs: []derive.RunSummary{
				run(7, derive.RunKindCommand, time.Hour),
				run(3, derive.RunKindCommand, time.Hour),
				run(4, derive.RunKindCommand, time.Minute),
			},
			want: []derive.RunID{3, 7},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			in := derive.Input{Now: now, Runs: map[derive.TicketURL]derive.RunSummary{}}
			for _, r := range tt.runs {
				in.Runs[derive.TicketURL(fmt.Sprintf("sandbox://%d", r.ID))] = r
			}
			if diff := cmp.Diff(tt.want, deriveSnap(derive.Rules{}, in).Overdue()); diff != "" {
				t.Errorf("Overdue() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestSnapshot_NextDeadline(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	command := func(id derive.RunID, age time.Duration) derive.RunSummary {
		return derive.RunSummary{
			ID: id, Kind: derive.RunKindCommand, Pgid: option.Some(int(id)),
			ProcStartedAt: option.Some(now.Add(-age)),
		}
	}
	in := derive.Input{
		Now: now,
		Runs: map[derive.TicketURL]derive.RunSummary{
			"sandbox://1": command(1, time.Minute),
			"sandbox://2": command(2, 2*time.Minute),
		},
		Held: map[derive.TicketURL][]derive.Intent{
			"sandbox://3": {{HoldUntil: now.Add(time.Hour)}, {HoldUntil: now.Add(-time.Second)}},
		},
	}

	oldest := now.Add(derive.CommandDeadline - 2*time.Minute + time.Nanosecond)
	if got := deriveSnap(derive.Rules{}, in).NextDeadline(); !got.Equal(oldest) {
		t.Errorf("NextDeadline() = %v, want %v", got, oldest)
	}
	in.Runs = nil
	if got, want := deriveSnap(derive.Rules{}, in).NextDeadline(), now.Add(time.Hour); !got.Equal(want) {
		t.Errorf("NextDeadline() with only a hold = %v, want %v", got, want)
	}
	in.Held = nil
	if got := deriveSnap(derive.Rules{}, in).NextDeadline(); !got.IsZero() {
		t.Errorf("NextDeadline() with nothing pending = %v, want zero", got)
	}
}

func TestSnapshot_VerifyAfter(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	first, second := ticket("1", "cc-1-first"), ticket("2", "cc-2-second")
	pushRun := map[derive.TicketURL]derive.RunSummary{
		first.URL:  {Outcome: option.Some(derive.OutcomePush)},
		second.URL: {Outcome: option.Some(derive.OutcomePush)},
	}
	advanced := map[derive.TicketURL]derive.RefreshFact{first.URL: {Advanced: true}, second.URL: {Advanced: true}}
	obs := derive.NewObservation(now)
	obs.LocalTips[key(first.Branch)], obs.LocalTips[key(second.Branch)] = "t1", "t2"

	tests := []struct {
		name     string
		verifies map[derive.TicketURL]derive.VerifyFact
		spawned  int
		want     []derive.Verify
	}{
		{
			name:    "both fit under a cap of two",
			spawned: 0,
			want:    []derive.Verify{{Ticket: first.URL, Tip: "t1"}, {Ticket: second.URL, Tip: "t2"}},
		},
		{
			name:    "a command spawned this tick takes a slot",
			spawned: 1,
			want:    []derive.Verify{{Ticket: first.URL, Tip: "t1"}},
		},
		{
			name:     "a live verify takes a slot and its ticket is not pending",
			verifies: map[derive.TicketURL]derive.VerifyFact{first.URL: {Tip: "t1", Alive: true, StartedAt: now}},
			want:     []derive.Verify{{Ticket: second.URL, Tip: "t2"}},
		},
		{
			name: "a passed verify for the tip is not pending",
			verifies: map[derive.TicketURL]derive.VerifyFact{
				first.URL: {Tip: "t1", Outcome: option.Some(derive.OutcomePassed)},
			},
			want: []derive.Verify{{Ticket: second.URL, Tip: "t2"}},
		},
		{
			name: "a verify for an older tip is pending again",
			verifies: map[derive.TicketURL]derive.VerifyFact{
				first.URL: {Tip: "old", Outcome: option.Some(derive.OutcomePassed)},
			},
			want: []derive.Verify{{Ticket: first.URL, Tip: "t1"}, {Ticket: second.URL, Tip: "t2"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			rules := derive.Rules{Verify: map[string]bool{"r": true}, MaxVerifies: 2}
			snap := deriveSnap(rules, derive.Input{
				Now: now, Tickets: []derive.Ticket{first, second}, Obs: obs, Runs: pushRun,
				Refreshes: advanced, Verifies: tt.verifies,
			})
			if diff := cmp.Diff(tt.want, snap.VerifyAfter(tt.spawned)); diff != "" {
				t.Errorf("VerifyAfter(%d) mismatch (-want +got):\n%s", tt.spawned, diff)
			}
		})
	}
}

func TestRules_Derive_VerifyState(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	tk := ticket("1", "cc-1-first")
	obs := derive.NewObservation(now)
	obs.LocalTips[key(tk.Branch)] = "t1"
	obs.Runs[tk.URL] = derive.RunObservation{Alive: true}
	pending := map[derive.TicketURL]derive.RefreshFact{tk.URL: {Advanced: true}}
	tests := []struct {
		name string
		fact derive.VerifyFact
		want derive.State
	}{
		{name: "alive", fact: derive.VerifyFact{Tip: "t1", Alive: true, StartedAt: now}, want: derive.Verifying},
		{
			name: "alive past the deadline counts as failed",
			fact: derive.VerifyFact{Tip: "t1", Alive: true, StartedAt: now.Add(-2 * derive.CommandDeadline)},
			want: derive.VerificationFailed,
		},
		{
			name: "failed",
			fact: derive.VerifyFact{Tip: "t1", Outcome: option.Some(derive.OutcomeFailed)},
			want: derive.VerificationFailed,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			snap := deriveSnap(derive.Rules{Verify: map[string]bool{"r": true}, MaxVerifies: 1}, derive.Input{
				Now: now, Tickets: []derive.Ticket{tk}, Obs: obs, Refreshes: pending,
				Runs:     map[derive.TicketURL]derive.RunSummary{tk.URL: {Outcome: option.Some(derive.OutcomePush)}},
				Verifies: map[derive.TicketURL]derive.VerifyFact{tk.URL: tt.fact},
			})
			if got := entry(t, snap, tk.URL).State; got != tt.want {
				t.Errorf("state = %s, want %s", got, tt.want)
			}
		})
	}

	t.Run("a pending verify is waiting to verify", func(t *testing.T) {
		t.Parallel()
		snap := deriveSnap(derive.Rules{Verify: map[string]bool{"r": true}, MaxVerifies: 1}, derive.Input{
			Now: now, Tickets: []derive.Ticket{tk}, Obs: obs, Refreshes: pending,
			Runs: map[derive.TicketURL]derive.RunSummary{tk.URL: {Outcome: option.Some(derive.OutcomePush)}},
		})
		if got := entry(t, snap, tk.URL).State; got != derive.WaitingToVerify {
			t.Errorf("state = %s, want %s", got, derive.WaitingToVerify)
		}
	})
}
