package loop_test

import (
	"context"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/runner"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/reconciletest"
	storepkg "github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
)

func TestChecksLanded(t *testing.T) {
	t.Parallel()

	t.Run("appends one event per check that lands", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()
		store := openStore(t)
		ticket := storepkg.Ticket{URL: "sandbox://CC-1", Repo: "owner/cc-sandbox", Branch: "cc-1-first"}
		if err := store.UpsertTickets(ctx, []storepkg.Ticket{ticket}); err != nil {
			t.Fatalf("UpsertTickets: %v", err)
		}

		pending := derive.CheckState{Name: "Build", Status: "IN_PROGRESS"}
		passed := derive.CheckState{Name: "Build", Status: "COMPLETED", Conclusion: "SUCCESS"}
		failed := derive.CheckState{Name: "Lint", Status: "COMPLETED", Conclusion: "FAILURE"}
		observe := func(checks ...derive.CheckState) derive.Observation {
			byName := map[string]derive.CheckState{}
			for _, c := range checks {
				byName[c.Name] = c
			}
			return derive.Observation{PRs: map[derive.BranchRef]derive.PR{
				branchRef(ticket.Repo, ticket.Branch): {Number: 41, State: derive.Open, Checks: byName},
			}}
		}

		observed := observe(pending)
		lp := newLoop(store,
			func(context.Context) (derive.Observation, error) { return observed, nil },
			fixedClock(testAt), config.Config{}, config.Workspace{},
			runner.ProcessRunner{})

		landed := func(obs derive.Observation) []string {
			t.Helper()
			observed = obs
			runOnce(t, lp)
			var details []string
			for _, e := range reconciletest.Events(t, store, "checks_landed") {
				details = append(details, e.Detail)
			}
			return details
		}

		check := func(stage string, got []string, want ...string) {
			t.Helper()
			if diff := cmp.Diff(want, got, cmpopts.EquateEmpty()); diff != "" {
				t.Errorf("checks_landed %s mismatch (-want +got):\n%s", stage, diff)
			}
		}
		check("while pending", landed(observe(pending)))
		check("after both land", landed(observe(passed, failed)), "Build passed", "Lint failed")
		check("after an unchanged tick", landed(observe(passed, failed)), "Build passed", "Lint failed")
		landed(observe(pending, failed))
		check("after a re-run lands again", landed(observe(passed, failed)), "Build passed", "Lint failed", "Build passed")
	})

	t.Run("ignores checks already terminal in the previous observation", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()
		store := openStore(t)
		ticket := storepkg.Ticket{URL: "sandbox://CC-1", Repo: "owner/cc-sandbox", Branch: "cc-1-first"}
		if err := store.UpsertTickets(ctx, []storepkg.Ticket{ticket}); err != nil {
			t.Fatalf("UpsertTickets: %v", err)
		}
		observed := derive.Observation{PRs: map[derive.BranchRef]derive.PR{
			branchRef(ticket.Repo, ticket.Branch): {Number: 41, State: derive.Open, Checks: map[string]derive.CheckState{
				"Build": {Name: "Build", Status: "COMPLETED", Conclusion: "SUCCESS"},
			}},
		}}
		if err := store.SaveObservation(ctx, observed); err != nil {
			t.Fatalf("SaveObservation: %v", err)
		}

		lp := newLoop(store,
			func(context.Context) (derive.Observation, error) { return observed, nil },
			fixedClock(testAt), config.Config{}, config.Workspace{}, runner.ProcessRunner{})
		runOnce(t, lp)

		for _, e := range reconciletest.Events(t, store, "checks_landed") {
			t.Errorf("checks_landed after a restart with an unchanged observation = %+v, want none", e)
		}
	})
}
