package view_test

import (
	"net/url"
	"regexp"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/viewkit"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/web/view"
)

func scopeRows() []view.Row {
	return []view.Row{
		{Project: "beta", Feature: "project:zeta", Repo: "api", State: derive.PRMerged},
		{Project: "Acme", Feature: "project:alpha", Repo: "web", State: derive.PRMerged},
		{Project: "Acme", Feature: "project:alpha", Repo: "web"},
		{Project: "Acme", Feature: "project:Beta", Repo: "api"},
		{Project: "Acme", Repo: "api"},
		{Repo: "loose"},
	}
}

func TestBuildScopeBar(t *testing.T) {
	t.Parallel()

	acme := viewkit.ProjectMark{Name: "Acme"}
	beta := viewkit.ProjectMark{Name: "beta"}
	tests := []struct {
		name  string
		query string
		want  view.ScopeBar
	}{
		{
			name: "unscoped",
			want: view.ScopeBar{
				AllProjects: viewkit.ScopeTab{Label: "All projects", Path: "/factory", Count: 4, Current: true},
				Projects: []viewkit.ScopeTab{
					{Label: "Acme", Path: "/factory?project=Acme", Count: 3, Mark: acme},
					{Label: "beta", Path: "/factory?project=beta", Mark: beta},
				},
				Features: []viewkit.ScopeTab{
					{Label: "alpha", Path: "/factory?feature=project%3Aalpha", Count: 1, Mark: acme},
					{Label: "Beta", Path: "/factory?feature=project%3ABeta", Count: 1, Mark: acme},
					{Label: "zeta", Path: "/factory?feature=project%3Azeta", Mark: beta},
				},
				Repos: []viewkit.ScopeTab{
					{Label: "api", Path: "/factory?repo=api", Count: 2, Mark: beta},
					{Label: "loose", Path: "/factory?repo=loose", Count: 1},
					{Label: "web", Path: "/factory?repo=web", Count: 1, Mark: acme},
				},
			},
		},
		{
			name:  "project narrows features and repos, empty params dropped",
			query: "project=beta&feature=&closed=x",
			want: view.ScopeBar{
				AllProjects: viewkit.ScopeTab{Label: "All projects", Path: "/factory", Count: 4},
				Projects: []viewkit.ScopeTab{
					{Label: "Acme", Path: "/factory?project=Acme", Count: 3, Mark: acme},
					{Label: "beta", Path: "/factory", Current: true, Mark: beta},
				},
				Features: []viewkit.ScopeTab{
					{Label: "zeta", Path: "/factory?closed=x&feature=project%3Azeta&project=beta", Mark: beta},
				},
				Repos: []viewkit.ScopeTab{
					{Label: "api", Path: "/factory?closed=x&project=beta&repo=api", Mark: beta},
				},
			},
		},
		{
			name:  "current feature and repo each remove only their own param",
			query: "project=Acme&feature=project:alpha&repo=web",
			want: view.ScopeBar{
				AllProjects: viewkit.ScopeTab{Label: "All projects", Path: "/factory", Count: 4},
				Projects: []viewkit.ScopeTab{
					{Label: "Acme", Path: "/factory", Count: 3, Current: true, Mark: acme},
					{Label: "beta", Path: "/factory?project=beta", Mark: beta},
				},
				Features: []viewkit.ScopeTab{
					{Label: "alpha", Path: "/factory?project=Acme&repo=web", Count: 1, Current: true, Mark: acme},
					{Label: "Beta", Path: "/factory?feature=project%3ABeta&project=Acme&repo=web", Count: 1, Mark: acme},
				},
				Repos: []viewkit.ScopeTab{
					{Label: "api", Path: "/factory?feature=project%3Aalpha&project=Acme&repo=api", Count: 2, Mark: acme},
					{Label: "web", Path: "/factory?feature=project%3Aalpha&project=Acme", Count: 1, Current: true, Mark: acme},
				},
				Clear: "/factory?project=Acme",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			q, err := url.ParseQuery(tt.query)
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tt.want, view.BuildScopeBar(scopeRows(), q)); diff != "" {
				t.Errorf("BuildScopeBar mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestCard_TransitionName(t *testing.T) {
	t.Parallel()
	ident := regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_-]*$`)
	a := view.Card{Row: view.Row{URL: "sandbox://PLA-1"}}.TransitionName()
	b := view.Card{Row: view.Row{URL: "sandbox://PLA-2"}}.TransitionName()
	if a == b {
		t.Errorf("TransitionName() = %q for two tickets, want distinct", a)
	}
	for _, name := range []string{a, b} {
		if !ident.MatchString(name) {
			t.Errorf("TransitionName() = %q, want a CSS ident", name)
		}
	}
}

func TestBuildQueue(t *testing.T) {
	t.Parallel()

	row := func(n string, alive bool) view.Row { return view.Row{URL: "sandbox://CC-" + n, Alive: alive} }
	rows := []view.Row{row("1", false), row("2", false), row("3", false), row("4", true)}
	order := []derive.TicketURL{"sandbox://CC-3", "sandbox://CC-4", "sandbox://CC-1", "sandbox://CC-9"}

	type got struct {
		URL  string
		Pos  int
		Line string
	}
	tests := []struct {
		name   string
		free   int
		paused bool
		want   []got
	}{
		{
			name: "follows the launch order and the free slots take the first rows",
			free: 1,
			want: []got{
				{"sandbox://CC-3", 1, "Takes the free slot next"},
				{"sandbox://CC-1", 2, "Waits for a free slot"},
			},
		},
		{
			name:   "paused rows say so",
			free:   1,
			paused: true,
			want: []got{
				{"sandbox://CC-3", 1, "Held while launching is paused"},
				{"sandbox://CC-1", 2, "Held while launching is paused"},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var gotRows []got
			for _, q := range view.BuildQueue(order, rows, tt.free, tt.paused) {
				gotRows = append(gotRows, got{q.Row.URL, q.Pos, q.Line})
			}
			if diff := cmp.Diff(tt.want, gotRows); diff != "" {
				t.Errorf("BuildQueue() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestFactoryWaves(t *testing.T) {
	t.Parallel()

	type ticket struct {
		n         string
		blockedBy []string
		state     derive.State
		row       view.Row
	}
	build := func(tickets []ticket) (derive.Snapshot, []view.Row) {
		var snap derive.Snapshot
		var rows []view.Row
		for _, tk := range tickets {
			url := derive.TicketURL("sandbox://F-" + tk.n)
			var blockers []derive.TicketURL
			for _, b := range tk.blockedBy {
				blockers = append(blockers, derive.TicketURL("sandbox://F-"+b))
			}
			snap.Entries = append(snap.Entries, derive.Entry{
				Ticket: derive.Ticket{URL: url, Feature: "f", BlockedBy: blockers}, State: tk.state,
			})
			row := tk.row
			row.URL, row.Feature, row.State = string(url), "f", tk.state
			rows = append(rows, row)
		}
		return snap, rows
	}
	type chip struct {
		Glyph derive.GlyphWord
		Line  string
	}
	tests := []struct {
		name     string
		tickets  []ticket
		wantChip []chip
		wantNext string
	}{
		{
			name: "a wave with a ticket that needs you says so and the blocked wave names its unlock",
			tickets: []ticket{
				{n: "1", state: derive.AwaitingInput, row: view.Row{Glyph: derive.GlyphAttention, Alive: true}},
				{n: "2", state: derive.Running, row: view.Row{Glyph: derive.GlyphRunning, Alive: true}},
				{n: "3", blockedBy: []string{"1"}, state: derive.Blocked, row: view.Row{Glyph: derive.GlyphBlocked}},
			},
			wantChip: []chip{
				{derive.GlyphAttention, "1 needs you, 1 running"},
				{derive.GlyphBlocked, "1 blocked"},
			},
			wantNext: "Wave 2 unlocks when #F-1 merges.",
		},
		{
			name: "the last wave waits on nothing",
			tickets: []ticket{
				{n: "1", state: derive.PRMerged, row: view.Row{Glyph: derive.GlyphDone}},
				{
					n: "2", blockedBy: []string{"1"}, state: derive.ReviewMe,
					row: view.Row{Glyph: derive.GlyphAttention, Stage: derive.StageReview},
				},
			},
			wantChip: []chip{
				{derive.GlyphDone, "merged"},
				{derive.GlyphAttention, "1 to review"},
			},
			wantNext: "Nothing left waiting; merging the rest finishes the feature.",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			snap, rows := build(tt.tickets)
			got := view.FactoryWaves(snap, rows)
			if len(got) != 1 {
				t.Fatalf("FactoryWaves() returned %d features, want 1", len(got))
			}
			var chips []chip
			for _, w := range got[0].Waves {
				chips = append(chips, chip{w.Glyph, w.Line})
			}
			if diff := cmp.Diff(tt.wantChip, chips); diff != "" {
				t.Errorf("FactoryWaves() chips mismatch (-want +got):\n%s", diff)
			}
			if got[0].Next != tt.wantNext {
				t.Errorf("FactoryWaves() next = %q, want %q", got[0].Next, tt.wantNext)
			}
		})
	}
}

func TestFactoryKPIs(t *testing.T) {
	t.Parallel()

	rows := []view.Row{
		{Project: "a", Alive: true},
		{Project: "b", Alive: true},
		{Glyph: derive.GlyphReady},
		{Glyph: derive.GlyphReady},
	}
	queue := []view.QueueRow{{Row: view.Row{Glyph: derive.GlyphBlocked}}}
	slots := view.Slots{Free: 1, Running: rows[:2]}
	limit := view.Limit{Value: "62%", Reset: "Resets in 1h 48m"}
	got := view.FactoryKPIs(slots, queue, derive.Load{Agents: 2}, derive.Caps{Agents: 3}, limit, rows)
	want := []view.FactoryKPI{
		{Label: "Slots in use", Value: "2 of 3", Sub: "1 free"},
		{Label: "Agents working", Value: "2", Sub: "across 2 projects"},
		{Label: "Ready", Value: "2", Sub: "1 fit now"},
		{Label: "Armed", Value: "1", Sub: "launches on unlock"},
		{Label: "Five-hour", Value: "62%", Sub: "Resets in 1h 48m"},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("FactoryKPIs() mismatch (-want +got):\n%s", diff)
	}
}

func inStage(stamp string) option.Option[view.Age] {
	return option.Some(view.Age{Age: "1h", Stamp: stamp})
}

func floorColumn(t *testing.T, columns []view.Column, stage derive.Stage) view.Column {
	t.Helper()
	for _, c := range columns {
		if c.Stage == stage {
			return c
		}
	}
	t.Fatalf("no %s column", stage)
	return view.Column{}
}

func floorColumns(rows []view.Row) []view.Column {
	lanes, _ := view.BuildFloor(rows, view.FactoryParams{})
	return lanes[0].Columns
}

func TestBuildFloor(t *testing.T) {
	t.Parallel()

	t.Run("flagged cards sort first and review cards are never flagged", func(t *testing.T) {
		t.Parallel()
		rows := []view.Row{
			{URL: "sandbox://A-1", Stage: derive.StageWorking, Glyph: derive.GlyphRunning},
			{URL: "sandbox://A-2", Stage: derive.StageWorking, Glyph: derive.GlyphFailed},
			{URL: "sandbox://R-1", Stage: derive.StageReview, Glyph: derive.GlyphAttention},
		}
		columns := floorColumns(rows)

		var order []string
		for _, c := range floorColumn(t, columns, derive.StageWorking).Cards {
			order = append(order, c.URL)
		}
		if diff := cmp.Diff([]string{"sandbox://A-2", "sandbox://A-1"}, order); diff != "" {
			t.Errorf("Agent working order mismatch (-want +got):\n%s", diff)
		}
		if review := floorColumn(t, columns, derive.StageReview); review.Cards[0].Flagged {
			t.Errorf("review card flagged = true, want false")
		}
	})

	t.Run("review reports its oldest card and pressure at three", func(t *testing.T) {
		t.Parallel()
		review := func(url, stamp string) view.Row {
			return view.Row{URL: url, Stage: derive.StageReview, Glyph: derive.GlyphAttention, InStage: inStage(stamp)}
		}
		two := []view.Row{
			review("sandbox://R-1", "2026-01-02T00:00:00Z"), review("sandbox://R-2", "2026-01-01T00:00:00Z"),
		}
		columns := floorColumns(two)
		got := floorColumn(t, columns, derive.StageReview)
		if got.Pressure {
			t.Errorf("two review cards: Pressure = true, want false")
		}
		if want := inStage("2026-01-01T00:00:00Z"); got.Oldest != want {
			t.Errorf("Oldest = %v, want %v", got.Oldest, want)
		}

		columns = floorColumns(append(two, review("sandbox://R-3", "2026-01-03T00:00:00Z")))
		if got := floorColumn(t, columns, derive.StageReview); !got.Pressure {
			t.Errorf("three review cards: Pressure = false, want true")
		}
		if got := floorColumn(t, columns, derive.StageWorking); got.Pressure || got.Oldest.IsSome() {
			t.Errorf("working column carries review pressure: %+v", got)
		}
	})
}
