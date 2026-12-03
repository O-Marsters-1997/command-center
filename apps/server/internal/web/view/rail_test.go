package view_test

import (
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/transcripts"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/viewkit"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/web/view"
)

var testNow = time.Date(2026, 8, 20, 12, 0, 0, 0, time.UTC)

var equateRows = cmp.Options{
	cmpopts.EquateComparable(option.Option[derive.IntentStatus]{}),
	cmpopts.EquateComparable(option.Option[view.Age]{}),
	cmp.AllowUnexported(option.Option[transcripts.LogLine]{}),
}

func railRow(n, feature string, glyph derive.GlyphWord) view.Row {
	return view.Row{
		URL: "sandbox://" + n, Repo: "repo", Feature: feature, Glyph: glyph, Verbs: []derive.Verb{derive.VerbReRun},
	}
}

func refs(items []view.RailItem) []string {
	var out []string
	for _, it := range items {
		out = append(out, it.Ref)
	}
	return out
}

func workingByFeature(rail view.Rail) map[string][]string {
	working := map[string][]string{}
	for _, f := range rail.Features {
		working[f.Name] = refs(f.Working)
	}
	return working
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

func searchRows() []view.Row {
	rows := []view.Row{
		railRow("12", "billing", derive.GlyphFailed),
		railRow("2", "billing", derive.GlyphRunning),
		railRow("3", "billing", derive.GlyphRunning),
		railRow("40", "checkout", derive.GlyphRunning),
		railRow("5", "checkout", derive.GlyphDone),
	}
	rows[0].Title = "Fix invoice rounding"
	rows[1].Title = "Add tax lines"
	rows[2].Title = "Refund flow"
	rows[3].Title = "Cart totals"
	rows[4].Title = "Old thing"
	rows[4].Worktree = "/wt"
	rows[3].Repo = "web"
	return rows
}

var acmeScope = view.RailParams{Project: "acme", ProjectRepos: []string{"acme/web", "acme/api"}}

func TestBuildRail(t *testing.T) {
	t.Parallel()

	t.Run("a row's intent replaces its glyph and word", func(t *testing.T) {
		t.Parallel()
		at := testNow
		intent := func(rec derive.IntentRecord) option.Option[derive.IntentStatus] {
			return option.Some(derive.StatusOf(rec, option.None[derive.RunSummary](), testNow))
		}
		queued := derive.IntentRecord{ID: 1, Verb: derive.VerbResolve, At: at}
		running := queued
		running.ConsumedAt, running.Run = option.Some(at), option.Some(derive.RunID(3))
		failed := queued
		failed.ConsumedAt, failed.FinishedAt = option.Some(at), option.Some(at)
		failed.Outcome, failed.Detail = derive.IntentFailed, "no conflict is recorded"

		tests := []struct {
			name       string
			rec        derive.IntentRecord
			wantGlyph  derive.GlyphWord
			wantLabel  string
			wantDetail string
		}{
			{"queued", queued, derive.GlyphPending, "Resolve conflict queued", ""},
			{"running", running, derive.GlyphRunning, "Resolving…", ""},
			{"failed", failed, derive.GlyphFailed, "Resolve conflict failed", "no conflict is recorded"},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()
				row := railRow("1", "billing", derive.GlyphAttention)
				row.Intent = intent(tt.rec)
				got := view.BuildRail([]view.Row{row}, testNow, view.RailParams{}).NeedsYou[0]
				if got.Glyph != tt.wantGlyph || got.Label != tt.wantLabel || got.Detail != tt.wantDetail {
					t.Errorf("BuildRail() item = glyph %q label %q detail %q, want %q %q %q",
						got.Glyph, got.Label, got.Detail, tt.wantGlyph, tt.wantLabel, tt.wantDetail)
				}
			})
		}
	})

	t.Run("groups by attention", func(t *testing.T) {
		t.Parallel()
		rows := []view.Row{
			railRow("12", "billing", derive.GlyphAttention),
			railRow("1", "billing", derive.GlyphFailed),
			railRow("2", "billing", derive.GlyphRunning),
			railRow("6", "billing", derive.GlyphPending),
			railRow("11", "billing", derive.GlyphChecking),
			railRow("7", "billing", derive.GlyphReady),
			railRow("8", "billing", derive.GlyphBlocked),
			railRow("9", "billing", derive.GlyphBlocked),
			railRow("5", "billing", derive.GlyphDone),
			railRow("20", "idle", derive.GlyphReady),
			railRow("21", "idle", derive.GlyphDone),
			railRow("30", "", derive.GlyphRunning),
		}
		rows[len(rows)-3].Worktree = "/wt"
		rows[8].Worktree = "/wt"

		rail := view.BuildRail(rows, testNow, view.RailParams{Closed: []string{"feature:idle"}})

		if diff := cmp.Diff([]string{"#1", "#12"}, refs(rail.NeedsYou)); diff != "" {
			t.Errorf("BuildRail().NeedsYou mismatch (-want +got):\n%s", diff)
		}
		wantWorking := map[string][]string{"billing": {"#2"}, "repo": {"#30"}}
		if diff := cmp.Diff(wantWorking, workingByFeature(rail)); diff != "" {
			t.Errorf("BuildRail() working by feature mismatch (-want +got):\n%s", diff)
		}
		billing := rail.Features[0]
		if diff := cmp.Diff([]string{"#6", "#11"}, refs(billing.Waiting)); diff != "" {
			t.Errorf("billing.Waiting mismatch (-want +got):\n%s", diff)
		}
		if billing.Blocked != 2 || billing.Ready != 1 {
			t.Errorf("billing blocked, ready = %d, %d, want 2, 1", billing.Blocked, billing.Ready)
		}
		if !billing.Open {
			t.Error("BuildRail(closed=feature:idle) billing.Open = false, want true")
		}
		if diff := cmp.Diff([]string{"#5"}, refs(rail.Settled.Items)); diff != "" {
			t.Errorf("BuildRail().Settled mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("names the project on a card and marks each feature once", func(t *testing.T) {
		t.Parallel()
		acme := railRow("1", "Billing", derive.GlyphFailed)
		acme.Repo, acme.Project, acme.ProjectHue = "acme/web", "acme", 1
		loose := railRow("2", "Billing", derive.GlyphRunning)
		loose.Repo = "olly/job-scraper"
		second := railRow("3", "Billing", derive.GlyphRunning)
		second.Repo, second.Project, second.ProjectHue = "acme/api", "acme", 1
		other := railRow("4", "Billing", derive.GlyphRunning)
		other.Repo, other.Project, other.ProjectHue = "beta/web", "beta", 2

		rail := view.BuildRail([]view.Row{acme, loose, second, other}, testNow, view.RailParams{})

		card := rail.NeedsYou[0]
		if got, want := card.Feature+" "+card.Ref, "Billing #1"; got != want {
			t.Errorf("BuildRail() card feature and ref = %q, want %q", got, want)
		}
		if got, want := card.Project, (viewkit.ProjectMark{Name: "acme", Hue: 1}); got != want {
			t.Errorf("BuildRail() card.Project = %v, want %v", got, want)
		}
		wantMarks := []viewkit.ProjectMark{{Name: "acme", Hue: 1}, {Name: "beta", Hue: 2}}
		if diff := cmp.Diff(wantMarks, rail.Features[0].Marks); diff != "" {
			t.Errorf("BuildRail() Billing marks mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("a loose repo card has no mark", func(t *testing.T) {
		t.Parallel()
		row := railRow("5", "", derive.GlyphFailed)
		row.Repo = "olly/job-scraper"

		card := view.BuildRail([]view.Row{row}, testNow, view.RailParams{}).NeedsYou[0]

		if card.Feature != "olly/job-scraper" || card.Ref != "#5" || card.Project != (viewkit.ProjectMark{}) {
			t.Errorf("BuildRail(loose) card = {%q %q %v}, want {olly/job-scraper #5 no mark}",
				card.Feature, card.Ref, card.Project)
		}
	})

	t.Run("awaiting input", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
			name      string
			verbs     []derive.Verb
			wantReply bool
			wantVerb  derive.Verb
		}{
			{name: "a reply replaces the verb", verbs: []derive.Verb{derive.VerbFollowUp, derive.VerbReRun}, wantReply: true},
			{name: "no follow-up keeps the verb", verbs: []derive.Verb{derive.VerbReRun}, wantVerb: derive.VerbReRun},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()
				row := railRow("3", "billing", derive.GlyphAttention)
				row.State = derive.AwaitingInput
				row.Detail = "Which database?"
				row.Verbs = tt.verbs

				card := view.BuildRail([]view.Row{row}, testNow, view.RailParams{}).NeedsYou[0]

				if card.Reply != tt.wantReply || card.Verb != tt.wantVerb || card.Detail != row.Detail {
					t.Errorf("BuildRail(%v) card = {Reply: %v, Verb: %q, Detail: %q}, want {%v %q %q}",
						tt.verbs, card.Reply, card.Verb, card.Detail, tt.wantReply, tt.wantVerb, row.Detail)
				}
			})
		}
	})

	t.Run("carries the age and last line, except on a reply card", func(t *testing.T) {
		t.Parallel()
		updated := view.Age{Age: "2m", Stamp: "2026-08-20T11:58:00Z"}
		failed := railRow("1", "billing", derive.GlyphFailed)
		failed.Updated, failed.Last = updated, "Tests are red."
		asked := railRow("2", "billing", derive.GlyphAttention)
		asked.State, asked.Detail = derive.AwaitingInput, "Which database?"
		asked.Verbs = []derive.Verb{derive.VerbFollowUp}
		asked.Updated, asked.Last = updated, "Which database?"

		cards := view.BuildRail([]view.Row{failed, asked}, testNow, view.RailParams{}).NeedsYou

		got := map[string]view.RailItem{}
		for _, c := range cards {
			got[c.Ref] = c
		}
		if c := got["#1"]; c.Updated != updated || c.Last != "Tests are red." {
			t.Errorf("BuildRail() #1 = {%v %q}, want {%v %q}", c.Updated, c.Last, updated, "Tests are red.")
		}
		if c := got["#2"]; c.Updated != updated || c.Last != "" {
			t.Errorf("BuildRail() #2 = {%v %q}, want the age and no last line", c.Updated, c.Last)
		}
	})

	t.Run("verb feedback", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
			name        string
			pending     []derive.Verb
			refusal     string
			wantListed  bool
			wantRefusal string
		}{
			{name: "idle", wantListed: true},
			{name: "queued", pending: []derive.Verb{derive.VerbRemoveWorktree}},
			{name: "another verb queued", pending: []derive.Verb{derive.VerbReRun}, wantListed: true},
			{
				name: "refused", refusal: "worktree removal refused: worktree is dirty", wantListed: true,
				wantRefusal: "worktree removal refused: worktree is dirty",
			},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()
				row := railRow("5", "billing", derive.GlyphDone)
				row.Worktree = "/wt"
				row.Verbs = []derive.Verb{derive.VerbRemoveWorktree}
				row.PendingVerbs = tt.pending
				row.Refusal = tt.refusal

				items := view.BuildRail([]view.Row{row}, testNow, view.RailParams{}).Settled.Items

				if (len(items) == 1) != tt.wantListed {
					t.Fatalf("BuildRail().Settled.Items = %d rows, want listed %v", len(items), tt.wantListed)
				}
				if tt.wantListed && items[0].Refusal != tt.wantRefusal {
					t.Errorf("BuildRail() Refusal = %q, want %q", items[0].Refusal, tt.wantRefusal)
				}
			})
		}
	})

	t.Run("scope", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
			name         string
			params       view.RailParams
			wantNeedsYou []string
			wantWorking  map[string][]string
		}{
			{
				name:         "a project keeps admitted chains",
				params:       acmeScope,
				wantNeedsYou: []string{"#1", "#5"},
				wantWorking:  map[string][]string{"checkout": {"#2"}},
			},
			{
				name:         "a repo",
				params:       view.RailParams{Repo: "other/repo"},
				wantNeedsYou: []string{"#1", "#3", "#5"},
				wantWorking:  map[string][]string{"billing": {"#4"}},
			},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()
				rail := view.BuildRail(scopedRailRows(), testNow, tt.params)

				if diff := cmp.Diff(tt.wantNeedsYou, refs(rail.NeedsYou)); diff != "" {
					t.Errorf("BuildRail(%+v).NeedsYou mismatch (-want +got):\n%s", tt.params, diff)
				}
				if diff := cmp.Diff(tt.wantWorking, workingByFeature(rail)); diff != "" {
					t.Errorf("BuildRail(%+v) working by feature mismatch (-want +got):\n%s", tt.params, diff)
				}
			})
		}
	})

	t.Run("links carry the project", func(t *testing.T) {
		t.Parallel()
		rail := view.BuildRail(scopedRailRows(), testNow, acmeScope)

		if got, want := rail.NeedsYou[0].Path, "/s/acme/web/1?project=acme"; got != want {
			t.Errorf("BuildRail(project=acme) card.Path = %q, want %q", got, want)
		}
	})

	t.Run("a query narrows each section", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
			name     string
			query    string
			needsYou []string
			working  map[string][]string
			settled  []string
		}{
			{
				name:     "all",
				needsYou: []string{"#12"},
				working:  map[string][]string{"billing": {"#2", "#3"}, "checkout": {"#40"}},
				settled:  []string{"#5"},
			},
			{name: "issue reference", query: "#12", needsYou: []string{"#12"}},
			{name: "issue number", query: "12", needsYou: []string{"#12"}},
			{name: "case insensitive", query: "INVOICE", needsYou: []string{"#12"}},
			{name: "repo", query: "web", working: map[string][]string{"checkout": {"#40"}}},
			{
				name: "feature", query: "billing", needsYou: []string{"#12"},
				working: map[string][]string{"billing": {"#2", "#3"}},
			},
			{name: "title", query: "refund", working: map[string][]string{"billing": {"#3"}}},
			{name: "multiple terms", query: "billing refund", working: map[string][]string{"billing": {"#3"}}},
			{name: "no match", query: "refund cart"},
			{name: "settled", query: "old", settled: []string{"#5"}},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()
				rail := view.BuildRail(searchRows(), testNow, view.RailParams{Query: tt.query})

				if diff := cmp.Diff(tt.needsYou, refs(rail.NeedsYou)); diff != "" {
					t.Errorf("BuildRail(%q).NeedsYou mismatch (-want +got):\n%s", tt.query, diff)
				}
				if diff := cmp.Diff(tt.working, workingByFeature(rail), cmpopts.EquateEmpty()); diff != "" {
					t.Errorf("BuildRail(%q) working by feature mismatch (-want +got):\n%s", tt.query, diff)
				}
				if diff := cmp.Diff(tt.settled, refs(rail.Settled.Items)); diff != "" {
					t.Errorf("BuildRail(%q).Settled mismatch (-want +got):\n%s", tt.query, diff)
				}
			})
		}
	})

	t.Run("a query keeps a matching waiting ticket", func(t *testing.T) {
		t.Parallel()
		queued := railRow("7", "billing", derive.GlyphPending)
		queued.Title = "Retry webhooks"

		rail := view.BuildRail(append(searchRows(), queued), testNow, view.RailParams{Query: "webhooks"})

		if len(rail.Features) != 1 || len(rail.Features[0].Working) != 0 {
			t.Fatalf("BuildRail(webhooks).Features = %+v, want billing with only #7 waiting", rail.Features)
		}
		if diff := cmp.Diff([]string{"#7"}, refs(rail.Features[0].Waiting)); diff != "" {
			t.Errorf("BuildRail(webhooks) billing.Waiting mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("a settled item carries its merged PR's URL", func(t *testing.T) {
		t.Parallel()
		row := railRow("5", "billing", derive.GlyphDone)
		row.Worktree, row.PRURL = "/wt", "https://github.com/acme/web/pull/5"

		rail := view.BuildRail([]view.Row{row}, testNow, view.RailParams{})

		if len(rail.Settled.Items) != 1 || rail.Settled.Items[0].PRURL != row.PRURL {
			t.Errorf("BuildRail().Settled.Items = %+v, want one item with PRURL %q", rail.Settled.Items, row.PRURL)
		}
	})

	t.Run("survivors are forced open only under a query", func(t *testing.T) {
		t.Parallel()
		closed := []string{"feature:billing", "settled"}
		tests := []struct {
			query    string
			wantOpen bool
		}{
			{query: "", wantOpen: false},
			{query: "billing", wantOpen: true},
		}
		for _, tt := range tests {
			t.Run(tt.query, func(t *testing.T) {
				t.Parallel()
				rail := view.BuildRail(searchRows(), testNow, view.RailParams{Query: tt.query, Closed: closed})

				if rail.Query != tt.query || rail.Features[0].Open != tt.wantOpen || rail.Settled.Open != tt.wantOpen {
					t.Errorf("BuildRail(%q) = {Query: %q, feature open: %v, settled open: %v}, want {%q %v %v}",
						tt.query, rail.Query, rail.Features[0].Open, rail.Settled.Open, tt.query, tt.wantOpen, tt.wantOpen)
				}
			})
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
		{name: "no page", current: "", want: "g t"},
		{name: "home", current: "/", want: "g t"},
		{name: "scoped tickets", current: "/tickets?project=acme", want: "g t"},
		{name: "a session's changes", current: "/s/acme/web/1/changes", want: "g t"},
		{name: "factory", current: "/factory", want: "g f"},
		{name: "insights with a range", current: "/insights?range=30d", want: "g i"},
		{name: "one repo", current: "/repos/acme/web", want: "g r"},
		{name: "launch", current: "/launch", want: "c"},
		{name: "activity", current: "/activity", want: ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := view.RailNavKey(tt.current); got != tt.want {
				t.Errorf("RailNavKey(%q) = %q, want %q", tt.current, got, tt.want)
			}
		})
	}
}
