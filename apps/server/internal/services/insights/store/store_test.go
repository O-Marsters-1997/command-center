package store_test

import (
	"strconv"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/harness"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/db/cctest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/workflow"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/insights/derive"
	insightstore "github.com/O-Marsters-1997/command-center/apps/server/internal/services/insights/store"
	rderive "github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/reconciletest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
)

var june10 = insightstore.Query{
	Loc:   time.UTC,
	Since: time.Date(2026, 6, 10, 0, 0, 0, 0, time.UTC),
	Until: time.Date(2026, 6, 10, 0, 0, 0, 0, time.UTC),
}

func openSeedAndReader(t *testing.T) (*store.Store, *insightstore.Store) {
	t.Helper()
	dsn := cctest.DSN(t)
	seed, err := store.OpenStore(dsn, store.MaxOpenConns(2), store.SkipMigrate())
	if err != nil {
		t.Fatalf("OpenStore: %v", err)
	}
	t.Cleanup(func() {
		if err := seed.Close(); err != nil {
			t.Errorf("close seed store: %v", err)
		}
	})
	pool, err := pgxpool.New(t.Context(), dsn)
	if err != nil {
		t.Fatalf("pgxpool.New: %v", err)
	}
	t.Cleanup(pool.Close)
	return seed, insightstore.New(pool)
}

func TestStore_MergedTicketFacts(t *testing.T) {
	t.Parallel()
	seed, reader := openSeedAndReader(t)
	mergedAt := time.Date(2026, 6, 10, 12, 0, 0, 0, time.UTC)
	first := mergedAt.Add(-5 * time.Hour)
	reconciletest.FeatureTicket(t, seed, "sandbox://CC-1", "cc-sandbox", "feat-a")
	reconciletest.FeatureTicket(t, seed, "sandbox://CC-2", "cc-other", "feat-a")

	runKind := func(kind rderive.RunKind, url string, started, ended time.Time, usd float64, m harness.RunMetrics) {
		t.Helper()
		id := reconciletest.Run(t, seed, reconciletest.RunOpts{
			TicketURL: url, Kind: kind, BaselineSHA: "deadbeef", PromptHash: "h" + ended.String(), StartedAt: started,
		})
		err := seed.RecordDisposition(t.Context(), store.Disposition{
			RunID: rderive.RunID(id), Outcome: rderive.OutcomePush, Cost: option.Some(usd),
			Metrics: option.Some(m), EndedAt: ended,
		})
		if err != nil {
			t.Fatalf("RecordDisposition: %v", err)
		}
	}
	run := func(url string, started, ended time.Time, usd float64, m harness.RunMetrics) {
		t.Helper()
		runKind(rderive.RunKindAgent, url, started, ended, usd, m)
	}
	run("sandbox://CC-1", first.Add(time.Hour), mergedAt.Add(-3*time.Hour), 1, harness.RunMetrics{
		Input: 10, CacheWrite: 20, CacheRead: 1000, Output: 30, Tools: map[string]int{"Bash": 2, "Read": 3},
	})
	run("sandbox://CC-1", first, mergedAt.Add(-2*time.Hour), 2, harness.RunMetrics{
		Input: 1, Output: 1, Tools: map[string]int{"Bash": 1},
	})
	runKind(rderive.RunKindFollowUp, "sandbox://CC-1", first, mergedAt.Add(-time.Hour), 0, harness.RunMetrics{Input: 5})
	runKind(rderive.RunKindFollowUp, "sandbox://CC-1", first, mergedAt.Add(-30*time.Minute), 0, harness.RunMetrics{
		Input: 3,
	})
	run("sandbox://CC-1", first, mergedAt.Add(time.Hour), 9, harness.RunMetrics{Input: 999})
	reconciletest.Merged(t, seed, "sandbox://CC-1", mergedAt)
	event := func(kind store.EventKind, when time.Time, detail string) {
		t.Helper()
		ev := store.Event{At: when, TicketURL: "sandbox://CC-1", Kind: kind, Detail: detail}
		if err := seed.AppendEvent(t.Context(), ev); err != nil {
			t.Fatalf("AppendEvent(%s): %v", kind, err)
		}
	}
	for i, tip := range []string{"t1", "t2", "t3"} {
		at := mergedAt.Add(time.Duration(i-4) * time.Hour)
		if i == 2 {
			at = mergedAt.Add(time.Hour)
		}
		reconciletest.Pushed(t, seed, reconciletest.PushedOpts{
			URL: "sandbox://CC-1", Tip: tip, Base: "main", BaseTip: "b", At: at,
		})
	}
	event(store.EventVerdictTransition, mergedAt.Add(-4*time.Hour+time.Minute), "ci_failed: lint")
	event(store.EventVerdictTransition, mergedAt.Add(-3*time.Hour+time.Minute), "review_me: green")
	event(store.EventRefreshed, mergedAt.Add(-5*time.Hour), "merged origin/main")
	event(store.EventRefreshed, mergedAt.Add(-4*time.Hour), "merged origin/main")
	event(store.EventRestacked, mergedAt.Add(-3*time.Hour), "restacked onto origin/main")
	event(store.EventRefreshConflicted, mergedAt.Add(-2*time.Hour), "conflict")
	event(store.EventRefreshRefused, mergedAt.Add(-time.Hour), "dirty")
	event(store.EventRefreshed, mergedAt.Add(time.Hour), "after merge")
	run("sandbox://CC-2", first, mergedAt.Add(-time.Hour), 1, harness.RunMetrics{})
	reconciletest.Merged(t, seed, "sandbox://CC-2", mergedAt)
	reconciletest.FeatureTicket(t, seed, "sandbox://CC-3", "cc-sandbox", "feat-a")
	run("sandbox://CC-3", first, mergedAt.Add(-time.Hour), 1, harness.RunMetrics{Input: 4})
	reconciletest.Merged(t, seed, "sandbox://CC-3", mergedAt)

	q := june10
	q.Repo = "cc-sandbox"
	got, err := reader.MergedTicketFacts(t.Context(), q)
	if err != nil {
		t.Fatalf("MergedTicketFacts: %v", err)
	}
	want := []derive.TicketFact{
		{
			Ticket: "sandbox://CC-1", Repo: "cc-sandbox", Feature: "feat-a", FirstRunAt: first, MergedAt: mergedAt,
			WeightUSD: 3, Tokens: 70, ToolCalls: 6,
			Pushes: []derive.PushFact{
				{At: mergedAt.Add(-4 * time.Hour), Verdict: derive.PushRed},
				{At: mergedAt.Add(-3 * time.Hour), Verdict: derive.PushGreen},
			},
			Refreshes: 4, Conflicted: 1,
		},
		{
			Ticket: "sandbox://CC-3", Repo: "cc-sandbox", Feature: "feat-a", FirstRunAt: first, MergedAt: mergedAt,
			WeightUSD: 1, Tokens: 4,
		},
	}
	if diff := cmp.Diff(want, got, cmpopts.IgnoreFields(derive.TicketFact{}, "Title")); diff != "" {
		t.Errorf("MergedTicketFacts(cc-sandbox, june 10) mismatch (-want +got):\n%s", diff)
	}
}

func TestStore_DailySpend(t *testing.T) {
	t.Parallel()
	seed, reader := openSeedAndReader(t)
	reconciletest.FeatureTicket(t, seed, "sandbox://CC-1", "cc-sandbox", "feat-a")
	reconciletest.FeatureTicket(t, seed, "sandbox://CC-2", "cc-other", "feat-a")
	for i, r := range []struct {
		url     string
		started time.Time
		usd     float64
	}{
		{"sandbox://CC-1", time.Date(2026, 6, 9, 10, 0, 0, 0, time.UTC), 1},
		{"sandbox://CC-1", time.Date(2026, 6, 10, 9, 0, 0, 0, time.UTC), 2},
		{"sandbox://CC-1", time.Date(2026, 6, 10, 15, 0, 0, 0, time.UTC), 0.5},
		{"sandbox://CC-2", time.Date(2026, 6, 10, 11, 0, 0, 0, time.UTC), 4},
	} {
		id := reconciletest.Run(t, seed, reconciletest.RunOpts{
			TicketURL:   r.url,
			Kind:        rderive.RunKindAgent,
			BaselineSHA: "deadbeef",
			PromptHash:  "h" + strconv.Itoa(i),
			StartedAt:   r.started,
		})
		err := seed.RecordDisposition(t.Context(), store.Disposition{
			RunID: rderive.RunID(id), Outcome: rderive.OutcomePush, Cost: option.Some(r.usd),
			Metrics: option.Some(harness.RunMetrics{}), EndedAt: r.started.Add(time.Hour),
		})
		if err != nil {
			t.Fatalf("RecordDisposition: %v", err)
		}
	}

	q := june10
	q.Since = time.Date(2026, 6, 9, 0, 0, 0, 0, time.UTC)
	q.Repo = "cc-sandbox"
	got, err := reader.DailySpend(t.Context(), q)
	if err != nil {
		t.Fatalf("DailySpend: %v", err)
	}
	want := []derive.SpendDay{
		{Day: time.Date(2026, 6, 9, 0, 0, 0, 0, time.UTC), USD: 1},
		{Day: june10.Since, USD: 2.5},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("DailySpend(cc-sandbox, june 9-10) mismatch (-want +got):\n%s", diff)
	}
}

func TestStore_ReworkFacts(t *testing.T) {
	t.Parallel()
	seed, reader := openSeedAndReader(t)
	ctx := t.Context()
	at := func(day, hour, minute int) time.Time { return time.Date(2026, 6, day, hour, minute, 0, 0, time.UTC) }
	reconciletest.FeatureTicket(t, seed, "sandbox://CC-1", "cc-sandbox", "feat-a")
	reconciletest.FeatureTicket(t, seed, "sandbox://CC-2", "other", "feat-a")
	reconciletest.FeatureTicket(t, seed, "sandbox://CC-3", "cc-sandbox", "feat-b")

	event := func(url string, kind store.EventKind, when time.Time, detail string) {
		t.Helper()
		if err := seed.AppendEvent(ctx, store.Event{At: when, TicketURL: url, Kind: kind, Detail: detail}); err != nil {
			t.Fatalf("AppendEvent(%s): %v", kind, err)
		}
	}
	run := func(url string, input workflow.InputKind, started, ended time.Time, m harness.RunMetrics) {
		t.Helper()
		id, _, err := seed.InsertSessionRunSkeleton(ctx, store.RunSkeleton{
			Ticket: url, Kind: rderive.RunKindAgent, BaselineSHA: "deadbeef", PromptHash: "h" + started.String(),
			Workflow: reconciletest.DefaultRef, Input: workflow.Input{Kind: input},
		})
		if err != nil {
			t.Fatalf("InsertSessionRunSkeleton: %v", err)
		}
		if err := seed.RecordSpawn(ctx, store.Spawn{RunID: rderive.RunID(id), StartedAt: started}); err != nil {
			t.Fatalf("RecordSpawn: %v", err)
		}
		if err := seed.RecordDisposition(ctx, store.Disposition{
			RunID: rderive.RunID(id), Outcome: rderive.OutcomePush, Metrics: option.Some(m), EndedAt: ended,
		}); err != nil {
			t.Fatalf("RecordDisposition: %v", err)
		}
	}

	run("sandbox://CC-1", "", at(10, 7, 0), at(10, 8, 0), harness.RunMetrics{
		Input: 10, CacheWrite: 20, CacheRead: 999, Output: 30,
	})
	event("sandbox://CC-1", store.EventChecksLanded, at(9, 8, 0), "old check failed")
	event("sandbox://CC-1", store.EventChecksLanded, at(10, 8, 30), "unit tests failed")
	event("sandbox://CC-1", store.EventChecksLanded, at(10, 8, 30), "lint failed")
	event("sandbox://CC-1", store.EventChecksLanded, at(10, 8, 30), "ok-status-check failed")
	event("sandbox://CC-1", store.EventChecksLanded, at(10, 8, 35), "docs passed")
	run("sandbox://CC-1", workflow.InputCILog, at(10, 8, 45), at(10, 9, 10), harness.RunMetrics{Input: 40, Output: 60})
	event("sandbox://CC-1", store.EventChecksLanded, at(10, 9, 15), "lint passed")
	event("sandbox://CC-1", store.EventParked, at(10, 9, 0), "verify_command failed; log at /data/1.log")

	event("sandbox://CC-2", store.EventChecksLanded, at(10, 8, 30), "unit tests failed")
	event("sandbox://CC-2", store.EventParked, at(10, 9, 0), "other repo")
	event("sandbox://CC-3", store.EventParked, at(10, 9, 0), "other feature")

	q := june10
	q.Repo, q.Feature = "cc-sandbox", "feat-a"
	got, err := reader.ReworkFacts(ctx, q)
	if err != nil {
		t.Fatalf("ReworkFacts(%+v): %v", q, err)
	}
	want := derive.ReworkFacts{
		Parks: []derive.ParkFact{{
			Ticket: "sandbox://CC-1", Repo: "cc-sandbox", Reason: "verify_command failed",
			Detail: "verify_command failed; log at /data/1.log", At: at(10, 9, 0), Tokens: 60,
		}},
		Failed: []derive.FailedCheck{
			{Ticket: "sandbox://CC-1", Repo: "cc-sandbox", Name: "unit tests", At: at(10, 8, 30)},
			{Ticket: "sandbox://CC-1", Repo: "cc-sandbox", Name: "lint", At: at(10, 8, 30)},
			{Ticket: "sandbox://CC-1", Repo: "cc-sandbox", Name: "ok-status-check", At: at(10, 8, 30)},
		},
		Fixes: []derive.FixRun{{
			Ticket: "sandbox://CC-1", LaunchedAt: at(10, 8, 45), Tokens: 100,
			Checks: []string{"lint", "ok-status-check", "old check", "unit tests"},
		}},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("ReworkFacts(%+v) mismatch (-want +got):\n%s", q, diff)
	}
}

func TestStore_ConflictFacts(t *testing.T) {
	t.Parallel()
	seed, reader := openSeedAndReader(t)
	ctx := t.Context()
	at := func(day, hour int) time.Time { return time.Date(2026, 6, day, hour, 0, 0, 0, time.UTC) }
	reconciletest.FeatureTicket(t, seed, "sandbox://CC-1", "cc-sandbox", "feat-a")
	reconciletest.FeatureTicket(t, seed, "sandbox://CC-2", "other", "feat-a")
	reconciletest.FeatureTicket(t, seed, "sandbox://CC-3", "cc-sandbox", "feat-b")

	start := func(url string, when time.Time) {
		t.Helper()
		id, _, err := seed.InsertSessionRunSkeleton(ctx, store.RunSkeleton{
			Ticket: url, Kind: rderive.RunKindAgent, BaselineSHA: "deadbeef", PromptHash: "h" + url,
			Workflow: reconciletest.DefaultRef,
		})
		if err != nil {
			t.Fatalf("InsertSessionRunSkeleton: %v", err)
		}
		if err := seed.RecordSpawn(ctx, store.Spawn{RunID: rderive.RunID(id), StartedAt: when}); err != nil {
			t.Fatalf("RecordSpawn: %v", err)
		}
	}
	conflict := func(url string, paths ...store.ConflictPath) {
		t.Helper()
		refreshConflict := store.RefreshConflict{Ticket: rderive.TicketURL(url), Detail: "conflicted", Paths: paths}
		if err := seed.RecordRefreshConflict(ctx, refreshConflict); err != nil {
			t.Fatalf("RecordRefreshConflict(%s): %v", url, err)
		}
	}
	start("sandbox://CC-1", at(9, 8))
	start("sandbox://CC-2", at(9, 8))
	start("sandbox://CC-3", at(9, 8))
	reconciletest.Merged(t, seed, "sandbox://CC-1", at(11, 9))

	conflict("sandbox://CC-1", store.ConflictPath{Path: "a.go"}, store.ConflictPath{Path: "gen.sql", Generated: true})
	conflict("sandbox://CC-2", store.ConflictPath{Path: "a.go"})
	conflict("sandbox://CC-3", store.ConflictPath{Path: "a.go"})
	legacy := store.Event{TicketURL: "sandbox://CC-1", Kind: store.EventRefreshConflicted}
	if err := seed.AppendEvent(ctx, legacy); err != nil {
		t.Fatalf("AppendEvent: %v", err)
	}

	now := time.Now().UTC()
	q := insightstore.Query{
		Loc: time.UTC, Repo: "cc-sandbox", Feature: "feat-a",
		Since: now.AddDate(0, 0, -1), Until: now.AddDate(0, 0, 1),
	}
	got, err := reader.ConflictFacts(ctx, q)
	if err != nil {
		t.Fatalf("ConflictFacts(%+v): %v", q, err)
	}
	want := derive.ConflictFacts{
		Conflicts: []derive.ConflictFact{{
			Ticket: "sandbox://CC-1", Repo: "cc-sandbox", Feature: "feat-a",
			Paths: []derive.ConflictPath{{Path: "a.go"}, {Path: "gen.sql", Generated: true}},
		}},
		Spans: []derive.OpenSpan{{Ticket: "sandbox://CC-1", Feature: "feat-a", From: at(9, 8), To: option.Some(at(11, 9))}},
	}
	opts := cmp.Options{
		cmpopts.IgnoreFields(derive.ConflictFact{}, "At"),
		cmp.AllowUnexported(option.Option[time.Time]{}),
	}
	if diff := cmp.Diff(want, got, opts); diff != "" {
		t.Errorf("ConflictFacts(%+v) mismatch (-want +got):\n%s", q, diff)
	}

	q.Since, q.Until = at(1, 0), at(2, 0)
	if got, err := reader.ConflictFacts(ctx, q); err != nil || len(got.Conflicts) != 0 || len(got.Spans) != 0 {
		t.Errorf("ConflictFacts(%+v) = %+v, %v, want nothing outside the window", q, got, err)
	}
}

func TestStore_BreakdownFacts(t *testing.T) {
	t.Parallel()
	seed, reader := openSeedAndReader(t)
	const url = "sandbox://CC-1"
	mergedAt := time.Date(2026, 6, 10, 12, 0, 0, 0, time.UTC)
	at := func(m int) time.Time { return mergedAt.Add(time.Duration(m) * time.Minute) }
	for _, ticket := range []string{url, "sandbox://CC-2", "sandbox://CC-3", "sandbox://CC-4"} {
		reconciletest.FeatureTicket(t, seed, ticket, "cc-sandbox", "feat-a")
	}
	reconciletest.Merged(t, seed, "sandbox://CC-4", mergedAt)
	launch := reconciletest.FirstLaunch(t, seed, url, at(-60))
	for i, r := range []struct {
		url    string
		launch int64
		ended  time.Time
	}{
		{url, launch, at(-30)},
		{url, launch, at(30)},
		{"sandbox://CC-2", 0, at(-30)},
		{"sandbox://CC-3", 0, at(-30)},
	} {
		id := reconciletest.Run(t, seed, reconciletest.RunOpts{
			TicketURL: r.url, Kind: rderive.RunKindAgent, Step: "implement", BaselineSHA: "deadbeef",
			PromptHash: "h" + strconv.Itoa(i), StartedAt: at(-50), LaunchID: r.launch,
			Cause: workflow.Cause{Kind: workflow.CauseStart},
		})
		err := seed.RecordDisposition(t.Context(), store.Disposition{
			RunID: rderive.RunID(id), Outcome: rderive.OutcomePush, Cost: option.Some(2.0),
			Metrics: option.Some(harness.RunMetrics{}), EndedAt: r.ended,
		})
		if err != nil {
			t.Fatalf("RecordDisposition: %v", err)
		}
	}
	entered := store.Event{At: at(-55), TicketURL: url, Kind: store.EventStateEntered, Detail: "running: agent alive"}
	if err := seed.AppendEvent(t.Context(), entered); err != nil {
		t.Fatalf("AppendEvent: %v", err)
	}
	reconciletest.Merged(t, seed, url, mergedAt)
	reconciletest.Merged(t, seed, "sandbox://CC-2", mergedAt)

	got, err := reader.BreakdownFacts(t.Context(), june10)
	if err != nil {
		t.Fatalf("BreakdownFacts: %v", err)
	}
	run := derive.RunFact{
		Step: "implement", Kind: "agent", StartedAt: at(-50), EndedAt: at(-30), WeightUSD: 2,
		Cause: derive.RepeatCause{Kind: "start"},
	}
	want := []derive.TicketFacts{
		{
			Runs:       []derive.RunFact{run},
			States:     []derive.StateFact{{State: "running", EnteredAt: at(-55)}},
			LaunchedAt: option.Some(at(-60)), MergedAt: option.Some(mergedAt),
		},
		{Runs: []derive.RunFact{run}, MergedAt: option.Some(mergedAt)},
		{MergedAt: option.Some(mergedAt)},
	}
	utc := cmp.Transformer("utc", func(t time.Time) time.Time { return t.UTC() })
	if diff := cmp.Diff(want, got, utc, cmp.AllowUnexported(option.Option[time.Time]{})); diff != "" {
		t.Errorf("BreakdownFacts(june 10) mismatch (-want +got):\n%s", diff)
	}
}

func TestStore_TicketFacts_Cause(t *testing.T) {
	t.Parallel()
	seed, reader := openSeedAndReader(t)
	ctx := t.Context()
	const url = "sandbox://CC-1"
	at := func(hour int) time.Time { return time.Date(2026, 6, 10, hour, 0, 0, 0, time.UTC) }
	reconciletest.FeatureTicket(t, seed, url, "cc-sandbox", "feat-a")

	findings := workflow.Cause{Kind: workflow.CauseRound, Step: "review", Verdict: "findings"}
	red := workflow.Cause{Kind: workflow.CauseInput, Input: workflow.InputCILog}
	for hour, r := range []struct {
		input workflow.InputKind
		cause workflow.Cause
	}{
		{cause: findings},
		{input: workflow.InputCILog, cause: red},
		{cause: red},
	} {
		id, _, err := seed.InsertSessionRunSkeleton(ctx, store.RunSkeleton{
			Ticket: url, Kind: rderive.RunKindAgent, BaselineSHA: "deadbeef", PromptHash: "h" + strconv.Itoa(hour),
			Step: "check", Workflow: reconciletest.DefaultRef, Input: workflow.Input{Kind: r.input}, Cause: r.cause,
		})
		if err != nil {
			t.Fatalf("InsertSessionRunSkeleton: %v", err)
		}
		if err := seed.RecordDisposition(ctx, store.Disposition{
			RunID: rderive.RunID(id), Outcome: rderive.OutcomePush, Metrics: option.Some(harness.RunMetrics{}),
			EndedAt: at(hour), Verdict: option.Some(workflow.VerdictPassed),
		}); err != nil {
			t.Fatalf("RecordDisposition: %v", err)
		}
	}

	facts, err := reader.TicketFacts(ctx, url)
	if err != nil {
		t.Fatalf("TicketFacts: %v", err)
	}
	var got []derive.RepeatCause
	for _, run := range facts.Runs {
		got = append(got, run.Cause)
	}
	inherited := derive.RepeatCause{Kind: "input", Input: "ci_log"}
	want := []derive.RepeatCause{{Kind: "round", Step: "review", Verdict: "findings"}, inherited, inherited}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("TicketFacts causes mismatch (-want +got):\n%s", diff)
	}
}

func TestStore_TicketFacts(t *testing.T) {
	seed, reader := openSeedAndReader(t)
	const url = "sandbox://CC-1"
	base := time.Date(2026, 6, 10, 8, 0, 0, 0, time.UTC)
	at := func(m int) time.Time { return base.Add(time.Duration(m) * time.Minute) }
	reconciletest.FeatureTicket(t, seed, url, "cc-sandbox", "feat-a")
	reconciletest.FeatureTicket(t, seed, "sandbox://CC-2", "cc-sandbox", "feat-a")

	launch := reconciletest.FirstLaunch(t, seed, url, at(-5))
	entered := store.Event{At: at(0), TicketURL: url, Kind: store.EventStateEntered, Detail: "running: agent alive"}
	if err := seed.AppendEvent(t.Context(), entered); err != nil {
		t.Fatalf("AppendEvent: %v", err)
	}

	run := func(ticket string, started, ended time.Time, usd float64, m harness.RunMetrics) int64 {
		t.Helper()
		opts := reconciletest.RunOpts{
			TicketURL: ticket, Kind: "agent", Step: "implement", BaselineSHA: "deadbeef",
			PromptHash: "h" + ended.String(), StartedAt: started,
		}
		if ticket == url {
			opts.LaunchID = launch
		}
		id := reconciletest.Run(t, seed, opts)
		err := seed.RecordDisposition(t.Context(), store.Disposition{
			RunID: rderive.RunID(id), Outcome: rderive.OutcomePush, Cost: option.Some(usd),
			Metrics: option.Some(m), EndedAt: ended,
		})
		if err != nil {
			t.Fatalf("RecordDisposition: %v", err)
		}
		return id
	}
	verdict := func(when time.Time, detail string) {
		t.Helper()
		ev := store.Event{At: when, TicketURL: url, Kind: store.EventVerdictTransition, Detail: detail}
		if err := seed.AppendEvent(t.Context(), ev); err != nil {
			t.Fatalf("AppendEvent: %v", err)
		}
	}
	push := func(when time.Time, tip string) {
		reconciletest.Pushed(t, seed, reconciletest.PushedOpts{URL: url, Tip: tip, Base: "main", BaseTip: "b", At: when})
	}

	first := run(url, at(0), at(10), 1, harness.RunMetrics{
		Input: 10, CacheWrite: 20, CacheRead: 1000, Output: 30, Tools: map[string]int{"Bash": 2, "Read": 3},
	})
	run(url, at(20), at(50), 2, harness.RunMetrics{Input: 1, Output: 1, Tools: map[string]int{"Bash": 1}})
	run("sandbox://CC-2", at(0), at(5), 7, harness.RunMetrics{Input: 500})
	push(at(11), "t1")
	verdict(at(12), "ci_failed: lint")
	push(at(30), "t2")
	verdict(at(31), "review_me: green")
	push(at(45), "t3")

	t.Run("unmerged ticket", func(t *testing.T) {
		got, err := reader.TicketFacts(t.Context(), url)
		if err != nil {
			t.Fatalf("TicketFacts: %v", err)
		}
		if got.MergedAt.IsSome() {
			t.Errorf("MergedAt = %v, want none", got.MergedAt)
		}
		if launched, ok := got.LaunchedAt.Get(); !ok || !launched.Equal(at(-5)) {
			t.Errorf("LaunchedAt = %v, want %v", got.LaunchedAt, at(-5))
		}
		if diff := cmp.Diff([]derive.StateFact{{State: "running", EnteredAt: at(0)}}, got.States); diff != "" {
			t.Errorf("TicketFacts states mismatch (-want +got):\n%s", diff)
		}
		wantPushes := []derive.PushFact{
			{At: at(11), Verdict: derive.PushRed},
			{At: at(30), Verdict: derive.PushGreen},
			{At: at(45), Verdict: derive.PushPending},
		}
		if diff := cmp.Diff(wantPushes, got.Pushes); diff != "" {
			t.Errorf("TicketFacts pushes mismatch (-want +got):\n%s", diff)
		}
		if len(got.Runs) != 2 {
			t.Fatalf("runs = %d, want 2", len(got.Runs))
		}
		wantFirst := derive.RunFact{
			ID: first, Step: "implement", Kind: "agent", StartedAt: at(0), EndedAt: at(10),
			WeightUSD: 1, Tokens: 60, Tools: map[string]int{"Bash": 2, "Read": 3}, Outcome: rderive.OutcomePush.String(),
		}
		if diff := cmp.Diff(wantFirst, got.Runs[0]); diff != "" {
			t.Errorf("TicketFacts first run mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("merged ticket stops at the merge", func(t *testing.T) {
		reconciletest.Merged(t, seed, url, at(60))
		run(url, at(70), at(80), 9, harness.RunMetrics{Input: 999})
		got, err := reader.TicketFacts(t.Context(), url)
		if err != nil {
			t.Fatalf("TicketFacts: %v", err)
		}
		if got.MergedAt.IsNone() || !got.MergedAt.Unwrap().Equal(at(60)) {
			t.Errorf("MergedAt = %v, want %v", got.MergedAt, at(60))
		}
		if len(got.Runs) != 2 {
			t.Errorf("runs = %d, want 2 (the post-merge run is excluded)", len(got.Runs))
		}
	})
}

func TestStore_StepFacts(t *testing.T) {
	t.Parallel()
	seed, reader := openSeedAndReader(t)
	ctx := t.Context()
	at := func(hour int) time.Time { return time.Date(2026, 6, 10, hour, 0, 0, 0, time.UTC) }
	reconciletest.FeatureTicket(t, seed, "sandbox://CC-1", "cc-sandbox", "feat-a")
	reconciletest.FeatureTicket(t, seed, "sandbox://CC-2", "other", "feat-a")

	run := func(url, step string, revision, round int, verdict workflow.Verdict, started time.Time) {
		t.Helper()
		id, _, err := seed.InsertSessionRunSkeleton(ctx, store.RunSkeleton{
			Ticket: url, Kind: rderive.RunKindAgent, BaselineSHA: "deadbeef", PromptHash: "h" + started.String() + url,
			Step: workflow.StepName(step), Round: round,
			Workflow: workflow.Ref{Name: reconciletest.DefaultRef.Name, Revision: revision},
		})
		if err != nil {
			t.Fatalf("InsertSessionRunSkeleton: %v", err)
		}
		if err := seed.RecordSpawn(ctx, store.Spawn{RunID: rderive.RunID(id), StartedAt: started}); err != nil {
			t.Fatalf("RecordSpawn: %v", err)
		}
		if err := seed.RecordDisposition(ctx, store.Disposition{
			RunID: rderive.RunID(id), Outcome: rderive.OutcomePush, Cost: option.Some(1.5),
			Metrics: option.Some(harness.RunMetrics{}), EndedAt: started.Add(time.Minute), Verdict: option.Some(verdict),
		}); err != nil {
			t.Fatalf("RecordDisposition: %v", err)
		}
	}
	run("sandbox://CC-1", "build", 1, 0, workflow.VerdictFailed, at(7))
	run("sandbox://CC-1", "build", 1, 1, workflow.VerdictPassed, at(8))
	run("sandbox://CC-2", "build", 1, 0, workflow.VerdictPassed, at(8))
	parked := store.FactoryParkedPayload{Workflow: reconciletest.DefaultRef.Name, Revision: 1, Reason: "stuck"}
	payload, err := parked.Encode()
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}
	for _, url := range []string{"sandbox://CC-1", "sandbox://CC-2"} {
		event := store.Event{At: at(9), TicketURL: url, Kind: store.EventFactoryParked, Detail: payload}
		if err := seed.AppendEvent(ctx, event); err != nil {
			t.Fatalf("AppendEvent: %v", err)
		}
	}

	q := june10
	q.Repo = "cc-sandbox"
	runs, parks, err := reader.StepFacts(ctx, q)
	if err != nil {
		t.Fatalf("StepFacts(%+v): %v", q, err)
	}
	name := reconciletest.DefaultRef.Name
	wantRuns := []derive.StepRunFact{
		{Workflow: name, Revision: 1, Step: "build", Round: 0, Verdict: "failed", Seconds: 0, Spend: 1.5},
		{Workflow: name, Revision: 1, Step: "build", Round: 1, Verdict: "passed", Seconds: 0, Spend: 1.5},
	}
	wantParks := []derive.StepParkFact{{Workflow: name, Revision: 1, Step: "build"}}
	if diff := cmp.Diff(wantRuns, runs, cmpopts.IgnoreFields(derive.StepRunFact{}, "Seconds")); diff != "" {
		t.Errorf("StepFacts runs mismatch (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(wantParks, parks); diff != "" {
		t.Errorf("StepFacts parks mismatch (-want +got):\n%s", diff)
	}
}
