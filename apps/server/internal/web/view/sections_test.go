package view_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/harness/claude"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/db/cctest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/published/publishedtest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/reconciletest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/repos"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/usage"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/web/view"
)

func newReader(t *testing.T, st *store.Store, spender view.Spender, reposModule *repos.Module) *view.Reader {
	t.Helper()
	rec := reconcile.New(st, spender, config.Config{}, reconciletest.BuiltinSource())
	board := publishedtest.Board(t, rec, testNow)
	return view.NewReader(rec, claude.Logs{}, board, spender, nil, reposModule, "", view.ReaderSettings{})
}

func TestReader_RailCountAgreesWithAllTab(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	st := cctest.Store(t)
	reconciletest.Tickets(t, st,
		store.Ticket{URL: "https://github.com/acme/web/issues/1", Repo: "acme/web", Branch: "cc-1", Feature: "alpha"},
		store.Ticket{URL: "https://github.com/acme/web/issues/2", Repo: "acme/web", Branch: "cc-2", Feature: "beta"},
	)
	spender := usage.New(cctest.Pool(st), nil)
	reposModule := repos.New(cctest.Pool(st), nil, nil, nil, nil)
	reader := newReader(t, st, spender, reposModule)
	params := view.Params{Feature: "alpha"}

	board, err := reader.Board(ctx, testNow, params)
	if err != nil {
		t.Fatalf("Board(feature alpha): %v", err)
	}
	chrome, err := reader.Chrome(ctx, testNow, params)
	if err != nil {
		t.Fatalf("Chrome(feature alpha): %v", err)
	}
	if got, want := chrome.OpenTickets, board.Tabs[0].Count; got != want || want != 1 {
		t.Errorf("rail count = %d, All tab = %d, want both 1", got, want)
	}
}

func TestFilterTabs(t *testing.T) {
	t.Parallel()

	sections := []view.Section{
		{Key: view.SectionReady, Rows: []view.Row{{URL: "a"}}},
		{Key: view.SectionBlocked, Rows: []view.Row{{URL: "b"}}},
	}
	tests := []struct {
		name   string
		filter view.SectionKey
		want   []view.SectionKey
	}{
		{
			name:   "drops zero-count tabs but always ends in Done",
			filter: view.SectionUnknown,
			want:   []view.SectionKey{view.SectionUnknown, view.SectionReady, view.SectionBlocked, view.SectionDone},
		},
		{
			name:   "keeps the selected zero-count tab",
			filter: view.SectionNeedsYou,
			want: []view.SectionKey{
				view.SectionUnknown, view.SectionNeedsYou, view.SectionReady, view.SectionBlocked, view.SectionDone,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var got []view.SectionKey
			for _, tab := range view.FilterTabs(sections, view.Params{Filter: tt.filter}, 0) {
				got = append(got, tab.Key)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("FilterTabs() keys mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestSectioned(t *testing.T) {
	t.Parallel()

	t.Run("orders by attention and drops empty sections", func(t *testing.T) {
		t.Parallel()
		rows := []view.Row{
			{URL: "done", Glyph: derive.GlyphDone},
			{URL: "blocked", Glyph: derive.GlyphBlocked},
			{URL: "running", Glyph: derive.GlyphRunning},
			{URL: "failed", Glyph: derive.GlyphFailed},
			{URL: "attention", Glyph: derive.GlyphAttention},
			{URL: "checking", Glyph: derive.GlyphChecking},
		}
		type section struct {
			Key  view.SectionKey
			URLs []string
		}
		var got []section
		for _, s := range view.Sectioned(rows) {
			var urls []string
			for _, r := range s.Rows {
				urls = append(urls, r.URL)
			}
			got = append(got, section{Key: s.Key, URLs: urls})
		}
		want := []section{
			{Key: view.SectionNeedsYou, URLs: []string{"failed", "attention"}},
			{Key: view.SectionInProgress, URLs: []string{"running", "checking"}},
			{Key: view.SectionBlocked, URLs: []string{"blocked"}},
			{Key: view.SectionDone, URLs: []string{"done"}},
		}
		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("Sectioned() mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("bands", func(t *testing.T) {
		t.Parallel()
		type band struct {
			Key   view.SectionKey
			Glyph derive.GlyphWord
			Stat  string
			Title string
		}
		tests := []struct {
			glyph derive.GlyphWord
			want  band
		}{
			{glyph: derive.GlyphAttention, want: band{view.SectionNeedsYou, derive.GlyphAttention, "need you", "Needs you"}},
			{glyph: derive.GlyphRunning, want: band{view.SectionInProgress, derive.GlyphRunning, "in progress", "In progress"}},
			{glyph: derive.GlyphReady, want: band{view.SectionReady, derive.GlyphReady, "ready", "Ready to launch"}},
			{glyph: derive.GlyphBlocked, want: band{view.SectionBlocked, derive.GlyphBlocked, "blocked", "Blocked"}},
			{glyph: derive.GlyphDone, want: band{view.SectionDone, derive.GlyphDone, "merged", "Done"}},
		}
		for _, tt := range tests {
			t.Run(string(tt.glyph), func(t *testing.T) {
				t.Parallel()
				got := view.Sectioned([]view.Row{{Glyph: tt.glyph}})
				if len(got) != 1 {
					t.Fatalf("Sectioned(%s) = %v, want one section", tt.glyph, got)
				}
				s := got[0]
				if diff := cmp.Diff(tt.want, band{Key: s.Key, Glyph: s.Glyph, Stat: s.Stat, Title: s.Title}); diff != "" {
					t.Errorf("Sectioned(%s) mismatch (-want +got):\n%s", tt.glyph, diff)
				}
			})
		}
	})
}

func TestColumns(t *testing.T) {
	t.Parallel()
	columns := view.Columns([]view.Row{{URL: "u", Glyph: derive.GlyphRunning}})

	var got []string
	for _, c := range columns {
		got = append(got, string(c.Key)+"/"+c.Empty)
		if c.Key == view.SectionInProgress && len(c.Rows) != 1 {
			t.Errorf("in-progress column rows = %d, want 1", len(c.Rows))
		}
	}
	want := []string{
		"needs-you/Nothing needs you.",
		"in-progress/No agents running.",
		"ready/Nothing ready to launch.",
		"blocked/Nothing waits on a blocker.",
		"done/Nothing merged yet.",
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Columns keys and empty copy (-want +got):\n%s", diff)
	}
}
