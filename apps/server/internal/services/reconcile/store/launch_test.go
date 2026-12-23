package store_test

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/db/cctest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/workflow"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	storepkg "github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
)

func launchTickets(t *testing.T, store *storepkg.Store, urls ...string) {
	t.Helper()
	tickets := make([]storepkg.Ticket, 0, len(urls))
	for _, url := range urls {
		tickets = append(tickets, storepkg.Ticket{URL: url, Repo: "cc-sandbox", Branch: "branch-" + url})
	}
	if err := store.UpsertTickets(t.Context(), tickets); err != nil {
		t.Fatalf("UpsertTickets: %v", err)
	}
}

func queueLaunch(t *testing.T, store *storepkg.Store, req storepkg.LaunchRequest) {
	t.Helper()
	if err := store.QueueLaunch(t.Context(), req); err != nil {
		t.Fatalf("QueueLaunchIntent(%s): %v", req.Ticket, err)
	}
}

func applyLaunches(t *testing.T, store *storepkg.Store, at time.Time) {
	t.Helper()
	if err := store.ApplyLaunches(t.Context(), at); err != nil {
		t.Fatalf("ApplyLaunchIntents: %v", err)
	}
}

func readEvents(t *testing.T, store *storepkg.Store) []storepkg.Event {
	t.Helper()
	events, err := store.Events(t.Context())
	if err != nil {
		t.Fatalf("Events: %v", err)
	}
	return events
}

func readMemberships(t *testing.T, store *storepkg.Store) map[derive.TicketURL]derive.LaunchTicket {
	t.Helper()
	in, err := store.PlanInput(t.Context())
	if err != nil {
		t.Fatalf("PlanInput: %v", err)
	}
	return in.Memberships
}

func launchMemberHashes(t *testing.T, dsn string) map[string]string {
	t.Helper()
	rows, err := openRawDB(t, dsn).Query(`SELECT ticket_id, prompt_hash FROM launch_tickets`)
	if err != nil {
		t.Fatalf("query launch_members: %v", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			t.Errorf("close launch_members rows: %v", err)
		}
	}()
	hashes := map[string]string{}
	for rows.Next() {
		var ticketID, hash string
		if err := rows.Scan(&ticketID, &hash); err != nil {
			t.Fatalf("scan launch_members row: %v", err)
		}
		hashes[ticketID] = hash
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate launch_members: %v", err)
	}
	return hashes
}

func publishRevision(t *testing.T, dsn, name string, revision int) {
	t.Helper()
	db := openRawDB(t, dsn)
	if _, err := db.Exec(`INSERT INTO workflow_revisions (workflow, revision, hash, max_fix_rounds, source, created_at)
		SELECT workflow, $2, hash || '-next', max_fix_rounds, source, created_at
		FROM workflow_revisions WHERE workflow = $1 AND revision = 1`, name, revision); err != nil {
		t.Fatalf("insert %s r%d: %v", name, revision, err)
	}
	if _, err := db.Exec(`UPDATE workflows SET revision = $2 WHERE name = $1`, name, revision); err != nil {
		t.Fatalf("publish %s r%d: %v", name, revision, err)
	}
}

func TestStore_ApplyLaunchIntents(t *testing.T) {
	t.Parallel()

	t.Run("groups one group into one launch with each member's hash", func(t *testing.T) {
		t.Parallel()
		dsn := cctest.DSN(t)
		store := openStoreAt(t, dsn)
		launchTickets(t, store, "sandbox://CC-1", "sandbox://CC-2")
		queueLaunch(t, store, storepkg.LaunchRequest{
			Ticket: "sandbox://CC-1", PromptHash: "hash-1", Group: "group-a", Workflow: defaultRef, At: testNow,
		})
		queueLaunch(t, store, storepkg.LaunchRequest{
			Ticket: "sandbox://CC-2", PromptHash: "hash-2", Group: "group-a", Workflow: defaultRef, At: testNow,
		})
		applyLaunches(t, store, testNow.Add(time.Second))

		memberships := readMemberships(t, store)
		if memberships["sandbox://CC-1"].LaunchID == 0 || memberships["sandbox://CC-2"].LaunchID == 0 {
			t.Errorf("LaunchMemberships() = %+v, want both tickets active", memberships)
		}
		if got := readEvents(t, store); len(got) != 1 {
			t.Errorf("Events() = %+v, want one launch event for the one group", got)
		}
		want := map[string]string{"sandbox://CC-1": "hash-1", "sandbox://CC-2": "hash-2"}
		if diff := cmp.Diff(want, launchMemberHashes(t, dsn)); diff != "" {
			t.Errorf("launch_members prompt hashes mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("separates groups into distinct launches", func(t *testing.T) {
		t.Parallel()
		store := openStore(t)
		launchTickets(t, store, "sandbox://CC-1", "sandbox://CC-2")
		queueLaunch(t, store, storepkg.LaunchRequest{
			Ticket: "sandbox://CC-1", PromptHash: "hash-1", Group: "group-a", Workflow: defaultRef, At: testNow,
		})
		queueLaunch(t, store, storepkg.LaunchRequest{
			Ticket: "sandbox://CC-2", PromptHash: "hash-2", Group: "group-b", Workflow: defaultRef, At: testNow,
		})
		applyLaunches(t, store, testNow.Add(time.Second))

		if got := readEvents(t, store); len(got) != 2 {
			t.Errorf("Events() = %+v, want two launch events for two groups", got)
		}
	})

	t.Run("pins the confirmed revision though a newer one was applied before the tick", func(t *testing.T) {
		t.Parallel()
		dsn := cctest.DSN(t)
		store := openStoreAt(t, dsn)
		launchTickets(t, store, "sandbox://CC-1")
		queueLaunch(t, store, storepkg.LaunchRequest{
			Ticket: "sandbox://CC-1", PromptHash: "hash-1", Group: "group-a", Workflow: defaultRef, At: testNow,
		})
		publishRevision(t, dsn, defaultRef.Name, 2)
		applyLaunches(t, store, testNow.Add(time.Second))

		if got := readMemberships(t, store)["sandbox://CC-1"].Workflow; got != defaultRef {
			t.Errorf("LaunchMemberships()[CC-1].Workflow = %+v, want the confirmed %+v", got, defaultRef)
		}
	})

	t.Run("refuses a group whose revision is not published and launches the rest", func(t *testing.T) {
		t.Parallel()
		dsn := cctest.DSN(t)
		store := openStoreAt(t, dsn)
		launchTickets(t, store, "sandbox://CC-1", "sandbox://CC-2")
		queueLaunch(t, store, storepkg.LaunchRequest{
			Ticket: "sandbox://CC-1", PromptHash: "hash-1", Group: "group-a",
			Workflow: workflow.Ref{Name: defaultRef.Name, Revision: 99}, At: testNow,
		})
		queueLaunch(t, store, storepkg.LaunchRequest{
			Ticket: "sandbox://CC-2", PromptHash: "hash-2", Group: "group-b", Workflow: defaultRef, At: testNow,
		})
		applyLaunches(t, store, testNow.Add(time.Second))

		memberships := readMemberships(t, store)
		if got, ok := memberships["sandbox://CC-1"]; ok {
			t.Errorf("LaunchMemberships()[CC-1] = %+v, want none for an unpublished revision", got)
		}
		if memberships["sandbox://CC-2"].LaunchID == 0 {
			t.Errorf("LaunchMemberships()[CC-2] = %+v, want launched", memberships["sandbox://CC-2"])
		}
		var outcome, detail string
		if err := openRawDB(t, dsn).QueryRow(
			`SELECT outcome, detail FROM intents WHERE ticket_id = 'sandbox://CC-1'`,
		).Scan(&outcome, &detail); err != nil {
			t.Fatalf("read CC-1 launch intent: %v", err)
		}
		if outcome != string(derive.IntentFailed) || !strings.Contains(detail, "v0 r99") {
			t.Errorf("CC-1 launch intent = %s %q, want failed naming v0 r99", outcome, detail)
		}
		refused := false
		for _, e := range readEvents(t, store) {
			refused = refused || strings.Contains(e.Detail, "v0 r99")
		}
		if !refused {
			t.Errorf("Events() = %+v, want one naming the refused v0 r99", readEvents(t, store))
		}
	})

	t.Run("is idempotent once consumed", func(t *testing.T) {
		t.Parallel()
		store := openStore(t)
		launchTickets(t, store, "sandbox://CC-1")
		queueLaunch(t, store, storepkg.LaunchRequest{
			Ticket: "sandbox://CC-1", PromptHash: "hash-1", Group: "group-a", Workflow: defaultRef, At: testNow,
		})
		applyLaunches(t, store, testNow.Add(time.Second))
		applyLaunches(t, store, testNow.Add(2*time.Second))

		if got := readEvents(t, store); len(got) != 1 {
			t.Errorf("Events() after two applies = %+v, want one launch event", got)
		}
	})
}

func TestStore_LaunchMemberships(t *testing.T) {
	t.Parallel()

	t.Run("none without launches", func(t *testing.T) {
		t.Parallel()
		if got := readMemberships(t, openStore(t)); len(got) != 0 {
			t.Errorf("LaunchMemberships() = %+v, want none", got)
		}
	})

	t.Run("names the launch and its member count", func(t *testing.T) {
		t.Parallel()
		store := openStore(t)
		launchTickets(t, store, "sandbox://CC-1", "sandbox://CC-2")
		for _, ticket := range []string{"sandbox://CC-1", "sandbox://CC-2"} {
			queueLaunch(t, store, storepkg.LaunchRequest{
				Ticket: ticket, PromptHash: "hash", Group: "group-a", Workflow: defaultRef, At: testNow,
			})
		}
		applyLaunches(t, store, testNow.Add(time.Second))

		memberships := readMemberships(t, store)
		cc1 := memberships["sandbox://CC-1"]
		if cc1.LaunchID == 0 || cc1.Tickets != 2 {
			t.Errorf("LaunchMemberships()[CC-1] = %+v, want a launch id with 2 members", cc1)
		}
		if got := memberships["sandbox://CC-2"].LaunchID; got != cc1.LaunchID {
			t.Errorf("LaunchMemberships()[CC-2].LaunchID = %d, want CC-1's %d", got, cc1.LaunchID)
		}
	})

	t.Run("carries the launch's context and step choices", func(t *testing.T) {
		t.Parallel()
		store := openStore(t)
		launchTickets(t, store, "sandbox://CC-1", "sandbox://CC-2")
		choice := workflow.AgentChoice{Model: "opus", Effort: option.Some(workflow.EffortHigh)}
		choices := []workflow.StepChoice{{Step: "implement", Choice: choice}}
		queueLaunch(t, store, storepkg.LaunchRequest{
			Ticket: "sandbox://CC-1", PromptHash: "hash", Group: "group-a",
			Context: "prefer table tests", Choices: choices, Workflow: workflow.Ref{Name: "v1", Revision: 1}, At: testNow,
		})
		queueLaunch(t, store, storepkg.LaunchRequest{
			Ticket: "sandbox://CC-2", PromptHash: "hash", Group: "group-b", Workflow: defaultRef, At: testNow,
		})
		applyLaunches(t, store, testNow.Add(time.Second))

		memberships := readMemberships(t, store)
		got := memberships["sandbox://CC-1"]
		if got.Context != "prefer table tests" || !slices.Equal(got.Choices, choices) {
			t.Errorf("LaunchMemberships()[CC-1] = %+v, want context %q and choices %+v",
				got, "prefer table tests", choices)
		}
		if got, want := memberships["sandbox://CC-1"].Workflow, (workflow.Ref{Name: "v1", Revision: 1}); got != want {
			t.Errorf("LaunchMemberships()[CC-1].Workflow = %+v, want %+v", got, want)
		}
		if got := memberships["sandbox://CC-2"]; got.Context != "" ||
			got.Choice != (workflow.AgentChoice{}) || got.Workflow != (workflow.Ref{Name: "v0", Revision: 1}) {
			t.Errorf("LaunchMemberships()[CC-2] = %+v, want the default choice, no context and workflow v0 r1", got)
		}
	})

	t.Run("a relaunched ticket is not cancelled", func(t *testing.T) {
		t.Parallel()
		store := openStore(t)
		const ticket = "sandbox://CC-1"
		launchTickets(t, store, ticket)
		queueLaunch(t, store, storepkg.LaunchRequest{
			Ticket: ticket, PromptHash: "hash-1", Group: "group-a", Workflow: defaultRef, At: testNow,
		})
		applyLaunches(t, store, testNow.Add(time.Second))
		if err := store.DisarmTicket(t.Context(), ticket); err != nil {
			t.Fatalf("DisarmTicket(%s): %v", ticket, err)
		}
		queueLaunch(t, store, storepkg.LaunchRequest{
			Ticket: ticket, PromptHash: "hash-2", Group: "group-b", Workflow: defaultRef, At: testNow.Add(3 * time.Second),
		})
		applyLaunches(t, store, testNow.Add(4*time.Second))

		if got := readMemberships(t, store)[ticket]; got.Cancelled || got.LaunchID == 0 {
			t.Errorf("LaunchMemberships()[CC-1] = %+v, want active under its new launch", got)
		}
	})
}

func TestStore_DisarmTicket(t *testing.T) {
	t.Parallel()

	arm := func(t *testing.T, store *storepkg.Store, tickets []storepkg.Ticket) {
		t.Helper()
		if err := store.UpsertTickets(t.Context(), tickets); err != nil {
			t.Fatalf("UpsertTickets: %v", err)
		}
		for _, ticket := range tickets {
			queueLaunch(t, store, storepkg.LaunchRequest{
				Ticket: ticket.URL, PromptHash: "hash", Group: "group-a", Workflow: defaultRef, At: testNow,
			})
		}
		applyLaunches(t, store, testNow.Add(time.Second))
	}
	sandbox := func(n string, blockedBy ...string) storepkg.Ticket {
		return storepkg.Ticket{
			URL: "sandbox://CC-" + n, Repo: "cc-sandbox", Branch: "cc-" + n, BlockedBy: blockedBy,
		}
	}

	t.Run("leaves the launch siblings armed and re-arms by launching again", func(t *testing.T) {
		t.Parallel()
		store := openStore(t)
		arm(t, store, []storepkg.Ticket{sandbox("1"), sandbox("2"), sandbox("3")})

		if err := store.DisarmTicket(t.Context(), "sandbox://CC-2"); err != nil {
			t.Fatalf("DisarmTicket(CC-2) = %v, want nil", err)
		}
		memberships := readMemberships(t, store)
		if _, armed := memberships["sandbox://CC-2"]; armed {
			t.Errorf("LaunchMemberships()[CC-2] = %+v, want none after disarm", memberships["sandbox://CC-2"])
		}
		for _, ticket := range []derive.TicketURL{"sandbox://CC-1", "sandbox://CC-3"} {
			if got := memberships[ticket]; got.LaunchID == 0 || got.Cancelled || got.Tickets != 2 {
				t.Errorf("LaunchMemberships()[%s] = %+v, want armed in a launch of 2", ticket, got)
			}
		}

		queueLaunch(t, store, storepkg.LaunchRequest{
			Ticket: "sandbox://CC-2", PromptHash: "hash", Group: "group-b", Workflow: defaultRef,
			At: testNow.Add(2 * time.Second),
		})
		applyLaunches(t, store, testNow.Add(3*time.Second))
		if got := readMemberships(t, store)["sandbox://CC-2"]; got.LaunchID == 0 {
			t.Errorf("LaunchMemberships()[CC-2] = %+v, want armed again", got)
		}
	})

	t.Run("refuses a ticket an armed ticket depends on, naming it", func(t *testing.T) {
		t.Parallel()
		store := openStore(t)
		arm(t, store, []storepkg.Ticket{sandbox("1"), sandbox("2", "sandbox://CC-1")})

		err := store.DisarmTicket(t.Context(), "sandbox://CC-1")
		if dep, ok := errors.AsType[*storepkg.ArmedDependentError](err); !ok || dep.Dependent != "sandbox://CC-2" {
			t.Errorf("DisarmTicket(CC-1) = %v, want ErrArmedDependent naming CC-2", err)
		}
		if got := readMemberships(t, store)["sandbox://CC-1"]; got.LaunchID == 0 {
			t.Errorf("LaunchMemberships()[CC-1] = %+v, want still armed", got)
		}
	})

	t.Run("an unarmed ticket disarms nothing", func(t *testing.T) {
		t.Parallel()
		if err := openStore(t).DisarmTicket(t.Context(), "sandbox://GHOST"); err != nil {
			t.Errorf("DisarmTicket(GHOST) = %v, want nil", err)
		}
	})
}

func TestStore_FeatureFirstLaunch(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	store := openStore(t)
	if err := store.UpsertTickets(ctx, []storepkg.Ticket{
		{URL: "sandbox://CC-1", Repo: "cc-sandbox", Branch: "cc-1", Feature: "f"},
		{URL: "sandbox://CC-2", Repo: "cc-sandbox", Branch: "cc-2", Feature: "f"},
		{URL: "sandbox://CC-3", Repo: "cc-sandbox", Branch: "cc-3", Feature: "g"},
	}); err != nil {
		t.Fatalf("UpsertTickets: %v", err)
	}
	first, later := testNow, testNow.Add(time.Hour)
	for _, launch := range []struct {
		ticket string
		at     time.Time
	}{{"sandbox://CC-2", later}, {"sandbox://CC-1", first}} {
		queueLaunch(t, store, storepkg.LaunchRequest{
			Ticket: launch.ticket, PromptHash: "hash", Group: launch.ticket, Workflow: defaultRef, At: launch.at,
		})
		applyLaunches(t, store, launch.at)
	}

	t.Run("the earliest launch of the feature", func(t *testing.T) {
		t.Parallel()
		got, err := store.FeatureFirstLaunch(ctx, "f")
		if err != nil || !got.Equal(first) {
			t.Errorf("FeatureFirstLaunch(f) = %v, %v, want %v, nil", got, err, first)
		}
	})

	t.Run("a feature never launched", func(t *testing.T) {
		t.Parallel()
		if _, err := store.FeatureFirstLaunch(ctx, "g"); !errors.Is(err, storepkg.ErrNotFound) {
			t.Errorf("FeatureFirstLaunch(g) error = %v, want ErrNotFound", err)
		}
	})
}
