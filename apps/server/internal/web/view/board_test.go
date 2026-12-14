package view_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/web/view"
)

func TestWaveLine(t *testing.T) {
	t.Parallel()

	done := view.WaveView{Glyph: derive.GlyphDone}
	open := view.WaveView{Glyph: derive.GlyphBlocked}
	tests := []struct {
		name  string
		waves []view.WaveView
		want  string
	}{
		{"none", nil, ""},
		{"first unfinished wave", []view.WaveView{done, open, open}, "Wave 2 of 3"},
		{"all done stays on the last", []view.WaveView{done, done}, "Wave 2 of 2"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := view.WaveLine(tt.waves); got != tt.want {
				t.Errorf("WaveLine() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestFeatureChoices(t *testing.T) {
	t.Parallel()

	all := []view.FeatureProgress{{Name: "billing"}, {Name: "zeta"}}

	got := view.FeatureChoices(all, "health", 3, 100, 3)

	var names []string
	for _, f := range got {
		names = append(names, f.Name)
	}
	if diff := cmp.Diff([]string{"billing", "health", "zeta"}, names); diff != "" {
		t.Errorf("FeatureChoices() names mismatch (-want +got):\n%s", diff)
	}
}

func TestRow_ShowQueuedSpawn(t *testing.T) {
	t.Parallel()

	queued := func(verb derive.Verb) option.Option[derive.IntentStatus] {
		rec := derive.IntentRecord{ID: 1, Verb: verb, At: testNow}
		return option.Some(derive.StatusOf(rec, option.None[derive.RunSummary](), testNow))
	}
	tests := []struct {
		name       string
		verb       derive.Verb
		wantGlyph  derive.GlyphWord
		wantLabel  string
		wantGroup  string
		wantQueued bool
	}{
		{"re-run leaves needs you", derive.VerbReRun, derive.GlyphPending, "Re-run queued", derive.GroupInFlight, true},
		{"other verbs keep the state", derive.VerbRetryPush, derive.GlyphFailed, "Failed", derive.GroupNeedsYou, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			row := view.Row{Glyph: derive.GlyphFailed, Label: "Failed", Detail: "no commits", Intent: queued(tt.verb)}
			row.ShowQueuedSpawn()
			group, _ := derive.RailGroup(row.Glyph)
			if row.Glyph != tt.wantGlyph || row.Label != tt.wantLabel || group != tt.wantGroup {
				t.Errorf("row = glyph %q label %q group %q, want %q %q %q",
					row.Glyph, row.Label, group, tt.wantGlyph, tt.wantLabel, tt.wantGroup)
			}
			if row.Queued != tt.wantQueued {
				t.Errorf("Queued = %v, want %v", row.Queued, tt.wantQueued)
			}
			if tt.wantQueued && row.Detail != "" {
				t.Errorf("Detail = %q, want it cleared", row.Detail)
			}
		})
	}
}

func groupURLs(groups []view.Group) [][]string {
	out := [][]string{}
	for _, g := range groups {
		var urls []string
		if g.Root.IsSome() {
			urls = append(urls, g.Root.Unwrap().URL)
		}
		for _, child := range g.Children {
			urls = append(urls, child.URL)
		}
		out = append(out, urls)
	}
	return out
}

func TestFilterGroupsByRepo(t *testing.T) {
	t.Parallel()

	groups := []view.Group{
		{Root: option.Some(view.Row{URL: "root", Repo: "repo"}), Children: []view.Row{{URL: "child", Repo: "services"}}},
		{Children: []view.Row{{URL: "unrelated", Repo: "other"}}},
	}
	tests := []struct {
		repo string
		want [][]string
	}{
		{repo: "", want: [][]string{{"root", "child"}, {"unrelated"}}},
		{repo: "repo", want: [][]string{{"root", "child"}}},
		{repo: "services", want: [][]string{{"root", "child"}}},
		{repo: "other", want: [][]string{{"unrelated"}}},
		{repo: "absent", want: [][]string{}},
	}
	for _, tt := range tests {
		t.Run(tt.repo, func(t *testing.T) {
			t.Parallel()
			if diff := cmp.Diff(tt.want, groupURLs(view.FilterGroupsByRepo(groups, tt.repo))); diff != "" {
				t.Errorf("FilterGroupsByRepo(%q) mismatch (-want +got):\n%s", tt.repo, diff)
			}
		})
	}
}

func TestFilterGroupsByFeature(t *testing.T) {
	t.Parallel()

	groups := []view.Group{
		{
			Root:     option.Some(view.Row{URL: "root", Repo: "repo", Feature: "board-scope"}),
			Children: []view.Row{{URL: "child", Repo: "services", Feature: "sqlc-migration"}},
		},
		{Children: []view.Row{{URL: "unrelated", Repo: "repo", Feature: "other"}}},
	}
	tests := []struct {
		name    string
		feature string
		want    [][]string
	}{
		{name: "blank is unscoped", want: [][]string{{"root", "child"}, {"unrelated"}}},
		{name: "a root admits its group whole", feature: "board-scope", want: [][]string{{"root", "child"}}},
		{name: "a child admits its group whole", feature: "sqlc-migration", want: [][]string{{"root", "child"}}},
		{name: "an unrelated group alone", feature: "other", want: [][]string{{"unrelated"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if diff := cmp.Diff(tt.want, groupURLs(view.FilterGroupsByFeature(groups, tt.feature))); diff != "" {
				t.Errorf("FilterGroupsByFeature(%q) mismatch (-want +got):\n%s", tt.feature, diff)
			}
		})
	}

	t.Run("composes with the repo filter, neither overriding the other", func(t *testing.T) {
		t.Parallel()
		flat := []view.Group{
			{Children: []view.Row{{URL: "root", Repo: "repo", Feature: "board-scope"}}},
			{Children: []view.Row{{URL: "other", Repo: "services", Feature: "sqlc-migration"}}},
		}
		for feature, want := range map[string][][]string{"board-scope": {{"root"}}, "sqlc-migration": {}} {
			got := groupURLs(view.FilterGroupsByFeature(view.FilterGroupsByRepo(flat, "repo"), feature))
			if diff := cmp.Diff(want, got); diff != "" {
				t.Errorf("FilterGroupsByFeature(FilterGroupsByRepo(repo), %q) mismatch (-want +got):\n%s", feature, diff)
			}
		}
	})
}

func TestFilterGroupsByProject(t *testing.T) {
	t.Parallel()

	web := view.Row{URL: "web", Repo: "acme/web"}
	api := view.Row{URL: "api", Repo: "acme/api"}
	elsewhere := view.Row{URL: "elsewhere", Repo: "other/repo"}
	groups := []view.Group{
		{Root: option.Some(web), Children: []view.Row{elsewhere}},
		{Root: option.Some(elsewhere), Children: []view.Row{api}},
		{Root: option.Some(elsewhere), Children: []view.Row{{URL: "x", Repo: "other/repo"}}},
	}

	got := groupURLs(view.FilterGroupsByProject(groups, []string{"acme/web", "acme/api"}))
	want := [][]string{{"web", "elsewhere"}, {"elsewhere", "api"}}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("FilterGroupsByProject(acme) mismatch (-want +got):\n%s", diff)
	}
}

func TestDetailOf(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name, reason, want string
	}{
		{"one blocker", "blocked by sandbox://PLA-40, not yet merged", "blocked by #PLA-40, not yet merged"},
		{
			"an issue url",
			"waiting on https://github.com/o/r/issues/12: its pull request was closed",
			"waiting on #12: its pull request was closed",
		},
		{"several blockers", "waiting on 2 blockers: sandbox://A-1, sandbox://A-2", "waiting on 2 blockers: #A-1, #A-2"},
		{
			"a log path",
			"no commits after this run's baseline; log at /home/o/.cc/runs/7.log",
			"no commits after this run's baseline",
		},
		{"plain prose", "Which database?", "Which database?"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := view.DetailOf(tt.reason); got != tt.want {
				t.Errorf("DetailOf(%q) = %q, want %q", tt.reason, got, tt.want)
			}
		})
	}
}

func TestSortedChecks_wordAndAttempt(t *testing.T) {
	t.Parallel()
	got := view.SortedChecks(map[string]derive.CheckState{
		"lint": {Status: "COMPLETED", Conclusion: "SUCCESS", Attempt: 2},
		"test": {Status: "COMPLETED", Conclusion: "FAILURE", Attempt: 1},
		"web":  {Status: "IN_PROGRESS"},
	})
	want := []string{"lint Passed Rerun", "test Failed Run 1", "web Running "}
	var lines []string
	for _, c := range got {
		lines = append(lines, c.Name+" "+c.Word+" "+c.AttemptLabel)
	}
	if diff := cmp.Diff(want, lines); diff != "" {
		t.Errorf("SortedChecks word and attempt (-want +got):\n%s", diff)
	}
}

func TestPRStateLabel(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		pr   derive.PR
		want string
	}{
		{"no PR", derive.PR{}, ""},
		{"draft", derive.PR{State: derive.Open, IsDraft: true}, "Open · draft"},
		{"open", derive.PR{State: derive.Open}, "Open"},
		{"merged", derive.PR{State: derive.Merged}, "Merged"},
		{"closed", derive.PR{State: derive.Closed}, "Closed"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := view.PRStateLabel(tt.pr); got != tt.want {
				t.Errorf("PRStateLabel(%s) = %q, want %q", tt.name, got, tt.want)
			}
		})
	}
}

func TestWeekShare(t *testing.T) {
	t.Parallel()
	if got := view.WeekShare(0); got != "" {
		t.Errorf("WeekShare(0) = %q, want empty", got)
	}
	if got := view.WeekShare(6); got == "" {
		t.Error("WeekShare(6) is empty, want a share")
	}
}
