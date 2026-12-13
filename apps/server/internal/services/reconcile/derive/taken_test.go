package derive_test

import (
	"slices"
	"testing"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
)

func TestRules_DeriveTaken(t *testing.T) {
	t.Parallel()

	tk := ticket("1", "cc-1-first")
	failed := option.Some(derive.RunSummary{Outcome: option.Some(derive.OutcomeFailed)})
	tests := []struct {
		name          string
		taken         bool
		worktree      bool
		run           option.Option[derive.RunSummary]
		wantAttention derive.Attention
		wantOffered   []derive.Verb
		wantRefused   []derive.Verb
		wantLaunch    bool
	}{
		{
			name: "a worktree ticket offers take-over", worktree: true, run: failed,
			wantAttention: derive.AttentionStuck,
			wantOffered:   []derive.Verb{derive.VerbTakeOver, derive.VerbReRun},
			wantRefused:   []derive.Verb{derive.VerbHandBack},
		},
		{
			name: "no worktree offers no take-over", run: failed,
			wantAttention: derive.AttentionStuck,
			wantRefused:   []derive.Verb{derive.VerbTakeOver, derive.VerbHandBack},
		},
		{
			name: "a taken failed ticket is with you and offers only hand-back", taken: true, worktree: true, run: failed,
			wantAttention: derive.AttentionWithYou,
			wantOffered:   []derive.Verb{derive.VerbHandBack},
			wantRefused:   []derive.Verb{derive.VerbTakeOver, derive.VerbReRun, derive.VerbFollowUp},
		},
		{
			name: "a taken ready ticket is not launched", taken: true, worktree: true,
			wantAttention: derive.AttentionWithYou,
			wantOffered:   []derive.Verb{derive.VerbHandBack},
			wantRefused:   []derive.Verb{derive.VerbLaunch},
		},
		{
			name: "an untaken ready ticket is launched", worktree: true,
			wantAttention: derive.AttentionNone, wantLaunch: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			obs := derive.NewObservation(time.Time{})
			if tt.worktree {
				obs.Worktrees[tk.Ref()] = "/wt/first"
			}
			in := derive.Input{
				Tickets: []derive.Ticket{tk}, Obs: obs,
				Memberships: map[derive.TicketURL]derive.LaunchMembership{tk.URL: authorised(tk)},
			}
			if run, ok := tt.run.Get(); ok {
				in.Runs = map[derive.TicketURL]derive.RunSummary{tk.URL: run}
			}
			if tt.taken {
				in.Taken = map[derive.TicketURL]time.Time{tk.URL: time.Unix(1000, 0)}
			}
			in.Intents = map[derive.TicketURL][]derive.Intent{tk.URL: {{ID: 1, Ticket: tk.URL, Verb: derive.VerbReRun}}}
			snap := deriveSnap(derive.Rules{MaxAgents: 2}, in)
			e := entry(t, snap, tk.URL)
			if e.Attention != tt.wantAttention || e.Taken != tt.taken {
				t.Errorf("Attention, Taken = %q, %v; want %q, %v", e.Attention, e.Taken, tt.wantAttention, tt.taken)
			}
			for _, verb := range tt.wantOffered {
				if !snap.Offers(tk.URL, verb) {
					t.Errorf("Offers(%s) = false, want true", verb)
				}
			}
			for _, verb := range tt.wantRefused {
				if snap.Offers(tk.URL, verb) {
					t.Errorf("Offers(%s) = true, want false", verb)
				}
			}
			if got := len(snap.Intents(derive.VerbReRun)) == 0; got != tt.taken {
				t.Errorf("re-run intent hidden = %v, want %v", got, tt.taken)
			}
			if got := slices.Contains(snap.LaunchAfter(nil), tk.URL); got != tt.wantLaunch {
				t.Errorf("launched = %v, want %v", got, tt.wantLaunch)
			}
		})
	}
}
