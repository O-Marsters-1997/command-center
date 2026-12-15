package reconcile_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/verdict"
)


func TestSettings(t *testing.T) {
	t.Parallel()

	in := config.RepoSettings{
		Tracker: "linear", Stacking: true, Deny: []string{"go.mod"}, Raise: config.RaiseManual,
		Checks:   verdict.Predicate{Success: "CI"},
		Insights: config.InsightsSettings{Stages: []string{"tdd"}, RollupChecks: []string{"gate"}},
	}
	want := derive.RepoSettings{
		Tracker: "linear", Stacking: true, Deny: []string{"go.mod"}, Raise: derive.RaiseManual,
		Checks:   verdict.Predicate{Success: "CI"},
		Insights: derive.InsightsSettings{Stages: []string{"tdd"}, RollupChecks: []string{"gate"}},
	}
	if diff := cmp.Diff(want, reconcile.Settings(in)); diff != "" {
		t.Errorf("Settings() mismatch (-want +got):\n%s", diff)
	}
}
