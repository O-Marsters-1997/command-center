package derive_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
)

func TestAvailabilities(t *testing.T) {
	t.Parallel()

	tk := ticket("1", "cc-1-first")
	tests := []struct {
		name string
		obs  derive.Observation
		runs map[derive.TicketURL]derive.RunSummary
		verb derive.Verb
		want derive.Availability
	}{
		{
			name: "raise is unavailable when the PR already exists",
			obs:  derive.Observation{PRs: map[derive.BranchRef]derive.PR{key(tk.Branch): {Number: 212, State: derive.Open}}},
			verb: derive.VerbRaise,
			want: derive.Availability{Verb: derive.VerbRaise, Why: "PR #212 exists"},
		},
		{
			name: "kill on a live run carries the pgid and worktree",
			obs: derive.Observation{
				Runs:      map[derive.TicketURL]derive.RunObservation{tk.URL: {Alive: true}},
				Worktrees: map[derive.BranchRef]string{key(tk.Branch): "/repos/cc-1"},
			},
			runs: map[derive.TicketURL]derive.RunSummary{tk.URL: {ID: 1, Pgid: option.Some(4242)}},
			verb: derive.VerbKill,
			want: derive.Availability{
				Verb: derive.VerbKill, Available: true,
				Risk: []derive.RiskItem{{Label: "pgid", Value: "4242"}, {Label: "worktree", Value: "/repos/cc-1"}},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			snap := deriveSnap(derive.Rules{}, derive.Input{Tickets: []derive.Ticket{tk}, Obs: tt.obs, Runs: tt.runs})
			var got derive.Availability
			for _, a := range derive.Availabilities(tk, snap) {
				if a.Verb == tt.verb {
					got = a
				}
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("Availabilities() %s mismatch (-want +got):\n%s", tt.verb, diff)
			}
		})
	}
}
