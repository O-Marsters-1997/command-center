package derive_test

import (
	"testing"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
)

func TestProspectiveBase(t *testing.T) {
	t.Parallel()

	blocker := derive.Ticket{URL: "sandbox://CC-1", Repo: "cc-sandbox", Branch: "cc-1-first"}
	crossRepoBlocker := derive.Ticket{URL: "sandbox://PLA-9", Repo: "other-repo", Branch: "pla-9"}
	byURL := map[derive.TicketURL]derive.Ticket{blocker.URL: blocker, crossRepoBlocker.URL: crossRepoBlocker}

	tests := []struct {
		name     string
		ticket   derive.Ticket
		stacking bool
		want     string
	}{
		{
			name:     "no blockers bases on main",
			ticket:   derive.Ticket{URL: "sandbox://CC-2", Repo: "cc-sandbox"},
			stacking: true,
			want:     "main",
		},
		{
			name: "one same-repo blocker with stacking on bases on the blocker's branch",
			ticket: derive.Ticket{
				URL: "sandbox://CC-2", Repo: "cc-sandbox", BlockedBy: []derive.TicketURL{"sandbox://CC-1"},
			},
			stacking: true,
			want:     "cc-1-first",
		},
		{
			name: "one same-repo blocker with stacking off bases on main",
			ticket: derive.Ticket{
				URL: "sandbox://CC-2", Repo: "cc-sandbox", BlockedBy: []derive.TicketURL{"sandbox://CC-1"},
			},
			stacking: false,
			want:     "main",
		},
		{
			name: "a cross-repo blocker never becomes the base",
			ticket: derive.Ticket{
				URL: "sandbox://CC-2", Repo: "cc-sandbox", BlockedBy: []derive.TicketURL{"sandbox://PLA-9"},
			},
			stacking: true,
			want:     "main",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := derive.ProspectiveBase(tt.ticket, byURL, tt.stacking)
			if got != tt.want {
				t.Errorf("ProspectiveBase(%s, stacking %t) = %q, want %q", tt.ticket.URL, tt.stacking, got, tt.want)
			}
		})
	}
}
