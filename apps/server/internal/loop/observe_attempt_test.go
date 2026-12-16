package loop_test

import (
	"path/filepath"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/gh"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/gh/ghtest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/reconciletest"
)

const (
	lintRun   = "https://github.com/o/r/actions/runs/11/job/1"
	passedRun = "https://github.com/o/r/actions/runs/12/job/3"
)

func failedCheck(url string) gh.CheckState {
	return gh.CheckState{Status: "COMPLETED", Conclusion: "FAILURE", DetailsURL: url}
}

func TestObserve_Attempt(t *testing.T) {
	t.Parallel()

	t.Run("reads Attempt only for failed checks that name an Actions run", func(t *testing.T) {
		t.Parallel()
		root, _ := repoWithOrigin(t)
		cfg, _ := testConfigAndWorkspace(t, root, 1, []string{"true"})
		st := openStore(t)
		trackRepo(t, st, "repo", filepath.Join(root, "remote.git"))
		reconciletest.Tickets(t, st, sandboxTicket("1"))
		forge := &ghtest.Forge{}
		forge.Seed(ghtest.Seed{PRs: []gh.PR{{
			Number: 1, HeadRef: "cc-1", State: gh.Open, Checks: map[string]gh.CheckState{
				"Lint":   failedCheck(lintRun),
				"Test":   {Status: "COMPLETED", Conclusion: "SUCCESS", DetailsURL: passedRun},
				"Status": failedCheck("https://example.com/status/1"),
			},
		}}})

		obs, err := observer(st, forge, cfg)(t.Context())
		if err != nil {
			t.Fatalf("observe() error = %v", err)
		}
		got := map[string]int{}
		for name, c := range obs.PRs[branchRef("repo", "cc-1")].Checks {
			got[name] = c.Attempt
		}
		if diff := cmp.Diff(map[string]int{"Lint": 1, "Test": 0, "Status": 0}, got); diff != "" {
			t.Errorf("check attempts mismatch (-want +got):\n%s", diff)
		}
		if n := len(forge.Calls("Attempt")); n != 1 {
			t.Errorf("Attempt calls = %d, want 1", n)
		}
	})
}
