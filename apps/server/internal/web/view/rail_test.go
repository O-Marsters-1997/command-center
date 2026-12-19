package view_test

import (
	"strconv"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/transcripts"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/viewkit"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/web/view"
)

var testNow = time.Date(2026, 8, 20, 12, 0, 0, 0, time.UTC)

var equateRows = cmp.Options{
	cmpopts.EquateComparable(option.Option[derive.IntentStatus]{}),
	cmpopts.EquateComparable(option.Option[view.Age]{}),
	cmpopts.EquateComparable(option.Option[viewkit.Spend]{}),
	cmp.AllowUnexported(option.Option[transcripts.LogLine]{}),
}

func railRow(n, feature string, glyph derive.GlyphWord) view.Row {
	return view.Row{
		URL: "https://github.com/acme/web/issues/" + n, Repo: "acme/web", Feature: feature, Glyph: glyph,
	}
}

func groupRefs(groups []view.RailGroup, key view.RailGroupKey) []string {
	for _, g := range groups {
		if g.Key == key {
			refs := make([]string, len(g.Rows))
			for i, r := range g.Rows {
				refs[i] = r.Ref
			}
			return refs
		}
	}
	return nil
}

func scopedRailRows() []view.Row {
	return []view.Row{
		{URL: "https://github.com/acme/web/issues/1", Repo: "acme/web", Feature: "checkout", Glyph: derive.GlyphFailed},
		{URL: "https://github.com/acme/api/issues/2", Repo: "acme/api", Feature: "checkout", Glyph: derive.GlyphRunning},
		{URL: "https://github.com/other/repo/issues/3", Repo: "other/repo", Feature: "billing", Glyph: derive.GlyphFailed},
		{URL: "https://github.com/other/repo/issues/4", Repo: "other/repo", Feature: "billing", Glyph: derive.GlyphRunning},
		{
			URL: "https://github.com/other/repo/issues/5", Repo: "other/repo", Feature: "billing",
			Glyph: derive.GlyphAttention, Blocking: []string{"https://github.com/acme/web/issues/1"},
		},
	}
}

var acmeScope = view.RailParams{Project: "acme", ProjectRepos: []string{"acme/web", "acme/api"}}

func TestBuildRailGroups(t *testing.T) {
	t.Parallel()

	t.Run("groups by state in Reader order", func(t *testing.T) {
		t.Parallel()
		rows := []view.Row{
			railRow("12", "billing", derive.GlyphAttention),
			railRow("1", "billing", derive.GlyphFailed),
			railRow("2", "billing", derive.GlyphRunning),
			railRow("11", "billing", derive.GlyphChecking),
			railRow("6", "billing", derive.GlyphPending),
			railRow("7", "billing", derive.GlyphReady),
			railRow("8", "billing", derive.GlyphBlocked),
			railRow("5", "billing", derive.GlyphDone),
			railRow("21", "idle", derive.GlyphDone),
		}
		rows[7].Worktree = "/wt"

		groups := view.BuildRailGroups(rows, nil, testNow, view.RailParams{})

		var keys []view.RailGroupKey
		for _, g := range groups {
			keys = append(keys, g.Key)
		}
		wantKeys := []view.RailGroupKey{view.RailNeedsYou, view.RailRunning, view.RailQueued, view.RailDone}
		if diff := cmp.Diff(wantKeys, keys); diff != "" {
			t.Errorf("BuildRailGroups() keys mismatch (-want +got):\n%s", diff)
		}
		for key, want := range map[view.RailGroupKey][]string{
			view.RailNeedsYou: {"#1", "#12"},
			view.RailRunning:  {"#2", "#11"},
			view.RailQueued:   {"#6", "#7", "#8"},
			view.RailDone:     {"#5"},
		} {
			if diff := cmp.Diff(want, groupRefs(groups, key)); diff != "" {
				t.Errorf("BuildRailGroups() %s refs mismatch (-want +got):\n%s", key, diff)
			}
		}
	})

	t.Run("titles, counts and the folded Done group", func(t *testing.T) {
		t.Parallel()
		done := railRow("5", "billing", derive.GlyphDone)
		done.Worktree = "/wt"

		groups := view.BuildRailGroups(
			[]view.Row{railRow("1", "billing", derive.GlyphFailed), railRow("2", "billing", derive.GlyphFailed), done},
			nil, testNow, view.RailParams{},
		)

		got := map[view.RailGroupKey]view.RailGroup{}
		for _, g := range groups {
			got[g.Key] = g
		}
		if needs := got[view.RailNeedsYou]; needs.Title != "Needs you" || needs.Count != "2" || !needs.Open {
			t.Errorf("needs-you group = {%q %q open %t}, want {Needs you 2 open true}", needs.Title, needs.Count, needs.Open)
		}
		if got[view.RailDone].Open {
			t.Error("done group Open = true, want folded")
		}
	})

	t.Run("a row carries its feature, trail and path", func(t *testing.T) {
		t.Parallel()
		running := railRow("2", "project:billing", derive.GlyphRunning)
		running.Alive, running.ElapsedSeconds = true, 12*60
		failed := railRow("1", "", derive.GlyphFailed)
		failed.Updated = view.Age{Stamp: "2026-08-20T11:54:00Z"}
		done := railRow("5", "billing", derive.GlyphDone)
		done.Worktree = "/wt"
		ready := railRow("7", "billing", derive.GlyphReady)
		checks := railRow("8", "billing", derive.GlyphChecking)

		groups := view.BuildRailGroups([]view.Row{running, failed, done, ready, checks}, nil, testNow, view.RailParams{})

		trails := map[string]string{}
		var runningRow view.RailRow
		for _, g := range groups {
			for _, r := range g.Rows {
				trails[r.Ref] = r.Trail
				if r.Ref == "#2" {
					runningRow = r
				}
			}
		}
		wantTrails := map[string]string{"#1": "6m", "#2": "12m", "#5": "#5", "#7": "Ready", "#8": "Checks"}
		if diff := cmp.Diff(wantTrails, trails); diff != "" {
			t.Errorf("BuildRailGroups() trails mismatch (-want +got):\n%s", diff)
		}
		if runningRow.Feature != "billing" || runningRow.Path != "/s/acme/web/2" {
			t.Errorf("running row = {feature %q path %q}, want billing, /s/acme/web/2", runningRow.Feature, runningRow.Path)
		}
	})

	t.Run("a row's intent replaces its glyph and trail", func(t *testing.T) {
		t.Parallel()
		queued := derive.IntentRecord{ID: 1, Verb: derive.VerbRefresh, At: testNow}
		running := queued
		running.ConsumedAt, running.Run = option.Some(testNow), option.Some(derive.RunID(3))
		failed := queued
		failed.ConsumedAt, failed.FinishedAt = option.Some(testNow), option.Some(testNow)
		failed.Outcome, failed.Detail = derive.IntentFailed, "no conflict is recorded"

		for _, tt := range []struct {
			name      string
			rec       derive.IntentRecord
			wantGlyph derive.GlyphWord
			wantTrail string
		}{
			{"queued", queued, derive.GlyphPending, "Refresh queued"},
			{"running", running, derive.GlyphRunning, "Refreshing…"},
			{"failed", failed, derive.GlyphFailed, "Refresh failed"},
		} {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()
				row := railRow("1", "billing", derive.GlyphAttention)
				row.Intent = option.Some(derive.StatusOf(tt.rec, option.None[derive.RunSummary](), testNow))

				got := view.BuildRailGroups([]view.Row{row}, nil, testNow, view.RailParams{})[0].Rows[0]

				if got.Glyph != tt.wantGlyph || got.Trail != tt.wantTrail {
					t.Errorf("BuildRailGroups() row = glyph %q trail %q, want %q %q",
						got.Glyph, got.Trail, tt.wantGlyph, tt.wantTrail)
				}
			})
		}
	})

	t.Run("a done ticket without a worktree is not listed", func(t *testing.T) {
		t.Parallel()
		groups := view.BuildRailGroups([]view.Row{railRow("5", "billing", derive.GlyphDone)}, nil, testNow, view.RailParams{})

		if len(groups) != 0 {
			t.Errorf("BuildRailGroups(done, no worktree) = %+v, want no groups", groups)
		}
	})

	t.Run("recent settled tickets follow the live done rows, capped at ten", func(t *testing.T) {
		t.Parallel()
		pending := railRow("5", "billing", derive.GlyphDone)
		pending.Worktree = "/wt"
		var settled []reconcile.SettledTicket
		for n := 20; n > 5; n-- {
			url := "https://github.com/acme/web/issues/" + strconv.Itoa(n)
			settled = append(settled, reconcile.SettledTicket{
				Ticket: reconcile.Ticket{URL: url, Repo: "acme/web", Title: "t" + strconv.Itoa(n)},
			})
		}
		settled = append(settled, reconcile.SettledTicket{Ticket: reconcile.Ticket{URL: pending.URL, Repo: "acme/web"}})

		groups := view.BuildRailGroups([]view.Row{pending}, settled, testNow, view.RailParams{})

		done := groups[0]
		if done.Key != view.RailDone || done.Count != "16" || done.SeeAll != "/tickets?filter=done" {
			t.Errorf("done group = {%q %q %q}, want {done 16 /tickets?filter=done}", done.Key, done.Count, done.SeeAll)
		}
		wantRefs := []string{"#5", "#20", "#19", "#18", "#17", "#16", "#15", "#14", "#13", "#12"}
		if diff := cmp.Diff(wantRefs, groupRefs(groups, view.RailDone)); diff != "" {
			t.Errorf("BuildRailGroups() done refs mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("scope", func(t *testing.T) {
		t.Parallel()
		for _, tt := range []struct {
			name         string
			params       view.RailParams
			wantNeedsYou []string
			wantRunning  []string
		}{
			{"a project keeps admitted chains", acmeScope, []string{"#1", "#5"}, []string{"#2"}},
			{"a repo", view.RailParams{Repo: "other/repo"}, []string{"#1", "#3", "#5"}, []string{"#4"}},
		} {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()
				groups := view.BuildRailGroups(scopedRailRows(), nil, testNow, tt.params)

				if diff := cmp.Diff(tt.wantNeedsYou, groupRefs(groups, view.RailNeedsYou)); diff != "" {
					t.Errorf("BuildRailGroups(%+v) needs you mismatch (-want +got):\n%s", tt.params, diff)
				}
				if diff := cmp.Diff(tt.wantRunning, groupRefs(groups, view.RailRunning)); diff != "" {
					t.Errorf("BuildRailGroups(%+v) running mismatch (-want +got):\n%s", tt.params, diff)
				}
			})
		}
	})

	t.Run("links carry the project and the open session is current", func(t *testing.T) {
		t.Parallel()
		params := acmeScope
		params.Sel = "/s/acme/web/1"

		first := view.BuildRailGroups(scopedRailRows(), nil, testNow, params)[0].Rows[0]

		if first.Path != "/s/acme/web/1?project=acme" || !first.Current {
			t.Errorf("BuildRailGroups(project=acme) first row = {path %q current %t}, want the scoped path, current",
				first.Path, first.Current)
		}
	})
}

func TestRailScope(t *testing.T) {
	t.Parallel()

	project, repo := view.RailScope("http://localhost/tickets?project=acme&repo=acme/web")
	if project != "acme" || repo != "acme/web" {
		t.Errorf("RailScope(?project=acme&repo=acme/web) = %q, %q, want acme, acme/web", project, repo)
	}
}

func TestRailNavKey(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name    string
		current string
		want    string
	}{
		{name: "no page", current: "", want: "g h"},
		{name: "home", current: "/", want: "g h"},
		{name: "scoped tickets", current: "/tickets?project=acme", want: "g t"},
		{name: "a session's changes", current: "/s/acme/web/1/changes", want: "g t"},
		{name: "factory", current: "/factory", want: "g f"},
		{name: "insights with a range", current: "/insights?range=30d", want: "g i"},
		{name: "one repo", current: "/repos/acme/web", want: "g r"},
		{name: "launch", current: "/launch", want: ""},
		{name: "activity", current: "/activity", want: "g a"},
		{name: "settings with a section", current: "/settings?section=agents", want: "g s"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := view.RailNavKey(tt.current); got != tt.want {
				t.Errorf("RailNavKey(%q) = %q, want %q", tt.current, got, tt.want)
			}
		})
	}
}

func TestBuildRailGroups_unread(t *testing.T) {
	t.Parallel()
	visit := testNow.Add(-time.Hour)
	stamp := func(at time.Time) view.Age { return view.Age{Stamp: at.Format(time.RFC3339)} }
	rows := []view.Row{
		{URL: "https://github.com/acme/api/issues/1", Repo: "acme/api", Glyph: derive.GlyphRunning, Updated: stamp(testNow)},
		{
			URL: "https://github.com/acme/api/issues/2", Repo: "acme/api", Glyph: derive.GlyphRunning,
			Updated: stamp(testNow.Add(-2 * time.Hour)),
		},
	}
	groups := view.BuildRailGroups(rows, nil, testNow, view.RailParams{Visit: option.Some(visit)})
	var got []bool
	for _, g := range groups {
		for _, r := range g.Rows {
			got = append(got, r.Unread)
		}
	}
	if diff := cmp.Diff([]bool{true, false}, got); diff != "" {
		t.Errorf("rail Unread by row (-want +got):\n%s", diff)
	}
}

func TestBuildRailGroups_protected(t *testing.T) {
	t.Parallel()
	rows := []view.Row{
		{
			URL: "https://github.com/acme/api/issues/1", Repo: "acme/api", Glyph: derive.GlyphRunning,
			Protected: []reconcile.PathMatch{{Path: ".github/ci.yaml"}},
		},
		{URL: "https://github.com/acme/api/issues/2", Repo: "acme/api", Glyph: derive.GlyphRunning},
	}
	groups := view.BuildRailGroups(rows, nil, testNow, view.RailParams{})
	var got []bool
	for _, g := range groups {
		for _, r := range g.Rows {
			got = append(got, r.Protected)
		}
	}
	if diff := cmp.Diff([]bool{true, false}, got); diff != "" {
		t.Errorf("rail Protected by row (-want +got):\n%s", diff)
	}
}

func TestBuildRailGroups_alive(t *testing.T) {
	t.Parallel()
	rows := []view.Row{
		{URL: "https://github.com/acme/api/issues/1", Repo: "acme/api", Glyph: derive.GlyphRunning},
		{URL: "https://github.com/acme/api/issues/2", Repo: "acme/api", Glyph: derive.GlyphReady},
	}
	var got []bool
	for _, g := range view.BuildRailGroups(rows, nil, testNow, view.RailParams{}) {
		for _, r := range g.Rows {
			got = append(got, r.Alive)
		}
	}
	if diff := cmp.Diff([]bool{true, false}, got); diff != "" {
		t.Errorf("rail Alive by row (-want +got):\n%s", diff)
	}
}
