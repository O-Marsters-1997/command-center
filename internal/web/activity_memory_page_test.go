package web_test

import (
	"database/sql"
	"fmt"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/O-Marsters-1997/command-center/internal/plan/memory"
	storepkg "github.com/O-Marsters-1997/command-center/internal/store"
	"github.com/O-Marsters-1997/command-center/internal/store/cctest"
	"github.com/O-Marsters-1997/command-center/internal/store/storetest"
	"github.com/O-Marsters-1997/command-center/internal/web/htmltest"
)

func TestActivityPage_memory(t *testing.T) {
	t.Parallel()
	const gib = int64(1) << 30
	spikeAt := testNow
	quietAt := testNow.Add(-5 * time.Hour)

	seeded := func(t *testing.T) *storepkg.Store {
		t.Helper()
		st := track(t, openStore(t), named("cc-sandbox")...)
		storetest.Tickets(t, st, storepkg.Ticket{URL: activityTicket, Repo: "cc-sandbox", Branch: "cc-1", Feature: "feat-a"})
		var procs []memory.ProcFact
		for pid := range 3 {
			run := storetest.Run(t, st, storetest.RunOpts{
				TicketURL: activityTicket, Kind: "agent", PromptHash: "h", Session: storepkg.RunSession{StartNew: true},
				StartedAt: testNow,
			})
			procs = append(procs, memory.ProcFact{RunID: run, Pid: pid + 1, Name: "gopls", RSS: gib})
		}
		for _, s := range []memory.Sample{
			{At: spikeAt, Total: 16 * gib, Used: 15 * gib, Procs: procs},
			{At: quietAt, Total: 16 * gib, Used: 4 * gib},
		} {
			if err := st.RecordMemorySample(t.Context(), s); err != nil {
				t.Fatalf("RecordMemorySample: %v", err)
			}
		}
		return st
	}
	mem := func(t *testing.T, st *storepkg.Store, path string) htmltest.Node {
		t.Helper()
		return htmltest.Parse(t, renderPath(t, newServer(st, testNow), path)).One(t, "#mem")
	}

	t.Run("the latest bucket is selected and the caption names the culprit", func(t *testing.T) {
		t.Parallel()
		section := mem(t, seeded(t), "/activity")

		if got := section.One(t, `a[aria-current="true"][title]`).Text(); got != "" {
			t.Errorf("selected bar text = %q, want an empty bar", got)
		}
		caption := section.One(t, "p[aria-live]").Text()
		for _, want := range []string{"15.0 GB", "gopls", "3 runs"} {
			if !strings.Contains(caption, want) {
				t.Errorf("GET /activity caption = %q, want %q", caption, want)
			}
		}
	})

	t.Run("the breakdown is collapsed and lists each run and the rest of the machine", func(t *testing.T) {
		t.Parallel()
		section := mem(t, seeded(t), "/activity")

		disclosure := section.One(t, "details")
		if _, open := disclosure.Attr("open"); open {
			t.Error("Breakdown <details> is open, want collapsed")
		}
		text := disclosure.Text()
		for _, want := range []string{"Breakdown", "cc-sandbox#", "1.0 GB", "gopls", "Everything else on the machine", "12.0 GB"} {
			if !strings.Contains(text, want) {
				t.Errorf("GET /activity breakdown = %q, want %q", text, want)
			}
		}
	})

	t.Run("a bucket with no run processes has no breakdown", func(t *testing.T) {
		t.Parallel()
		path := fmt.Sprintf("/activity?from=%d&to=%d&at=%d",
			testNow.Add(-24*time.Hour).Unix(), testNow.Add(15*time.Minute).Unix(), quietAt.Unix())
		if n := len(htmltest.Parse(t, renderPath(t, newServer(seeded(t), testNow), path)).All("#mem details")); n != 0 {
			t.Errorf("GET %s has %d <details>, want none", path, n)
		}
	})

	t.Run("the at bucket is selected and a bucket with no run processes says so", func(t *testing.T) {
		t.Parallel()
		path := fmt.Sprintf("/activity?from=%d&to=%d&at=%d",
			testNow.Add(-24*time.Hour).Unix(), testNow.Add(15*time.Minute).Unix(), quietAt.Unix())
		caption := mem(t, seeded(t), path).One(t, "p[aria-live]").Text()

		for _, want := range []string{"4.0 GB", "No agents running."} {
			if !strings.Contains(caption, want) {
				t.Errorf("GET %s caption = %q, want %q", path, caption, want)
			}
		}
	})

	t.Run("a window ending now polls and a past window does not", func(t *testing.T) {
		t.Parallel()
		st := seeded(t)
		live := mem(t, st, "/activity")
		if got, _ := live.Attr("hx-trigger"); got != "every 5s" {
			t.Errorf("live #mem hx-trigger = %q, want every 5s", got)
		}
		past := fmt.Sprintf("/activity?from=%d&to=%d", testNow.Add(-48*time.Hour).Unix(), testNow.Add(-24*time.Hour).Unix())
		if got, ok := mem(t, st, past).Attr("hx-trigger"); ok {
			t.Errorf("past #mem hx-trigger = %q, want none", got)
		}
	})

	span := func(t *testing.T, section htmltest.Node) time.Duration {
		t.Helper()
		from, _ := section.Attr("data-from")
		to, _ := section.Attr("data-to")
		f, ferr := strconv.ParseInt(from, 10, 64)
		e, terr := strconv.ParseInt(to, 10, 64)
		if ferr != nil || terr != nil {
			t.Fatalf("#mem data-from/data-to = %q/%q, want unix seconds", from, to)
		}
		return time.Duration(e-f) * time.Second
	}

	t.Run("zoom and pan links reopen a window of the new span", func(t *testing.T) {
		t.Parallel()
		st := seeded(t)
		day := mem(t, st, "/activity")
		if got := span(t, day); got < 24*time.Hour {
			t.Fatalf("default window span = %v, want at least 24h", got)
		}
		in, _ := day.One(t, `a[aria-label="Zoom in"]`).Attr("href")
		if got := span(t, mem(t, st, in)); got != span(t, day)/4 {
			t.Errorf("zoom in span = %v, want a quarter of the day", got)
		}
		out, _ := day.One(t, `a[aria-label="Zoom out"]`).Attr("href")
		if got := span(t, mem(t, st, out)); got != 4*span(t, day) {
			t.Errorf("zoom out span = %v, want four times %v", got, span(t, day))
		}
		if _, ok := day.Attr("data-pan-next"); ok {
			t.Error("live #mem has data-pan-next, want none: it cannot pan past now")
		}
		prev, _ := day.Attr("data-pan-prev")
		if got := span(t, mem(t, st, prev)); got != span(t, day) {
			t.Errorf("pan back span = %v, want %v", got, span(t, day))
		}
	})

	t.Run("a window at the span limits disables its zoom control", func(t *testing.T) {
		t.Parallel()
		path := fmt.Sprintf("/activity?from=%d&to=%d", testNow.Add(-7*24*time.Hour).Unix(), testNow.Unix())
		mem(t, seeded(t), path).One(t, `span[aria-disabled="true"][aria-label="Zoom out"]`)
	})

	t.Run("a store error renders in #mem and the page still loads", func(t *testing.T) {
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

		page := renderPath(t, newServer(st, testNow), "/activity")
		parsed := htmltest.Parse(t, page)
		if got := parsed.One(t, "#mem [role=alert]").Text(); !strings.Contains(got, "Could not load memory") {
			t.Errorf("GET /activity #mem alert = %q, want the memory error", got)
		}
		parsed.One(t, "#activity-results")
	})
}
