package derive_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/verdict"
)

func TestRulesFor(t *testing.T) {
	t.Parallel()

	obs := derive.Observation{
		Settings: map[string]derive.RepoSettings{
			"a": {
				Stacking: true, Deny: []string{".github/**"}, CompatCheck: "compat", MergifySHA: "sha256:1",
				Checks: verdict.Predicate{Success: "CI"}, VerifyCommand: []string{"just", "test"},
				Raise: derive.RaiseManual,
			},
			"b": {},
		},
		SettingsErrors: map[string]string{"c": "line 2: unknown key"},
	}

	got := derive.RulesFor(derive.Daemon{MaxAgents: 3, SpendLimit5h: 80}, obs)

	want := derive.Rules{
		Stacking:    map[string]bool{"a": true, "b": false, "c": false},
		Checks:      map[string]verdict.Predicate{"a": {Success: "CI"}, "b": {}, "c": {}},
		MergifySHA:  map[string]string{"a": "sha256:1", "b": "", "c": ""},
		CompatCheck: map[string]string{"a": "compat", "b": "", "c": ""},
		Verify:      map[string]bool{"a": true, "b": false, "c": false},
		Raise: map[string]derive.RaiseMode{
			"a": derive.RaiseManual, "b": derive.RaiseAuto, "c": derive.RaiseAuto,
		},
		MaxAgents:    3,
		SpendLimit5h: 80,
	}
	if diff := cmp.Diff(want, got, cmpopts.EquateEmpty()); diff != "" {
		t.Errorf("RulesFor(daemon, obs) mismatch (-want +got):\n%s", diff)
	}
}
