package derive_test

import (
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/workflow"
)

func TestSnapshot_Preview(t *testing.T) {
	t.Parallel()

	type wantRow struct {
		label derive.PreviewLabel
		base  string
	}

	first := ticket("1", "cc-1-first")
	second := ticket("2", "cc-2-second", first.URL)
	third := ticket("3", "cc-3-third", "sandbox://CC-9")
	tickets := []derive.Ticket{first, second, third, ticket("9", "cc-9-ninth")}

	tests := []struct {
		name      string
		rules     derive.Rules
		in        derive.Input
		selection []derive.TicketURL
		want      map[derive.TicketURL]wantRow
	}{
		{
			name:      "a root starts now and a blocker in the slice starts on unlock, both off main",
			in:        derive.Input{Tickets: tickets},
			selection: []derive.TicketURL{first.URL, second.URL},
			want: map[derive.TicketURL]wantRow{
				first.URL:  {derive.Now, "main"},
				second.URL: {derive.OnUnlock, "main"},
			},
		},
		{
			name:      "a blocker outside the slice is refused",
			in:        derive.Input{Tickets: tickets},
			selection: []derive.TicketURL{third.URL},
			want:      map[derive.TicketURL]wantRow{third.URL: {derive.Refused, "main"}},
		},
		{
			name:      "stacking cuts an on-unlock row from its blocker's branch",
			rules:     derive.Rules{Stacking: map[string]bool{"r": true}},
			in:        derive.Input{Tickets: tickets},
			selection: []derive.TicketURL{first.URL, second.URL},
			want: map[derive.TicketURL]wantRow{
				first.URL:  {derive.Now, "main"},
				second.URL: {derive.OnUnlock, first.Branch},
			},
		},
		{
			name: "an already authorised ticket is refused",
			in: derive.Input{
				Tickets:     tickets,
				Memberships: map[derive.TicketURL]derive.LaunchMembership{first.URL: {LaunchID: 7}},
			},
			selection: []derive.TicketURL{first.URL},
			want:      map[derive.TicketURL]wantRow{first.URL: {derive.Refused, "main"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			rows, err := deriveSnap(tt.rules, tt.in).Preview(tt.selection, "")
			if err != nil {
				t.Fatalf("Preview(%v) error = %v", tt.selection, err)
			}
			got := map[derive.TicketURL]wantRow{}
			for _, row := range rows {
				got[row.Ticket.URL] = wantRow{label: row.Label, base: row.Base}
				if row.Prompt != workflow.Compose(row.Ticket) || row.PromptHash != workflow.Hash(row.Prompt) {
					t.Errorf("Preview(%v) row %s prompt and hash do not follow Compose", tt.selection, row.Ticket.URL)
				}
			}
			if diff := cmp.Diff(tt.want, got, cmp.AllowUnexported(wantRow{})); diff != "" {
				t.Errorf("Preview(%v) mismatch (-want +got):\n%s", tt.selection, diff)
			}
		})
	}

	t.Run("an unknown ticket", func(t *testing.T) {
		t.Parallel()
		snap := deriveSnap(derive.Rules{}, derive.Input{Tickets: []derive.Ticket{ticket("1", "cc-1-first")}})
		rows, err := snap.Preview([]derive.TicketURL{"sandbox://CC-404"}, "")
		if !errors.Is(err, derive.ErrUnknownTicket) || rows != nil {
			t.Errorf("Preview(sandbox://CC-404) = %v, %v, want nil, ErrUnknownTicket", rows, err)
		}
	})

	t.Run("a stacked row carries its base ticket's run", func(t *testing.T) {
		t.Parallel()
		first := ticket("1", "cc-1-first")
		second := ticket("2", "cc-2-second", first.URL)
		snap := deriveSnap(derive.Rules{Stacking: map[string]bool{"r": true}}, derive.Input{
			Tickets: []derive.Ticket{first, second},
			Runs:    map[derive.TicketURL]derive.RunSummary{first.URL: {ID: 1}},
		})

		rows, err := snap.Preview([]derive.TicketURL{second.URL}, "")
		if err != nil {
			t.Fatalf("Preview(%s) error = %v", second.URL, err)
		}
		if base, _ := snap.Entry(first.URL); rows[0].BaseRun.IsNone() || base.Run.IsNone() {
			t.Errorf("Preview(%s).BaseRun = %v, want the base ticket's run %v", second.URL, rows[0].BaseRun, base.Run)
		}

		rows, err = snap.Preview([]derive.TicketURL{first.URL}, "")
		if err != nil {
			t.Fatalf("Preview(%s) error = %v", first.URL, err)
		}
		if rows[0].BaseRun.IsSome() {
			t.Errorf("Preview(%s).BaseRun = %v, want None for a main-based row", first.URL, rows[0].BaseRun)
		}
	})
}
