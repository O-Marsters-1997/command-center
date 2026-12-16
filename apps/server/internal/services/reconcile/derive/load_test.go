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
			name: "agent and follow-up runs never expire",
			runs: []derive.RunSummary{
				run(1, derive.RunKindAgent, time.Hour),
				run(2, derive.RunKindFollowUp, time.Hour),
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
