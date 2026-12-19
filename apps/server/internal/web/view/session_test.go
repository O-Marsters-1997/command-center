package view_test

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/git"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/harness"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/db/cctest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/workflow"
	insderive "github.com/O-Marsters-1997/command-center/apps/server/internal/services/insights/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/reconciletest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/repos"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/transcripts"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/usage"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/spend"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/viewkit"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/web/view"
)

func TestMarkTurns(t *testing.T) {
	t.Parallel()
	turns := func() []view.SessionTurn {
		first := view.SessionTurn{Result: option.Some(view.ResultCard{})}
		first.Log.StreamPath = "/stream/1"
		return []view.SessionTurn{first, {}}
	}

	t.Run("a running ticket marks only the last turn live and names the stream", func(t *testing.T) {
		t.Parallel()
		got := turns()
		stream := view.MarkTurns(got, true, option.None[reconcile.SettledTicket]())
		if stream != "/stream/1" || got[0].Live || !got[1].Live || got[0].Expired {
			t.Errorf("MarkTurns = stream %q, turns %+v", stream, got)
		}
	})
	t.Run("a settled ticket with expired logs marks result turns expired and none live", func(t *testing.T) {
		t.Parallel()
		got := turns()
		view.MarkTurns(got, false, option.Some(reconcile.SettledTicket{LogsExpired: true}))
		if got[0].Live || got[1].Live || !got[0].Expired || got[1].Expired {
			t.Errorf("MarkTurns turns = %+v", got)
		}
	})
}

func TestParseSessionRef_AgreesWithSessionPath(t *testing.T) {
	t.Parallel()
	for _, url := range []string{
		"https://github.com/acme/app/issues/7",
		"https://github.com/acme/app/issues/7/",
		"https://github.com/acme/app/pull/7",
		"app/issues/7",
		"",
	} {
		want := ""
		if ref, err := view.ParseSessionRef(derive.TicketURL(url)); err == nil {
			want = ref.Path()
		}
		if got := viewkit.SessionPath(url); got != want {
			t.Errorf("SessionPath(%q) = %q, want %q", url, got, want)
		}
	}
}

func TestReader_Session(t *testing.T) {
	t.Parallel()

	t.Run("lays the latest pass's runs out as step cells", func(t *testing.T) {
		t.Parallel()
		const ticketURL = "https://github.com/acme/web/issues/1"
		ctx := t.Context()
		st := cctest.Store(t)
		reconciletest.Tickets(t, st, store.Ticket{URL: ticketURL, Repo: "acme/web", Branch: "cc-1"})

		session := store.RunSession{StartNew: true}
		outcomes := []derive.Outcome{derive.OutcomePush, derive.OutcomeFailed}
		var runIDs []derive.RunID
		for i, step := range []workflow.StepName{"implement", "fix"} {
			id, sessionID, err := st.InsertSessionRunSkeleton(ctx, store.RunSkeleton{
				Ticket:     ticketURL,
				Kind:       derive.RunKindAgent,
				PromptHash: "hash",
				Session:    session,
				Step:       step,
				Workflow:   reconciletest.DefaultRef,
			})
			if err != nil {
				t.Fatalf("InsertSessionRunSkeleton(%q): %v", step, err)
			}
			session = store.RunSession{JoinID: sessionID}
			runID := derive.RunID(id)
			runIDs = append(runIDs, runID)
			spawn := store.Spawn{RunID: runID, Pgid: 99, StartedAt: testNow, LogPath: "/missing.jsonl"}
			if err := st.RecordSpawn(ctx, spawn); err != nil {
				t.Fatalf("RecordSpawn(%d): %v", runID, err)
			}
			if err := st.RecordDisposition(ctx, store.Disposition{
				RunID: runID, Outcome: outcomes[i], ExitCode: option.Some(0), Cost: option.None[float64](),
				Metrics: option.Some(harness.RunMetrics{Wall: option.Some(90 * time.Second), Turns: 12}),
				EndedAt: testNow,
			}); err != nil {
				t.Fatalf("RecordDisposition(%d): %v", runID, err)
			}
		}
		obs := derive.Observation{ObservedAt: testNow, Runs: map[derive.TicketURL]derive.RunObservation{ticketURL: {}}}
		if err := st.SaveObservation(ctx, obs); err != nil {
			t.Fatalf("SaveObservation: %v", err)
		}

		spender := usage.New(cctest.Pool(st), nil)
		reposModule := repos.New(cctest.Pool(st), nil, nil, nil, nil)
		reader := newReader(t, st, spender, reposModule)
		ref := view.SessionRef{Owner: "acme", Name: "web", N: "1"}
		page, err := reader.Session(ctx, testNow, ref, option.None[transcripts.RawFilter]())
		if err != nil {
			t.Fatalf("Session(acme/web/1): %v", err)
		}
		want := []view.StepCell{
			{Step: "implement", Glyph: derive.GlyphDone, Wall: "1m 30s", Turns: 12, RunID: runIDs[0]},
			{Step: "fix", Round: 1, Glyph: derive.GlyphFailed, Wall: "1m 30s", Turns: 12, RunID: runIDs[1]},
		}
		if diff := cmp.Diff(want, page.Steps); diff != "" {
			t.Errorf("Session(acme/web/1) steps mismatch (-want +got):\n%s", diff)
		}
		if got := page.Selected.Unwrap(); got.RunID != runIDs[1] {
			t.Errorf("Session(acme/web/1) selected run = %d, want latest %d", got.RunID, runIDs[1])
		}
		results := []struct {
			glyph derive.GlyphWord
			word  string
		}{{derive.GlyphDone, "Done"}, {derive.GlyphFailed, "Failed"}}
		for i, turn := range page.Turns {
			want := view.ResultCard{
				RunID:  int64(runIDs[i]),
				Glyph:  results[i].glyph,
				Word:   results[i].word,
				Worked: "Worked for 1m 30s",
				Stats:  []string{"0 tool calls"},
			}
			equate := cmpopts.EquateComparable(option.Option[view.Diffstat]{})
			if diff := cmp.Diff(want, turn.Result.Unwrap(), equate); diff != "" {
				t.Errorf("Session(acme/web/1) turn %d result mismatch (-want +got):\n%s", i, diff)
			}
		}

		ref.Run = runIDs[0]
		page, err = reader.Session(ctx, testNow, ref, option.None[transcripts.RawFilter]())
		if err != nil {
			t.Fatalf("Session(acme/web/1, run %d): %v", ref.Run, err)
		}
		if got := page.Selected.Unwrap(); got.RunID != runIDs[0] || len(page.Turns) != 1 {
			t.Errorf("Session(acme/web/1, run %d) = selected %d with %d turns, want selected %d with 1",
				ref.Run, got.RunID, len(page.Turns), runIDs[0])
		}
	})

	t.Run("gives each turn its own run's log", func(t *testing.T) {
		t.Parallel()
		const ticketURL = "https://github.com/acme/web/issues/1"
		ctx := t.Context()
		st := cctest.Store(t)
		reconciletest.Tickets(t, st, store.Ticket{URL: ticketURL, Repo: "acme/web", Branch: "cc-1"})

		dir := t.TempDir()
		var logPaths []string
		session := store.RunSession{StartNew: true}
		for i := range 3 {
			path := filepath.Join(dir, fmt.Sprintf("%d.jsonl", i))
			body := ""
			for j := range i + 2 {
				body += fmt.Sprintf(`{"type":"assistant","timestamp":"2026-08-20T12:00:0%dZ",`+
					`"message":{"content":[{"type":"tool_use","name":"Bash","input":{"command":"run %d step %d"}}]}}`+"\n",
					j, i, j)
			}
			if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
				t.Fatalf("WriteFile(%q): %v", path, err)
			}
			logPaths = append(logPaths, path)

			runID, sessionID, err := st.InsertSessionRunSkeleton(ctx, store.RunSkeleton{
				Ticket: ticketURL, Kind: derive.RunKindAgent, PromptHash: "hash", Session: session,
				Workflow: reconciletest.DefaultRef,
			})
			if err != nil {
				t.Fatalf("InsertSessionRunSkeleton(%q): %v", ticketURL, err)
			}
			session = store.RunSession{JoinID: sessionID}
			if err := st.RecordSpawn(ctx, store.Spawn{
				RunID: derive.RunID(runID), Pgid: 99, StartedAt: testNow, LogPath: path,
			}); err != nil {
				t.Fatalf("RecordSpawn(%d): %v", runID, err)
			}
			if err := st.RecordDisposition(ctx, store.Disposition{
				RunID: derive.RunID(runID), Outcome: derive.OutcomePush, ExitCode: option.Some(0),
				Cost: option.None[float64](), EndedAt: testNow,
			}); err != nil {
				t.Fatalf("RecordDisposition(%d): %v", runID, err)
			}
		}
		obs := derive.Observation{ObservedAt: testNow, Runs: map[derive.TicketURL]derive.RunObservation{ticketURL: {}}}
		if err := st.SaveObservation(ctx, obs); err != nil {
			t.Fatalf("SaveObservation: %v", err)
		}

		spender := usage.New(cctest.Pool(st), nil)
		reposModule := repos.New(cctest.Pool(st), nil, nil, nil, nil)
		reader := newReader(t, st, spender, reposModule)
		ref := view.SessionRef{Owner: "acme", Name: "web", N: "1"}
		page, err := reader.Session(ctx, testNow, ref, option.None[transcripts.RawFilter]())
		if err != nil {
			t.Fatalf("Session(acme/web/1): %v", err)
		}
		if len(page.Turns) != len(logPaths) {
			t.Fatalf("Session(acme/web/1) turns = %d, want %d", len(page.Turns), len(logPaths))
		}
		for i, turn := range page.Turns {
			if turn.Log.Path != logPaths[i] || turn.Log.Lines != i+2 {
				t.Errorf("Session(acme/web/1) turn %d log = {%q, %d lines}, want {%q, %d lines}",
					i, turn.Log.Path, turn.Log.Lines, logPaths[i], i+2)
			}
			if want := fmt.Sprintf("Run %d", i+1); turn.Run != want {
				t.Errorf("Session(acme/web/1) turn %d run = %q, want %q", i, turn.Run, want)
			}
			wantAt := ""
			if i > 0 {
				wantAt = "2026-08-20T12:00:00Z"
			}
			if turn.YouAt != wantAt {
				t.Errorf("Session(acme/web/1) turn %d you_at = %q, want %q", i, turn.YouAt, wantAt)
			}
		}
	})

	t.Run("leads the kept prompt with its first words", func(t *testing.T) {
		t.Parallel()
		const ticketURL = "https://github.com/acme/web/issues/1"
		ctx := t.Context()
		st := cctest.Store(t)
		reconciletest.Tickets(t, st, store.Ticket{URL: ticketURL, Repo: "acme/web", Branch: "cc-1"})

		dir := t.TempDir()
		logPath := filepath.Join(dir, "1.jsonl")
		text := "\n  Implement the rail so that every feature group folds\tand  unfolds on demand today\n## Ticket\n"
		if err := os.WriteFile(filepath.Join(dir, "1.prompt"), []byte(text), 0o600); err != nil {
			t.Fatalf("WriteFile(1.prompt): %v", err)
		}
		runID, _, err := st.InsertSessionRunSkeleton(ctx, store.RunSkeleton{
			Ticket: ticketURL, Kind: derive.RunKindAgent, PromptHash: "hash", Session: store.RunSession{StartNew: true},
			Workflow: reconciletest.DefaultRef,
		})
		if err != nil {
			t.Fatalf("InsertSessionRunSkeleton(%q): %v", ticketURL, err)
		}
		if err := st.RecordSpawn(ctx, store.Spawn{
			RunID: derive.RunID(runID), Pgid: 99, StartedAt: testNow, LogPath: logPath,
		}); err != nil {
			t.Fatalf("RecordSpawn(%d): %v", runID, err)
		}
		obs := derive.Observation{ObservedAt: testNow, Runs: map[derive.TicketURL]derive.RunObservation{ticketURL: {}}}
		if err := st.SaveObservation(ctx, obs); err != nil {
			t.Fatalf("SaveObservation: %v", err)
		}

		spender := usage.New(cctest.Pool(st), nil)
		reposModule := repos.New(cctest.Pool(st), nil, nil, nil, nil)
		reader := newReader(t, st, spender, reposModule)
		ref := view.SessionRef{Owner: "acme", Name: "web", N: "1"}
		page, err := reader.Session(ctx, testNow, ref, option.None[transcripts.RawFilter]())
		if err != nil {
			t.Fatalf("Session(acme/web/1): %v", err)
		}
		if host, err := os.Hostname(); err != nil || page.Machine != host {
			t.Errorf("Session(acme/web/1) machine = %q, want hostname %q (err %v)", page.Machine, host, err)
		}
		want := view.Prompt{
			Text: text,
			Lead: "Implement the rail so that every feature group folds and…",
			Kept: true,
			At:   "2026-08-20T12:00:00Z",
		}
		if diff := cmp.Diff(want, page.Prompt); diff != "" {
			t.Errorf("Session(acme/web/1) prompt mismatch (-want +got):\n%s", diff)
		}
	})
}

func TestAttachDiffstat(t *testing.T) {
	t.Parallel()
	card := func() option.Option[view.ResultCard] {
		return option.Some(view.ResultCard{Glyph: derive.GlyphDone, Diffstat: option.None[view.Diffstat]()})
	}
	failed := option.Some(view.ResultCard{Glyph: derive.GlyphFailed, Diffstat: option.None[view.Diffstat]()})
	diffs := []git.FileDiff{{Path: "a.go", Added: 3, Deleted: 1}, {Path: "b.go", Added: 4, Deleted: 2}}
	tests := []struct {
		name  string
		turns []view.SessionTurn
		diffs []git.FileDiff
		want  []option.Option[view.Diffstat]
	}{
		{
			name:  "totals the diff onto the last turn with a result",
			turns: []view.SessionTurn{{Result: card()}, {Result: card()}, {Result: option.None[view.ResultCard]()}},
			diffs: diffs,
			want: []option.Option[view.Diffstat]{
				option.None[view.Diffstat](), option.Some(view.Diffstat{Added: 7, Deleted: 3}), option.None[view.Diffstat](),
			},
		},
		{
			name:  "skips a trailing failed card",
			turns: []view.SessionTurn{{Result: card()}, {Result: failed}},
			diffs: diffs,
			want: []option.Option[view.Diffstat]{
				option.Some(view.Diffstat{Added: 7, Deleted: 3}), option.None[view.Diffstat](),
			},
		},
		{
			name:  "leaves cards alone when nothing changed",
			turns: []view.SessionTurn{{Result: card()}},
			want:  []option.Option[view.Diffstat]{option.None[view.Diffstat]()},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			view.AttachDiffstat(tt.turns, tt.diffs)
			for i, turn := range tt.turns {
				got := option.None[view.Diffstat]()
				if c, ok := turn.Result.Get(); ok {
					got = c.Diffstat
				}
				if got != tt.want[i] {
					t.Errorf("turn %d diffstat = %v, want %v", i, got, tt.want[i])
				}
			}
		})
	}
}

func TestSessionInsights_RunRowsGlyphAndGroup(t *testing.T) {
	t.Parallel()
	type cell struct {
		Glyph derive.GlyphWord
		Group string
	}
	tests := []struct {
		name string
		runs []insderive.RunFact
		want []cell
	}{
		{
			name: "steps share a heading until a follow-up starts the next run",
			runs: []insderive.RunFact{
				{ID: 1, Kind: "agent", Outcome: "passed"},
				{ID: 2, Kind: "command", Outcome: "failed"},
				{ID: 3, Kind: "follow_up"},
				{ID: 4, Kind: "command", Outcome: "asked"},
			},
			want: []cell{
				{derive.GlyphDone, "Run 1"}, {derive.GlyphFailed, "Run 1"},
				{derive.GlyphRunning, "Run 2"}, {derive.GlyphAttention, "Run 2"},
			},
		},
		{
			name: "a session without follow-ups has no group",
			runs: []insderive.RunFact{{ID: 1, Kind: "agent", Outcome: "asked"}, {ID: 2, Kind: "command"}},
			want: []cell{{derive.GlyphAttention, ""}, {derive.GlyphRunning, ""}},
		},
		{
			name: "an unrecognised outcome reads as failed, not running",
			runs: []insderive.RunFact{{ID: 1, Kind: "agent", Outcome: "bogus"}},
			want: []cell{{derive.GlyphFailed, ""}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			tab := view.SessionInsights{Report: insderive.TicketReport{Runs: tt.runs}}
			var got []cell
			for _, r := range tab.RunRows(spend.Factor{}) {
				got = append(got, cell{r.Glyph, r.RunGroup})
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("RunRows() glyph and group mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestSessionInsights_RunRowsCost(t *testing.T) {
	t.Parallel()
	tab := view.SessionInsights{Report: insderive.TicketReport{Runs: []insderive.RunFact{
		{ID: 1, WeightUSD: 2.614},
		{ID: 2},
	}}}
	week := spend.Factor{Value: 0.01, Basis: spend.Fitted}
	var got []option.Option[viewkit.Spend]
	for _, r := range tab.RunRows(week) {
		got = append(got, r.Spend)
	}
	want := []option.Option[viewkit.Spend]{
		option.Some(viewkit.Spend{Pct: "2.6%", USD: "$2.61"}), option.None[viewkit.Spend](),
	}
	if diff := cmp.Diff(want, got, cmp.AllowUnexported(option.Option[viewkit.Spend]{})); diff != "" {
		t.Errorf("RunRows() spend mismatch (-want +got):\n%s", diff)
	}
}
