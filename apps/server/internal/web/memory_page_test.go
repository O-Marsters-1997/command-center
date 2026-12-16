package web_test

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/db/cctest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/memory"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/reconciletest"
	storepkg "github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/repos"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/usage"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/web"
)

const activityTicket = "https://github.com/acme/cc-sandbox/issues/1"

type memoryBody struct {
	Bars []struct {
		Start    time.Time `json:"start"`
		End      time.Time `json:"end"`
		Pct      int       `json:"pct"`
		Spike    bool      `json:"spike"`
		Selected bool      `json:"selected"`
		Path     string    `json:"path"`
	} `json:"bars"`
	Caption *struct {
		GB        string `json:"gb"`
		Spike     bool   `json:"spike"`
		Culprit   *struct{ Name string }
		Breakdown *struct {
			Runs []struct{ Ref string } `json:"runs"`
		} `json:"breakdown"`
	} `json:"caption"`
	ReadError   string  `json:"read_error"`
	Threshold   int     `json:"threshold"`
	ZoomInPath  *string `json:"zoom_in_path"`
	ZoomOutPath *string `json:"zoom_out_path"`
	PanPrevPath string  `json:"pan_prev_path"`
	PanNextPath string  `json:"pan_next_path"`
}

func (b memoryBody) span() time.Duration { return b.Bars[len(b.Bars)-1].End.Sub(b.Bars[0].Start) }

func (b memoryBody) selected() int {
	for i, bar := range b.Bars {
		if bar.Selected {
			return i
		}
	}
	return -1
}

func TestAPIMemory(t *testing.T) {
	t.Parallel()
	const gib = int64(1) << 30
	spikeAt := testNow
	quietAt := testNow.Add(-5 * time.Hour)

	seeded := func(t *testing.T) *storepkg.Store {
		t.Helper()
		st := track(t, openStore(t), named("cc-sandbox")...)
		reconciletest.Tickets(t, st, storepkg.Ticket{
			URL: activityTicket, Repo: "cc-sandbox", Branch: "cc-1", Feature: "feat-a",
		})
		var procs []memory.ProcFact
		for pid := range 3 {
			run := reconciletest.Run(t, st, reconciletest.RunOpts{
				TicketURL: activityTicket, Kind: "agent", PromptHash: "h", Session: storepkg.RunSession{StartNew: true},
				StartedAt: testNow,
			})
			procs = append(procs, memory.ProcFact{RunID: run, Pid: pid + 1, Name: "gopls", RSS: gib})
		}
		module := memory.New(cctest.Pool(st), nil)
		for _, s := range []memory.Sample{
			{At: spikeAt, Total: 16 * gib, Used: 15 * gib, Procs: procs},
			{At: quietAt, Total: 16 * gib, Used: 4 * gib},
		} {
			if err := module.RecordSample(t.Context(), s); err != nil {
				t.Fatalf("RecordSample: %v", err)
			}
		}
		return st
	}
	get := func(t *testing.T, st *storepkg.Store, path string) memoryBody {
		t.Helper()
		rec := do(t, newServer(st, testNow), http.MethodGet, strings.Replace(path, "/activity", "/api/memory", 1), req{})
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s: status = %d, want 200: %s", path, rec.Code, rec.Body)
		}
		var body memoryBody
		if err := json.Unmarshal([]byte(rec.Body), &body); err != nil {
			t.Fatalf("GET %s: decode: %v", path, err)
		}
		return body
	}

	t.Run("the latest bucket is selected and the caption names the culprit and the breakdown", func(t *testing.T) {
		t.Parallel()
		body := get(t, seeded(t), "/activity")

		if got, want := body.selected(), len(body.Bars)-1; got != want {
			t.Errorf("selected bar = %d, want the latest, %d", got, want)
		}
		latest := body.Bars[len(body.Bars)-1]
		if !latest.Spike || body.Threshold != 90 {
			t.Errorf("latest bar spike = %v, threshold = %d, want a spike over 90", latest.Spike, body.Threshold)
		}
		c := body.Caption
		if c == nil || c.GB != "15.0 GB" || !c.Spike || c.Culprit == nil || c.Culprit.Name != "gopls" {
			t.Fatalf("caption = %+v, want 15.0 GB spike mostly gopls", c)
		}
		if c.Breakdown == nil || len(c.Breakdown.Runs) != 3 || !strings.HasPrefix(c.Breakdown.Runs[2].Ref, "cc-sandbox#") {
			t.Errorf("breakdown = %+v, want three runs", c.Breakdown)
		}
	})

	t.Run("the at bucket is selected and a bucket with no run processes has no culprit or breakdown", func(t *testing.T) {
		t.Parallel()
		path := fmt.Sprintf("/activity?from=%d&to=%d&at=%d",
			testNow.Add(-24*time.Hour).Unix(), testNow.Add(15*time.Minute).Unix(), quietAt.Unix())
		c := get(t, seeded(t), path).Caption

		if c == nil || c.GB != "4.0 GB" || c.Culprit != nil || c.Breakdown != nil {
			t.Errorf("GET %s caption = %+v, want 4.0 GB with no culprit or breakdown", path, c)
		}
	})

	t.Run("only a past window can pan forward", func(t *testing.T) {
		t.Parallel()
		st := seeded(t)
		if got := get(t, st, "/activity").PanNextPath; got != "" {
			t.Errorf("default window pan_next_path = %q, want none", got)
		}
		past := fmt.Sprintf("/activity?from=%d&to=%d", testNow.Add(-48*time.Hour).Unix(), testNow.Add(-24*time.Hour).Unix())
		if got := get(t, st, past).PanNextPath; got == "" {
			t.Error("past window pan_next_path is empty, want a path")
		}
	})

	t.Run("zoom and pan paths reopen a window of the new span", func(t *testing.T) {
		t.Parallel()
		st := seeded(t)
		day := get(t, st, "/activity")
		if day.span() < 24*time.Hour {
			t.Fatalf("default window span = %v, want at least 24h", day.span())
		}
		if got := get(t, st, *day.ZoomInPath).span(); got != day.span()/4 {
			t.Errorf("zoom in span = %v, want a quarter of the day", got)
		}
		if got := get(t, st, *day.ZoomOutPath).span(); got != 4*day.span() {
			t.Errorf("zoom out span = %v, want four times %v", got, day.span())
		}
		if day.PanNextPath != "" {
			t.Errorf("live pan_next_path = %q, want none: it cannot pan past now", day.PanNextPath)
		}
		if got := get(t, st, day.PanPrevPath).span(); got != day.span() {
			t.Errorf("pan back span = %v, want %v", got, day.span())
		}
	})

	t.Run("a window at the span limits has no zoom out path", func(t *testing.T) {
		t.Parallel()
		path := fmt.Sprintf("/activity?from=%d&to=%d", testNow.Add(-7*24*time.Hour).Unix(), testNow.Unix())
		if got := get(t, seeded(t), path).ZoomOutPath; got != nil {
			t.Errorf("GET %s zoom_out_path = %q, want none", path, *got)
		}
	})

	t.Run("a store error is carried in read_error with no bars", func(t *testing.T) {
		t.Parallel()
		dsn := cctest.DSN(t)
		st, err := storepkg.OpenStore(dsn, storepkg.SkipMigrate())
		if err != nil {
			t.Fatalf("OpenStore: %v", err)
		}
		t.Cleanup(func() {
			if err := st.Close(); err != nil {
				t.Errorf("Close: %v", err)
			}
		})
		db, err := sql.Open("pgx", dsn)
		if err != nil {
			t.Fatalf("sql.Open: %v", err)
		}
		t.Cleanup(func() {
			if err := db.Close(); err != nil {
				t.Errorf("close raw database: %v", err)
			}
		})
		if _, err := db.ExecContext(t.Context(), "DROP TABLE memory_processes, memory_samples"); err != nil {
			t.Fatalf("drop memory tables: %v", err)
		}

		pool, err := pgxpool.New(t.Context(), dsn)
		if err != nil {
			t.Fatalf("pgxpool.New: %v", err)
		}
		t.Cleanup(pool.Close)
		spender := usage.New(pool, nil)
		server := serve(web.Deps{
			Logger: slog.New(slog.DiscardHandler), Clock: fixedClock(testNow),
			Usage:     spender,
			Reconcile: reconcile.New(st, spender, config.Config{}, reconciletest.BuiltinSource()),
			Memory:    memory.New(pool, nil),
			Repos:     repos.New(pool, nil, nil, nil, nil),
		})

		rec := do(t, server, http.MethodGet, "/api/memory", req{})
		if !strings.Contains(rec.Body, `"bars":[]`) || !strings.Contains(rec.Body, "Could not load memory") {
			t.Errorf("GET /api/memory = %s, want empty bars and the memory error", rec.Body)
		}
	})
}
