package derive_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
)

func TestUnlocks(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		tickets []derive.Ticket
		want    map[derive.TicketURL][]derive.TicketURL
	}{
		{
			name: "a chain",
			tickets: []derive.Ticket{
				{URL: "a"},
				{URL: "b", BlockedBy: []derive.TicketURL{"a"}},
				{URL: "c", BlockedBy: []derive.TicketURL{"b"}},
			},
			want: map[derive.TicketURL][]derive.TicketURL{"a": {"b"}, "b": {"c"}},
		},
		{
			name: "fan out keeps input order",
			tickets: []derive.Ticket{
				{URL: "a"},
				{URL: "c", BlockedBy: []derive.TicketURL{"a"}},
				{URL: "b", BlockedBy: []derive.TicketURL{"a"}},
			},
			want: map[derive.TicketURL][]derive.TicketURL{"a": {"c", "b"}},
		},
		{
			name: "fan in lists the waiter under each blocker once",
			tickets: []derive.Ticket{
				{URL: "a"},
				{URL: "b"},
				{URL: "c", BlockedBy: []derive.TicketURL{"a", "b", "a"}},
			},
			want: map[derive.TicketURL][]derive.TicketURL{"a": {"c"}, "b": {"c"}},
		},
		{
			name:    "an untracked blocker still lists its waiter",
			tickets: []derive.Ticket{{URL: "b", BlockedBy: []derive.TicketURL{"gone"}}},
			want:    map[derive.TicketURL][]derive.TicketURL{"gone": {"b"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if diff := cmp.Diff(tt.want, derive.Unlocks(tt.tickets)); diff != "" {
				t.Errorf("Unlocks(%v) mismatch (-want +got):\n%s", tt.tickets, diff)
			}
		})
	}
}
