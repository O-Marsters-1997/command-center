package web_test

import (
	"encoding/json"
	"net/http"
	"slices"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/reconciletest"
	storepkg "github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/web/view"
)

func TestInboxPage(t *testing.T) {
	t.Parallel()
	st := track(t, openStore(t), named("repo")...)
	reconciletest.Tickets(t, st,
		storepkg.Ticket{URL: "sandbox://CC-1", Repo: "repo", Branch: "one"},
		storepkg.Ticket{URL: "sandbox://CC-2", Repo: "repo", Branch: "two"},
	)
	reconciletest.Run(t, st, reconciletest.RunOpts{
		TicketURL: "sandbox://CC-1", Kind: "agent", PromptHash: "hash-1", Pgid: 111,
		StartedAt: testNow, EndedAt: testNow, LogPath: "/state/runs/1.jsonl",
		Outcome: option.Some(derive.OutcomeFailed), ExitCode: option.Some(1),
	})
	reconciletest.Run(t, st, reconciletest.RunOpts{
		TicketURL: "sandbox://CC-2", Kind: "agent", PromptHash: "hash-2",
		Pgid: 222, StartedAt: testNow, LogPath: "/state/runs/2.jsonl",
	})
	if err := st.SaveObservation(t.Context(), derive.Observation{
		ObservedAt: testNow,
		Runs:       map[derive.TicketURL]derive.RunObservation{"sandbox://CC-2": {Alive: true}},
	}); err != nil {
		t.Fatalf("SaveObservation: %v", err)
	}

	rec := do(t, newServer(st, testNow), http.MethodGet, "/api/inbox", req{})
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/inbox = %d, want 200: %s", rec.Code, rec.Body)
	}
	var inbox struct {
		Seq    uint64           `json:"seq"`
		Counts view.InboxCounts `json:"counts"`
		Rows   []struct {
			URL       string           `json:"url"`
			Attention string           `json:"attention"`
			Primary   string           `json:"primary"`
			Verbs     []view.InboxVerb `json:"verbs"`
		} `json:"rows"`
	}
	if err := json.Unmarshal([]byte(rec.Body), &inbox); err != nil {
		t.Fatalf("decode inbox: %v", err)
	}

	if len(inbox.Rows) != 1 ||
		inbox.Rows[0].URL != "sandbox://CC-1" ||
		inbox.Rows[0].Attention != string(derive.AttentionStuck) {
		t.Fatalf("rows = %+v, want only CC-1, stuck", inbox.Rows)
	}
	wantVerbs := []view.InboxVerb{
		{Verb: derive.VerbReRun, Label: "re-run", Key: "r"},
		{Verb: derive.VerbFollowUp, Label: "Reply", Key: "n", NeedsNote: true},
	}
	if got := inbox.Rows[0]; got.Primary != string(derive.VerbReRun) || !slices.Equal(got.Verbs, wantVerbs) {
		t.Errorf("primary %q verbs %+v, want re-run and %+v", got.Primary, got.Verbs, wantVerbs)
	}
	if inbox.Counts.NeedYou != 1 || inbox.Counts.Escalate != 1 || inbox.Counts.WithYou != 0 {
		t.Errorf("counts = %+v, want need_you 1, escalate 1, with_you 0", inbox.Counts)
	}
	if inbox.Counts.Running != 1 {
		t.Errorf("running = %d, want 1", inbox.Counts.Running)
	}
	if inbox.Seq == 0 {
		t.Error("seq = 0, want the published frame's seq")
	}
}

func TestInboxPage_AskedRowCarriesItsQuestion(t *testing.T) {
	t.Parallel()
	st := track(t, openStore(t), named("repo")...)
	reconciletest.Tickets(t, st, storepkg.Ticket{URL: "sandbox://CC-1", Repo: "repo", Branch: "one"})
	runID := reconciletest.Run(t, st, reconciletest.RunOpts{
		TicketURL: "sandbox://CC-1", Kind: "agent", PromptHash: "hash-1", Pgid: 111,
		StartedAt: testNow, EndedAt: testNow, LogPath: "/state/runs/1.jsonl",
		Outcome: option.Some(derive.OutcomeAsked),
	})
	raw := `{"text":"Which database?\nPostgres or SQLite.",` +
		`"items":[{"q":"Which?","options":[{"label":"Postgres","rec":true}]}]}`
	if err := st.RecordQuestion(t.Context(), derive.RunID(runID), raw); err != nil {
		t.Fatalf("RecordQuestion: %v", err)
	}

	rec := do(t, newServer(st, testNow), http.MethodGet, "/api/inbox", req{})
	var inbox struct {
		Rows []struct {
			Reason   string           `json:"reason"`
			Question *derive.Question `json:"question"`
		} `json:"rows"`
	}
	if err := json.Unmarshal([]byte(rec.Body), &inbox); err != nil {
		t.Fatalf("decode inbox: %v", err)
	}
	if len(inbox.Rows) != 1 || inbox.Rows[0].Question == nil {
		t.Fatalf("rows = %+v, want one row with a question", inbox.Rows)
	}
	row := inbox.Rows[0]
	if row.Reason != "Which database?" {
		t.Errorf("reason = %q, want %q", row.Reason, "Which database?")
	}
	if got := row.Question.Items[0].Options[0]; got.Label != "Postgres" || !got.Rec {
		t.Errorf("first option = %+v, want recommended Postgres", got)
	}
}

func TestClientTicket(t *testing.T) {
	t.Parallel()
	st := track(t, openStore(t), named("repo")...)
	reconciletest.Tickets(t, st, storepkg.Ticket{URL: "sandbox://CC-1", Repo: "repo", Branch: "one"})
	srv := newServer(st, testNow)

	byHandle := do(t, srv, http.MethodGet, "/api/ticket?ref=repo%23CC-1", req{})
	byURL := do(t, srv, http.MethodGet, "/api/ticket?ref=sandbox://CC-1", req{})
	if byHandle.Code != http.StatusOK || byURL.Code != http.StatusOK {
		t.Fatalf("by handle = %d %s, by url = %d %s; want 200", byHandle.Code, byHandle.Body, byURL.Code, byURL.Body)
	}
	var got, other map[string]any
	if err := json.Unmarshal([]byte(byHandle.Body), &got); err != nil {
		t.Fatalf("decode ticket: %v", err)
	}
	if err := json.Unmarshal([]byte(byURL.Body), &other); err != nil {
		t.Fatalf("decode ticket: %v", err)
	}
	other["seq"] = got["seq"]
	if diff := cmp.Diff(got, other); diff != "" {
		t.Errorf("handle and url rows differ (-handle +url):\n%s", diff)
	}
	if got["url"] != "sandbox://CC-1" || got["attention"] != string(derive.AttentionNone) {
		t.Errorf("ticket = %v attention %v, want CC-1 without attention", got["url"], got["attention"])
	}
	if rec := do(t, srv, http.MethodGet, "/api/ticket?ref=repo%239", req{}); rec.Code != http.StatusNotFound {
		t.Errorf("unknown handle = %d, want 404", rec.Code)
	}
}
