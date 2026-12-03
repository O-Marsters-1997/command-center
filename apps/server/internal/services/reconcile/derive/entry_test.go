package derive_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/workflow"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/verdict"
)

func TestEntry_RedChecks(t *testing.T) {
	t.Parallel()

	checks := map[string]derive.CheckState{
		"lint": {DetailsURL: "https://ci/lint"},
		"test": {DetailsURL: "https://ci/test"},
	}
	failing := derive.Entry{Run: option.Some(derive.RunFact{
		Verdict: option.Some(verdict.Result{Kind: verdict.CIFailed, RedLeaves: []string{"test", "lint"}}),
	})}

	tests := []struct {
		name  string
		entry derive.Entry
		want  []workflow.RedCheck
	}{
		{name: "no run", entry: derive.Entry{}},
		{name: "run without a verdict", entry: derive.Entry{Run: option.Some(derive.RunFact{})}},
		{name: "red leaves by name with their URLs", entry: failing, want: []workflow.RedCheck{
			{Name: "lint", DetailsURL: "https://ci/lint"},
			{Name: "test", DetailsURL: "https://ci/test"},
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if diff := cmp.Diff(tt.want, tt.entry.RedChecks(checks)); diff != "" {
				t.Errorf("RedChecks() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
