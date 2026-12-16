package web_test

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/db/cctest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/workflow"
	storepkg "github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/web/view"
)

func seedProposedPlan(t *testing.T, store *storepkg.Store) {
	t.Helper()
	ctx := t.Context()
	pool := cctest.Pool(store)
	const seedWorkflow = `INSERT INTO workflows (name, revision) VALUES ('w', 1)
		ON CONFLICT (name) DO NOTHING`
	if _, err := pool.Exec(ctx, seedWorkflow); err != nil {
		t.Fatalf("seed workflow: %v", err)
	}
	const seedRevision = `INSERT INTO workflow_revisions (workflow, revision, hash, source, created_at)
		VALUES ('w', 1, 'h', 's', now())`
	if _, err := pool.Exec(ctx, seedRevision); err != nil {
		t.Fatalf("seed workflow revision: %v", err)
	}
	id, _, err := store.InsertPlan(ctx, storepkg.NewPlan{
		Feature: "project:x", SpecRef: "spec.md", Spec: "do x", Workflow: "w", WorkflowRevision: 1, At: testNow,
	})
	if err != nil {
		t.Fatalf("InsertPlan: %v", err)
	}
	file := workflow.PlanFile{Tickets: []workflow.PlannedTicket{
		{Key: "a", Repo: "acme/alpha", Title: "A", Body: "first", BlockedBy: []string{}},
		{Key: "b", Repo: "acme/alpha", Title: "B", Body: "second", BlockedBy: []string{"a"}},
	}}
	if err := store.ProposePlan(ctx, id, file); err != nil {
		t.Fatalf("ProposePlan: %v", err)
	}
}

func TestPlanPage(t *testing.T) {
	t.Parallel()

	t.Run("serves the proposed plan with its graph and verbs", func(t *testing.T) {
		t.Parallel()
		store := openStore(t)
		seedProposedPlan(t, store)

		page := apiGet[view.PlanPage](t, newServer(store, testNow), "/api/plans/"+url.PathEscape("project:x"))

		if page.State != "proposed" || page.Version != 1 || len(page.Tickets) != 2 {
			t.Errorf("plan page = %+v, want version 1 proposed with two tickets", page)
		}
		if diff := cmp.Diff([][2]string{{"a", "b"}}, page.Graph.Edges); diff != "" {
			t.Errorf("graph edges mismatch (-want +got):\n%s", diff)
		}
		wantVerbs := []string{"approve-plan", "request-plan-changes", "discard-plan"}
		if diff := cmp.Diff(wantVerbs, page.Verbs); diff != "" {
			t.Errorf("verbs mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("answers 404 for a feature without a plan", func(t *testing.T) {
		t.Parallel()
		result := do(t, newServer(openStore(t), testNow), http.MethodGet, "/api/plans/project:none", req{})
		if result.Code != http.StatusNotFound {
			t.Errorf("GET plan page = %d, want 404", result.Code)
		}
	})
}

func TestPlanVerbs(t *testing.T) {
	t.Parallel()
	planPath := "/api/plans/" + url.PathEscape("project:x")

	t.Run("request changes queues the note as the payload", func(t *testing.T) {
		t.Parallel()
		store := openStore(t)
		seedProposedPlan(t, store)

		result := do(t, newServer(store, testNow), http.MethodPost, planPath+"/request-changes",
			req{Form: url.Values{"note": {"split b"}}})

		pending, err := store.PendingIntents(t.Context(), "request-plan-changes")
		if err != nil || len(pending) != 1 || pending[0].Payload != "split b" || pending[0].Ticket != "project:x" {
			t.Errorf("pending intents = %+v, %v, want one carrying the note", pending, err)
		}
		if result.Code != http.StatusSeeOther {
			t.Errorf("POST request-changes = %d, want 303", result.Code)
		}
	})

	t.Run("request changes without a note is refused", func(t *testing.T) {
		t.Parallel()
		store := openStore(t)
		seedProposedPlan(t, store)

		result := do(t, newServer(store, testNow), http.MethodPost, planPath+"/request-changes",
			req{Form: url.Values{"note": {" "}}})

		if result.Code != http.StatusBadRequest {
			t.Errorf("POST request-changes = %d, want 400", result.Code)
		}
	})

	t.Run("approve queues one intent", func(t *testing.T) {
		t.Parallel()
		store := openStore(t)
		seedProposedPlan(t, store)

		do(t, newServer(store, testNow), http.MethodPost, planPath+"/approve", req{Form: url.Values{}})

		pending, err := store.PendingIntents(t.Context(), "approve-plan")
		if err != nil || len(pending) != 1 {
			t.Errorf("pending approve intents = %+v, %v, want one", pending, err)
		}
	})
}
