package reconcile_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/internal/config"
	"github.com/O-Marsters-1997/command-center/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/internal/verdict"
)

func TestWorkflows(t *testing.T) {
	t.Parallel()

	got := reconcile.Workflows(config.Workflows())
	if len(got) != len(config.Workflows()) {
		t.Fatalf("Workflows() has %d entries, want %d", len(got), len(config.Workflows()))
	}
	for name, w := range got {
		hashed := w
		hashed.Hash = ""
		b, err := json.Marshal(hashed)
		if err != nil {
			t.Fatalf("marshal %s: %v", name, err)
		}
		sum := sha256.Sum256(b)
		if want := hex.EncodeToString(sum[:]); w.Hash != want {
			t.Errorf("Workflows()[%s].Hash = %s, want the hash of its own steps %s", name, w.Hash, want)
		}
	}
	v1 := got["v1"]
	if len(v1.Steps) != 7 || v1.MaxFixRounds != 2 || v1.Steps[1].Prompt == "" || !v1.Steps[0].Command {
		t.Errorf("Workflows()[v1] = %+v, want the seven shipped steps", v1)
	}
}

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
