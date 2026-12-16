package store_test

import (
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/db/cctest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/reconciletest"
	storepkg "github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
)

func TestStore_PlanInput(t *testing.T) {
	t.Parallel()
	const url = derive.TicketURL("sandbox://CC-1")
	ticket := storepkg.Ticket{URL: string(url), Repo: "cc-sandbox", Branch: "cc-1"}

	newStore := func(t *testing.T) *storepkg.Store {
		t.Helper()
		st := openStore(t)
		reconciletest.Tickets(t, st, ticket)
		return st
	}
	read := func(t *testing.T, st *storepkg.Store) derive.Input {
		t.Helper()
		in, err := st.PlanInput(t.Context())
		if err != nil {
			t.Fatalf("PlanInput: %v", err)
		}
		return in
	}

	t.Run("Intents carry id, verb and payload per ticket", func(t *testing.T) {
		t.Parallel()
		st := newStore(t)
		if _, err := st.Queue(t.Context(), storepkg.VerbRequest{
			Ticket: ticket.URL, Verb: derive.VerbFollowUp, Payload: "go on", At: testNow,
		}); err != nil {
			t.Fatalf("QueueVerbIntent: %v", err)
		}
		want := map[derive.TicketURL][]derive.Intent{url: {{Ticket: url, Verb: derive.VerbFollowUp, Payload: "go on"}}}
		if diff := cmp.Diff(want, read(t, st).Intents, cmpopts.IgnoreFields(derive.Intent{}, "ID")); diff != "" {
			t.Errorf("PlanInput().Intents mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("Repos carry each repo's phase and refusal", func(t *testing.T) {
		t.Parallel()
		st := newStore(t)
		_, err := cctest.Pool(st).Exec(t.Context(), `
			INSERT INTO repos (name, remote, state, refusal_kind, refusal, tracked_at) VALUES
			('acme/cc', 'git@github.com:acme/cc.git', 'cloning', NULL, NULL, $1),
			('acme/old', 'git@github.com:acme/old.git', 'refused', 'merge_settings', 'merge commits allowed', $1)`, testNow)
		if err != nil {
			t.Fatalf("insert repos: %v", err)
		}
		want := []derive.RepoStatus{
			{Name: "acme/cc", Phase: derive.RepoCloning, RefusalKind: derive.RefusalUnknown},
			{
				Name: "acme/old", Phase: derive.RepoRefused,
				RefusalKind: derive.RefusalMergeSettings, Refusal: "merge commits allowed",
			},
		}
		if diff := cmp.Diff(want, read(t, st).Repos); diff != "" {
			t.Errorf("PlanInput().Repos mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("Restacked marks a ticket restacked since its last push", func(t *testing.T) {
		t.Parallel()
		st := newStore(t)
		appendEvents(t, st, storepkg.Event{At: testNow, TicketURL: ticket.URL, Kind: storepkg.EventRestacked})
		if diff := cmp.Diff(map[derive.TicketURL]bool{url: true}, read(t, st).Restacked); diff != "" {
			t.Errorf("PlanInput().Restacked mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("Passes carry the session of an agent run", func(t *testing.T) {
		t.Parallel()
		st := newStore(t)
		if got := read(t, st).Passes; len(got) != 0 {
			t.Fatalf("PlanInput().Passes with no runs = %v, want none", got)
		}
		_, session, err := st.InsertSessionRunSkeleton(t.Context(), storepkg.RunSkeleton{
			Ticket: ticket.URL, Kind: derive.RunKindAgent, Session: storepkg.RunSession{StartNew: true},
			Workflow: defaultRef,
		})
		if err != nil {
			t.Fatalf("InsertSessionRunSkeleton: %v", err)
		}
		runs := read(t, st).Passes[url]
		if len(runs) != 1 || runs[0].Session != session {
			t.Errorf("PlanInput().Passes[%s] = %+v, want one run in session %q", url, runs, session)
		}
	})

	t.Run("Recorded reports which transition events exist", func(t *testing.T) {
		t.Parallel()
		st := openStore(t)
		tickets := []storepkg.Ticket{
			{URL: "sandbox://CC-1", Repo: "cc-sandbox", Branch: "cc-1"},
			{URL: "sandbox://CC-2", Repo: "cc-sandbox", Branch: "cc-2"},
			{URL: "sandbox://CC-3", Repo: "cc-sandbox", Branch: "cc-3"},
			{URL: "sandbox://CC-4", Repo: "cc-sandbox", Branch: "cc-4"},
		}
		reconciletest.Tickets(t, st, tickets...)
		appendEvents(t, st,
			storepkg.Event{At: testNow, TicketURL: "sandbox://CC-1", Kind: storepkg.EventPROpened},
			storepkg.Event{At: testNow, TicketURL: "sandbox://CC-1", Kind: storepkg.EventPROpened},
			storepkg.Event{At: testNow, TicketURL: "sandbox://CC-1", Kind: storepkg.EventPRMerged},
			storepkg.Event{At: testNow, TicketURL: "sandbox://CC-2", Kind: storepkg.EventParked},
			storepkg.Event{At: testNow, TicketURL: "sandbox://CC-3", Kind: storepkg.EventRestacked},
			storepkg.Event{At: testNow, TicketURL: "sandbox://CC-4", Kind: storepkg.EventStageEntered, Detail: "ready"},
			storepkg.Event{
				At: testNow.Add(time.Hour), TicketURL: "sandbox://CC-4",
				Kind: storepkg.EventStageEntered, Detail: "working",
			},
		)
		want := map[derive.TicketURL]derive.Recorded{
			"sandbox://CC-1": {Opened: true, Merged: true},
			"sandbox://CC-2": {Parked: true},
			"sandbox://CC-3": {},
			"sandbox://CC-4": {Stage: derive.StageWorking, StageSince: option.Some(testNow.Add(time.Hour))},
		}
		equalTimes := cmp.Comparer(func(a, b option.Option[time.Time]) bool {
			return a.IsSome() == b.IsSome() && (a.IsNone() || a.Unwrap().Equal(b.Unwrap()))
		})
		if diff := cmp.Diff(want, read(t, st).Recorded, equalTimes); diff != "" {
			t.Errorf("PlanInput().Recorded mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("LastVerdicts carry the saved verdict per ticket", func(t *testing.T) {
		t.Parallel()
		st := newStore(t)
		if err := st.SaveLastVerdicts(t.Context(), map[string]string{ticket.URL: "review_me"}); err != nil {
			t.Fatalf("SaveLastVerdicts: %v", err)
		}
		if diff := cmp.Diff(map[derive.TicketURL]string{url: "review_me"}, read(t, st).LastVerdicts); diff != "" {
			t.Errorf("PlanInput().LastVerdicts mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("Refreshes record an attempt and parse a conflict's tips", func(t *testing.T) {
		t.Parallel()
		st := newStore(t)
		appendEvents(t, st, storepkg.Event{
			At: testNow, TicketURL: ticket.URL, Kind: storepkg.EventRefreshConflicted,
			Detail: "branchtip basetip CONFLICT in a.go",
		})
		want := map[derive.TicketURL]derive.RefreshFact{url: {
			Tried:    true,
			Conflict: option.Some(derive.ConflictAt{BranchTip: "branchtip", BaseTip: "basetip"}),
		}}
		allow := cmp.AllowUnexported(option.Option[derive.ConflictAt]{})
		if diff := cmp.Diff(want, read(t, st).Refreshes, allow); diff != "" {
			t.Errorf("PlanInput().Refreshes mismatch (-want +got):\n%s", diff)
		}
	})
}
