package web_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/reconciletest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/web"
)

type factoryJSON struct {
	ExpandAll   string `json:"expand_all"`
	CollapseAll string `json:"collapse_all"`
	Lanes       []struct {
		Open   bool   `json:"open"`
		Toggle string `json:"toggle"`
		Name   string `json:"name"`
		Cols   []struct {
			Stage  string `json:"stage"`
			Empty  string `json:"empty"`
			Total  int    `json:"total"`
			Hidden int    `json:"hidden"`
			More   string `json:"more"`
			Fewer  string `json:"fewer"`
			SeeAll string `json:"see_all"`
			Cards  []struct {
				URL        string   `json:"url"`
				Glyph      string   `json:"glyph"`
				After      []string `json:"after"`
				Launchable bool     `json:"launchable"`
				Buttons    []struct {
					Verb    string `json:"verb"`
					Confirm struct {
						Body string `json:"body"`
					} `json:"confirm"`
				} `json:"buttons"`
			} `json:"cards"`
		} `json:"columns"`
	} `json:"lanes"`
}

func getFactory(t *testing.T, server *web.Server, query string) factoryJSON {
	t.Helper()
	rec := do(t, server, http.MethodGet, "/api/factory"+query, req{})
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/factory%s = %d, want 200: %s", query, rec.Code, rec.Body)
	}
	var page factoryJSON
	if err := json.Unmarshal([]byte(rec.Body), &page); err != nil {
		t.Fatalf("decode /api/factory%s: %v", query, err)
	}
	return page
}

func (f factoryJSON) column(t *testing.T, stage string) (cards []string, col int) {
	t.Helper()
	for i, c := range f.Lanes[0].Cols {
		if c.Stage == stage {
			for _, card := range c.Cards {
				cards = append(cards, card.URL)
			}
			return cards, i
		}
	}
	t.Fatalf("no %s column", stage)
	return nil, 0
}

func TestFactoryPage(t *testing.T) {
	t.Parallel()

	t.Run("six columns in stage order each hold their tickets", func(t *testing.T) {
		t.Parallel()
		page := getFactory(t, newServer(seededStore(t, testNow), testNow), "")

		var got []string
		for _, col := range page.Lanes[0].Cols {
			got = append(got, col.Stage)
		}
		if diff := cmp.Diff([]string{"blocked", "ready", "working", "pr", "review", "merged"}, got); diff != "" {
			t.Errorf("GET /api/factory columns mismatch (-want +got):\n%s", diff)
		}
		if ready, _ := page.column(t, "ready"); !slices.Contains(ready, "sandbox://CC-1") {
			t.Errorf("ready column = %q, want CC-1", ready)
		}
		_, at := page.column(t, "blocked")
		blocked := page.Lanes[0].Cols[at].Cards
		if len(blocked) == 0 || blocked[0].URL != "sandbox://CC-2" || !slices.Contains(blocked[0].After, "#CC-1") {
			t.Errorf("blocked column = %+v, want CC-2 after CC-1", blocked)
		}
		_, at = page.column(t, "working")
		working := page.Lanes[0].Cols[at]
		if len(working.Cards) != 0 || !strings.Contains(working.Empty, "No agents running") {
			t.Errorf("working column = %+v, want empty with its line", working)
		}
	})

	t.Run("blocked caps at four and merged at ten", func(t *testing.T) {
		t.Parallel()
		st := openStore(t)
		reconciletest.Tickets(t, st, store.Ticket{URL: "sandbox://CC-0", Repo: "cc-sandbox", Branch: "cc-0"})
		for i := 1; i <= 6; i++ {
			reconciletest.Tickets(t, st, store.Ticket{
				URL: fmt.Sprintf("sandbox://B-%d", i), Repo: "cc-sandbox", Branch: fmt.Sprintf("b-%d", i),
				BlockedBy: []string{"sandbox://CC-0"},
			})
		}
		prs := map[derive.BranchRef]derive.PR{}
		for i := 1; i <= 12; i++ {
			branch := fmt.Sprintf("m-%d", i)
			url := fmt.Sprintf("sandbox://M-%d", i)
			reconciletest.Tickets(t, st, store.Ticket{URL: url, Repo: "cc-sandbox", Branch: branch})
			reconciletest.Disposed(t, st, url, derive.RunKindAgent, testNow, 1)
			prs[branchRef("cc-sandbox", branch)] = derive.PR{Number: i, HeadRef: branch, State: derive.Merged, MergedAt: testNow}
		}
		if err := st.SaveObservation(t.Context(), derive.Observation{ObservedAt: testNow, PRs: prs}); err != nil {
			t.Fatalf("SaveObservation: %v", err)
		}
		server := newServer(st, testNow)

		page := getFactory(t, server, "")
		_, at := page.column(t, "blocked")
		blocked := page.Lanes[0].Cols[at]
		if len(blocked.Cards) != 4 || blocked.Hidden != 2 || blocked.More != "/factory?blocked=all" {
			t.Errorf("blocked = %d cards, %d hidden, more %q; want 4, 2, /factory?blocked=all",
				len(blocked.Cards), blocked.Hidden, blocked.More)
		}
		_, at = page.column(t, "merged")
		merged := page.Lanes[0].Cols[at]
		if len(merged.Cards) != 10 || merged.Total != 12 || merged.SeeAll != "/tickets?filter=done" {
			t.Errorf("merged = %d cards of %d, see all %q; want 10 of 12, /tickets?filter=done",
				len(merged.Cards), merged.Total, merged.SeeAll)
		}

		all := getFactory(t, server, "?blocked=all")
		_, at = all.column(t, "blocked")
		blocked = all.Lanes[0].Cols[at]
		if len(blocked.Cards) != 6 || blocked.Fewer != "/factory" {
			t.Errorf("blocked=all = %d cards, fewer %q; want 6, /factory", len(blocked.Cards), blocked.Fewer)
		}
	})

	t.Run("merged lists settled tickets with the live ones", func(t *testing.T) {
		t.Parallel()
		st := openStore(t)
		reconciletest.Tickets(t, st, store.Ticket{URL: "sandbox://LIVE", Repo: "cc-sandbox", Branch: "live"})
		settlement := store.Settlement{Outcome: store.SettledMerged}
		for i := 1; i <= 12; i++ {
			url := fmt.Sprintf("sandbox://S-%d", i)
			reconciletest.Tickets(t, st, store.Ticket{URL: url, Repo: "cc-sandbox", Branch: fmt.Sprintf("s-%d", i)})
			at := testNow.Add(time.Duration(i) * time.Minute)
			if i == 12 {
				settlement.Outcome = store.SettledClosed
			}
			if err := st.Withdraw(t.Context(), derive.TicketURL(url), at, settlement); err != nil {
				t.Fatalf("Withdraw %s: %v", url, err)
			}
		}
		if err := st.SaveObservation(t.Context(), derive.Observation{ObservedAt: testNow}); err != nil {
			t.Fatalf("SaveObservation: %v", err)
		}

		page := getFactory(t, newServer(st, testNow.Add(time.Hour)), "")
		_, at := page.column(t, "merged")
		merged := page.Lanes[0].Cols[at]
		if len(merged.Cards) != 10 || merged.Cards[0].URL != "sandbox://S-11" || merged.SeeAll != "/tickets?filter=done" {
			t.Errorf("merged = %d cards, see all %q; want 10 led by S-11 (closed S-12 left out), /tickets?filter=done",
				len(merged.Cards), merged.SeeAll)
		}
	})

	t.Run("scope narrows the floor", func(t *testing.T) {
		t.Parallel()
		st := openStore(t)
		reconciletest.FeatureTicket(t, st, "sandbox://A-1", "cc-sandbox", "project:alpha")
		reconciletest.FeatureTicket(t, st, "sandbox://Z-1", "cc-sandbox", "project:zeta")

		page := getFactory(t, newServer(st, testNow), "?feature=project:alpha")
		var cards []string
		for _, col := range page.Lanes[0].Cols {
			for _, card := range col.Cards {
				cards = append(cards, card.URL)
			}
		}
		if diff := cmp.Diff([]string{"sandbox://A-1"}, cards); diff != "" {
			t.Errorf("scoped cards mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("lanes split the floor, fold through the url and keep their cards", func(t *testing.T) {
		t.Parallel()
		st := openStore(t)
		reconciletest.FeatureTicket(t, st, "sandbox://A-1", "cc-sandbox", "project:alpha")
		reconciletest.FeatureTicket(t, st, "sandbox://A-2", "cc-sandbox", "project:alpha")
		reconciletest.FeatureTicket(t, st, "sandbox://Z-1", "cc-sandbox", "project:zeta")
		server := newServer(st, testNow)

		count := func(p factoryJSON) (n int) {
			for _, lane := range p.Lanes {
				for _, col := range lane.Cols {
					n += len(col.Cards)
				}
			}
			return n
		}
		page := getFactory(t, server, "?by=feature")
		if len(page.Lanes) != 2 || count(page) != 3 {
			t.Fatalf("grouped = %d lanes, %d cards; want 2, 3", len(page.Lanes), count(page))
		}
		if !page.Lanes[0].Open || page.Lanes[0].Toggle != "/factory?by=feature&closed=f%3Aproject%3Aalpha" {
			t.Errorf("first lane = open %v toggle %q", page.Lanes[0].Open, page.Lanes[0].Toggle)
		}

		folded := getFactory(t, server, "?by=feature&closed=f:project:alpha")
		if folded.Lanes[0].Open || count(folded) != 1 {
			t.Errorf("alpha folded: open %v, %d cards; want closed, 1", folded.Lanes[0].Open, count(folded))
		}
		if folded.ExpandAll != "/factory?by=feature" ||
			folded.CollapseAll != "/factory?by=feature&closed=f%3Aproject%3Aalpha&closed=f%3Aproject%3Azeta" {
			t.Errorf("fold-all links = %q, %q", folded.ExpandAll, folded.CollapseAll)
		}
	})

	t.Run("a card carries the verbs and the launch the page posts", func(t *testing.T) {
		t.Parallel()
		st := seededRunning(t)
		server := newServer(st, testNow)

		page := getFactory(t, server, "")
		_, at := page.column(t, "working")
		card := page.Lanes[0].Cols[at].Cards[0]
		var kill string
		for _, b := range card.Buttons {
			if b.Verb == "kill" {
				kill = b.Confirm.Body
			}
		}
		if !strings.Contains(kill, "kill on "+card.URL) {
			t.Fatalf("working card kill confirmation = %q, want it to name kill on %s", kill, card.URL)
		}
		got := do(t, server, http.MethodPost, "/api/verb", req{
			Form: url.Values{"ticket": {card.URL}, "verb": {"kill"}, "return": {"/factory"}},
		})
		if got.Code != http.StatusSeeOther || got.Location != "/factory" {
			t.Fatalf("POST /api/verb from the floor = %d %q, want 303 /factory", got.Code, got.Location)
		}
		if diff := cmp.Diff([]string{"sandbox://CC-1 "}, pendingVerbs(t, st, "kill")); diff != "" {
			t.Errorf("pending kill intents mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("ready and blocked cards are launchable", func(t *testing.T) {
		t.Parallel()
		page := getFactory(t, newServer(seededStore(t, testNow), testNow), "")
		for _, stage := range []string{"ready", "blocked"} {
			_, at := page.column(t, stage)
			cards := page.Lanes[0].Cols[at].Cards
			if len(cards) == 0 || !cards[0].Launchable {
				t.Errorf("%s column first card = %+v, want launchable", stage, cards)
			}
		}
	})

	t.Run("a launch from the floor returns to the floor", func(t *testing.T) {
		t.Parallel()
		got := do(t, newServer(seededStore(t, testNow), testNow), http.MethodPost, "/api/launch", req{
			Form: url.Values{"ticket": {"sandbox://CC-1"}, "return": {"/factory?feature=project%3Aalpha"}},
		})
		if got.Code != http.StatusSeeOther || got.Location != "/factory?feature=project%3Aalpha" {
			t.Errorf("POST /api/launch = %d %q, want 303 back to the floor", got.Code, got.Location)
		}
	})
}

func TestLaunchPause(t *testing.T) {
	t.Parallel()
	st := seededStore(t, testNow)
	server := newServer(st, testNow)

	pause := func() (cause, line, label string) {
		rec := do(t, server, http.MethodGet, "/api/factory", req{})
		var page struct {
			Pause struct {
				Cause  string `json:"cause"`
				Line   string `json:"line"`
				Action struct {
					Label string `json:"label"`
				} `json:"action"`
			} `json:"pause"`
		}
		if err := json.Unmarshal([]byte(rec.Body), &page); err != nil {
			t.Fatalf("decode /api/factory: %v", err)
		}
		return page.Pause.Cause, page.Pause.Line, page.Pause.Action.Label
	}

	if cause, _, label := pause(); cause != "" || label != "Pause launching" {
		t.Fatalf("running factory pause = %q %q, want no cause and Pause launching", cause, label)
	}

	rec := do(t, server, http.MethodPost, "/api/launch/pause", req{Form: url.Values{}})
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body, "Launching paused") {
		t.Fatalf("POST /api/launch/pause = %d %s, want a paused toast", rec.Code, rec.Body)
	}
	since, err := st.LaunchPause(t.Context())
	if err != nil || !since.UnwrapOr(time.Time{}).Equal(testNow) {
		t.Errorf("LaunchPause() = %v, %v, want paused at %v", since, err, testNow)
	}
	if cause, line, label := pause(); cause != "owner" || label != "Resume" || !strings.Contains(line, "paused by you since") {
		t.Errorf("paused factory pause = %q %q %q, want owner, Resume and the since line", cause, line, label)
	}

	rec = do(t, server, http.MethodPost, "/api/launch/resume", req{Form: url.Values{}})
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body, "Launching resumed") {
		t.Fatalf("POST /api/launch/resume = %d %s, want a resumed toast", rec.Code, rec.Body)
	}
	if cause, _, _ := pause(); cause != "" {
		t.Errorf("resumed factory pause cause = %q, want none", cause)
	}
}
