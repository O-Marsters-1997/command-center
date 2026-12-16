package derive_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
)

func TestLaunchSelection(t *testing.T) {
	t.Parallel()

	picks := []derive.LaunchPick{
		{URL: "a"},
		{URL: "b", BlockedBy: []derive.TicketURL{"a", "gone"}},
		{URL: "c", BlockedBy: []derive.TicketURL{"a", "b", "c"}, Refused: true},
	}
	want := map[derive.TicketURL]derive.Selection{
		"a": {InitiallyTicked: true, Dependents: []derive.TicketURL{"b", "c"}},
		"b": {InitiallyTicked: true, Blockers: []derive.TicketURL{"a"}, Dependents: []derive.TicketURL{"c"}},
		"c": {InitiallyTicked: false, Blockers: []derive.TicketURL{"a", "b"}},
	}
	if diff := cmp.Diff(want, derive.LaunchSelection(picks)); diff != "" {
		t.Errorf("LaunchSelection mismatch (-want +got):\n%s", diff)
	}
}
