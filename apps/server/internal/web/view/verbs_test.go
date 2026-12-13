package view_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/viewkit"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/web/view"
)

func TestKeymap_SessionVerbKeysMatchButtons(t *testing.T) {
	t.Parallel()

	row := view.Row{Availabilities: []derive.Availability{{Verb: derive.VerbReRun}, {Verb: derive.VerbRemoveWorktree}}}
	var session []string
	for _, group := range view.Keymap {
		if group.Title != "In a session" {
			continue
		}
		for _, keyRow := range group.Rows {
			session = append(session, keyRow.Keys)
		}
	}
	for _, button := range row.VerbButtons() {
		if want := strings.ToUpper(button.Key); button.Key == "" || !slices.Contains(session, want) {
			t.Errorf("session keymap rows = %q, want one for %s key %q", session, button.Verb, want)
		}
	}
}

func TestVerbTable_KeysAvoidReservedKeys(t *testing.T) {
	t.Parallel()

	row := view.Row{}
	for _, verb := range derive.AllVerbs() {
		row.Availabilities = append(row.Availabilities, derive.Availability{Verb: verb})
	}
	for _, button := range row.VerbButtons() {
		if slices.Contains(view.ReservedKeys, button.Key) {
			t.Errorf("verb %s key %q is reserved", button.Verb, button.Key)
		}
	}
}

func TestRow_VerbButtons(t *testing.T) {
	t.Parallel()

	row := view.Row{
		URL: "sandbox://CC-1", Ref: "#1",
		Availabilities: []derive.Availability{
			{Verb: derive.VerbReRun, Available: true},
			{Verb: derive.VerbRaise, Why: "PR #212 exists"},
			{Verb: derive.VerbCancel, Why: "not offered while Running"},
			{Verb: derive.VerbKill, Available: true, Risk: []derive.RiskItem{{Label: "pgid", Value: "123"}}},
		},
		PendingVerbs: []derive.Verb{derive.VerbReRun},
	}
	want := []view.VerbButton{
		{Verb: derive.VerbReRun, Label: "re-run", Key: "r", Section: view.SectionRun, Available: true, Pending: true},
		{Verb: derive.VerbRaise, Label: "Raise PR", Key: "i", Section: view.SectionPR, Why: "PR #212 exists"},
		{Verb: derive.VerbCancel, Label: "disarm", Section: view.SectionRun, Why: "not offered while Running"},
		{
			Verb: derive.VerbKill, Label: "kill", Section: view.SectionDanger, Available: true,
			Confirm: option.Some(view.Confirm{
				Title: "kill #1?",
				Body: "kill on sandbox://CC-1 signals the process group of its live agent run, " +
					"stopping it where it is. It cannot be undone.",
				Risk:   []viewkit.Figure{{Label: "pgid", Value: "123"}},
				Action: "kill",
			}),
		},
	}
	if diff := cmp.Diff(want, row.VerbButtons(), cmp.AllowUnexported(option.Option[view.Confirm]{})); diff != "" {
		t.Errorf("VerbButtons() mismatch (-want +got):\n%s", diff)
	}
}
