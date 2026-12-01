package web_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/O-Marsters-1997/command-center/internal/adapter/gh"
	"github.com/O-Marsters-1997/command-center/internal/adapter/tracker"
	"github.com/O-Marsters-1997/command-center/internal/adapter/tracker/trackertest"
	"github.com/O-Marsters-1997/command-center/internal/plan"
	storepkg "github.com/O-Marsters-1997/command-center/internal/store"
	"github.com/O-Marsters-1997/command-center/internal/web"
	"github.com/O-Marsters-1997/command-center/internal/web/htmltest"
	"github.com/O-Marsters-1997/command-center/internal/web/view"
)

var (
	alphaRepo = storepkg.Repo{Name: "acme/alpha", Remote: "git@github.com:acme/alpha.git"}
	betaRepo  = storepkg.Repo{Name: "acme/beta", Remote: "https://github.com/acme/beta.git"}
)

var pushable = []gh.RepoSummary{
	{FullName: "acme/alpha", SSHURL: "git@github.com:acme/alpha.git", DefaultBranch: "main"},
	{FullName: "acme/api", SSHURL: "git@github.com:acme/api.git", DefaultBranch: "main"},
	{FullName: "acme/payments-api", SSHURL: "git@github.com:acme/payments-api.git", DefaultBranch: "master"},
}

func reposServer(t *testing.T, calls *atomic.Int32) *web.Server {
	t.Helper()
	return openServer(track(t, openStore(t), alphaRepo, betaRepo), fixedClock(testNow), "",
		web.WithPushableSource(func(context.Context) ([]gh.RepoSummary, error) {
			calls.Add(1)
			return pushable, nil
		}))
}

func apiGet[T any](t *testing.T, server *web.Server, path string) T {
	t.Helper()
	rec := do(t, server, http.MethodGet, path, req{})
	if rec.Code != http.StatusOK {
		t.Fatalf("GET %s = %d, want 200: %s", path, rec.Code, rec.Body)
	}
	var got T
	if err := json.Unmarshal([]byte(rec.Body), &got); err != nil {
		t.Fatalf("GET %s: decode body: %v", path, err)
	}
	return got
}

func apiRepos(t *testing.T, server *web.Server) view.ReposPage {
	t.Helper()
	return apiGet[view.ReposPage](t, server, "/api/repos")
}

func apiSearch(t *testing.T, server *web.Server, query string) view.RepoSearch {
	t.Helper()
	return apiGet[view.RepoSearch](t, server, "/api/repos/search?q="+url.QueryEscape(query))
}

func repoRow(t *testing.T, page view.ReposPage, name string) view.RepoRow {
	t.Helper()
	for _, group := range page.Groups {
		for _, row := range group.Rows {
			if row.FullName == name {
				return row
			}
		}
	}
	t.Fatalf("no row for %s in %+v", name, page.Groups)
	return view.RepoRow{}
}

func searchNames(search view.RepoSearch) []string {
	names := make([]string, 0, len(search.Rows))
	for _, row := range search.Rows {
		names = append(names, row.FullName)
	}
	return names
}

func TestReposPage(t *testing.T) {
	t.Parallel()

	for name, run := range map[string]func(*testing.T){
		"lists exactly the known repos":                 testReposPageListsKnownRepos,
		"search merges pushable matches":                testRepoSearchMergesPushable,
		"search marks a non-main default branch":        testRepoSearchMarksDefaultBranch,
		"search caps at six and answers no match":       testRepoSearchCapsAtSixAndExplainsNoMatch,
		"search makes one gh call within the window":    testRepoSearchOneGhCall,
		"board renders while the pushable fetch blocks": testBoardRendersWhilePushableBlocked,
		"search refetches once the cache expires":       testRepoSearchRefetches,
		"search falls back to known repos":              testRepoSearchFallsBack,
		"scoped page lists only this repo's features":   testScopedRepoPage,
		"scoped page for an unknown repo":               testScopedRepoPageUnknown,
		"notice raises a refused repo on every page":    testNoticeRaisesRefusedRepo,
		"rows show check glyph, status and open count":  testReposPageRowStates,
		"rejects a name that is not owner/name":         testRepoPageRejectsBadName,
	} {
		t.Run(name, run)
	}
}

func testReposPageListsKnownRepos(t *testing.T) {
	t.Helper()
	t.Parallel()

	var calls atomic.Int32
	server := reposServer(t, &calls)
	t.Cleanup(func() {
		if got := calls.Load(); got != 0 {
			t.Errorf("empty queries made %d gh calls, want 0", got)
		}
	})

	page := apiRepos(t, server)
	var got []string
	for _, group := range page.Groups {
		for _, row := range group.Rows {
			got = append(got, row.FullName)
		}
	}
	if diff := cmp.Diff([]string{"acme/alpha", "acme/beta"}, got); diff != "" {
		t.Errorf("GET /api/repos rows mismatch (-want +got):\n%s", diff)
	}
	if rec := do(t, server, http.MethodGet, "/repos", req{}); rec.Code != http.StatusOK {
		t.Errorf("GET /repos = %d, want the app shell", rec.Code)
	}
}

func testRepoSearchMergesPushable(t *testing.T) {
	t.Helper()
	t.Parallel()

	var calls atomic.Int32
	server := reposServer(t, &calls)

	search := apiSearch(t, server, "API")
	got := searchNames(search)
	slices.Sort(got)
	if diff := cmp.Diff([]string{"acme/api", "acme/payments-api"}, got); diff != "" {
		t.Errorf("search API names mismatch (-want +got):\n%s", diff)
	}
	for _, row := range search.Rows {
		if row.Tracked {
			t.Errorf("untracked hit %s is marked tracked", row.FullName)
		}
		if want := "/repos/" + row.FullName; row.Path != want {
			t.Errorf("hit %s path = %q, want %q", row.FullName, row.Path, want)
		}
	}

	tracked := apiSearch(t, server, "alpha")
	if len(tracked.Rows) != 1 {
		t.Fatalf("tracked search rows = %+v, want one", tracked.Rows)
	}
	if row := tracked.Rows[0]; !row.Tracked || row.FullName != "acme/alpha" || row.Badge != "Ready" {
		t.Errorf("tracked search row = %+v, want tracked acme/alpha badged Ready", row)
	}
}

func testRepoSearchMarksDefaultBranch(t *testing.T) {
	t.Helper()
	t.Parallel()

	var calls atomic.Int32
	server := reposServer(t, &calls)

	byName := map[string]view.RepoRow{}
	for _, row := range apiSearch(t, server, "api").Rows {
		byName[row.FullName] = row
	}
	if got := byName["acme/payments-api"].RefusedBranch; got != "master" {
		t.Errorf("master-default repo refused branch = %q, want master", got)
	}
	if got := byName["acme/api"].RefusedBranch; got != "" {
		t.Errorf("main-default repo refused branch = %q, want none", got)
	}
}

func testRepoSearchCapsAtSixAndExplainsNoMatch(t *testing.T) {
	t.Helper()
	t.Parallel()

	many := make([]gh.RepoSummary, 0, 9)
	for _, name := range []string{"a", "b", "c", "d", "e", "f", "g", "h", "i"} {
		many = append(many, gh.RepoSummary{FullName: "acme/" + name + "-svc", DefaultBranch: "main"})
	}
	server := openServer(openStore(t), fixedClock(testNow), "",
		web.WithPushableSource(func(context.Context) ([]gh.RepoSummary, error) { return many, nil }))

	if search := apiSearch(t, server, "svc"); len(search.Rows) != 6 {
		t.Errorf("search rows = %d, want 6", len(search.Rows))
	}
	none := apiSearch(t, server, "zzz")
	if len(none.Rows) != 0 || none.Query != "zzz" {
		t.Errorf("no-match search = %+v, want no rows for query zzz", none)
	}
	if empty := apiSearch(t, server, ""); len(empty.Rows) != 0 {
		t.Errorf("empty query returned %d rows, want none", len(empty.Rows))
	}
}

func testRepoSearchOneGhCall(t *testing.T) {
	t.Helper()
	t.Parallel()

	var calls atomic.Int32
	server := reposServer(t, &calls)

	for _, q := range []string{"a", "ap", "api"} {
		apiSearch(t, server, q)
	}
	if got := calls.Load(); got != 1 {
		t.Errorf("three keystrokes made %d gh calls, want 1", got)
	}
}

func testBoardRendersWhilePushableBlocked(t *testing.T) {
	t.Helper()
	t.Parallel()

	started := make(chan struct{})
	release := make(chan struct{})
	server := openServer(openStore(t), fixedClock(testNow), "", web.WithPushableSource(
		func(context.Context) ([]gh.RepoSummary, error) {
			close(started)
			<-release
			return pushable, nil
		},
	))
	searchDone := make(chan int, 1)
	go func() {
		response := do(t, server, http.MethodGet, "/api/repos/search?q=api", req{})
		searchDone <- response.Code
	}()
	<-started
	boardDone := make(chan int, 1)
	go func() {
		response := do(t, server, http.MethodGet, "/board", req{Header: http.Header{"Hx-Request": {"true"}}})
		boardDone <- response.Code
	}()
	if status := <-boardDone; status != http.StatusOK {
		t.Errorf("GET /board during pushable fetch = %d, want 200", status)
	}
	close(release)
	if status := <-searchDone; status != http.StatusOK {
		t.Errorf("GET /api/repos/search = %d, want 200", status)
	}
}

func testRepoSearchRefetches(t *testing.T) {
	t.Helper()
	t.Parallel()

	var calls atomic.Int32
	clock := &steppingClock{at: testNow}
	server := openServer(openStore(t), clock, "", web.WithPushableSource(func(context.Context) ([]gh.RepoSummary, error) {
		calls.Add(1)
		return pushable, nil
	}))

	apiSearch(t, server, "api")
	clock.at = clock.at.Add(61 * time.Second)
	apiSearch(t, server, "api")
	if got := calls.Load(); got != 2 {
		t.Errorf("gh calls across the 60s window = %d, want 2", got)
	}
}

type steppingClock struct{ at time.Time }

func (c *steppingClock) Now() time.Time { return c.at }

func testRepoSearchFallsBack(t *testing.T) {
	t.Helper()
	t.Parallel()

	server := openServer(track(t, openStore(t), alphaRepo), fixedClock(testNow), "",
		web.WithPushableSource(func(context.Context) ([]gh.RepoSummary, error) {
			return nil, errors.New("gh: not logged in")
		}))

	search := apiSearch(t, server, "alpha")
	if diff := cmp.Diff([]string{"acme/alpha"}, searchNames(search)); diff != "" {
		t.Errorf("fallback search names mismatch (-want +got):\n%s", diff)
	}
	if !strings.Contains(search.SearchError, "not logged in") {
		t.Errorf("search error = %q, want it to name the gh failure", search.SearchError)
	}
}

func testScopedRepoPage(t *testing.T) {
	t.Helper()
	t.Parallel()

	ctx := t.Context()
	store := openStore(t)
	seed := []storepkg.ImportedTicket{
		{Ticket: tracker.Ticket{URL: "https://github.com/acme/alpha/issues/1", Number: 1, Title: "a"}, Repo: "acme/alpha"},
		{Ticket: tracker.Ticket{URL: "https://github.com/acme/beta/issues/2", Number: 2, Title: "b"}, Repo: "acme/beta"},
	}
	if err := store.ImportTickets(ctx, "project:x", seed, testNow); err != nil {
		t.Fatalf("seed ImportTickets: %v", err)
	}
	betaY := []storepkg.ImportedTicket{
		{Ticket: tracker.Ticket{URL: "https://github.com/acme/beta/issues/3", Number: 3, Title: "c"}, Repo: "acme/beta"},
	}
	if err := store.ImportTickets(ctx, "project:y", betaY, testNow); err != nil {
		t.Fatalf("seed ImportTickets: %v", err)
	}

	server := openServer(track(t, store, alphaRepo, betaRepo), fixedClock(testNow), "")

	body := renderPath(t, server, "/repos/acme/alpha")
	main := htmltest.Parse(t, body).One(t, "main#main")
	if got := main.One(t, "h1").Text(); got != "acme/alpha" {
		t.Errorf("repo heading = %q", got)
	}
	crumbs := main.One(t, "ol.crumbs")
	crumbs.One(t, `a[href="/repos"][hx-select="#main"]`)
	if got := crumbs.Text(); !strings.Contains(got, "acme/alpha") {
		t.Errorf("repo breadcrumb = %q, want it to name acme/alpha", got)
	}
	wants := []string{
		"git@github.com:acme/alpha.git", "1 open ticket", "base origin/main", "Project and imports",
		"Passed", "Missing, defaults in use", "See the settings reference",
	}
	if len(main.Find(`a[href="/launch"]`)) == 0 {
		t.Error("repo page has no launch link")
	}
	for _, want := range wants {
		if got := main.Text(); !strings.Contains(got, want) {
			t.Errorf("repo content lacks %q: %q", want, got)
		}
	}
	main.One(t, `#checks-h`)
	board := main.One(t, "div#board")
	if got, _ := board.Attr("hx-get"); got != "/board?repo=acme%2Falpha" {
		t.Errorf("repo board hx-get = %q, want /board?repo=acme%%2Falpha", got)
	}
	if beta := board.Find(`a[href="/s/acme/beta/2"]`); len(beta) != 0 {
		t.Errorf("repo board includes beta ticket: %s", beta[0].HTML())
	}
	if forms := main.Find(`form[action$="/import"], form[action$="/project"]`); len(forms) != 0 {
		t.Errorf("repo page keeps import or project controls: %s", forms[0].HTML())
	}
	main.One(t, `p a[href="/repos"]`)
}

func TestProjectsPageImports(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	store := openStore(t)
	issue := func(n int) tracker.Ticket {
		u := "https://github.com/acme/x/issues/" + strconv.Itoa(n)
		return tracker.Ticket{URL: u, Number: n, Title: "t", Status: "ready"}
	}
	alphaX := []storepkg.ImportedTicket{{Ticket: issue(1), Repo: "acme/alpha"}}
	if err := store.ImportTickets(ctx, "project:x", alphaX, testNow); err != nil {
		t.Fatalf("seed ImportTickets: %v", err)
	}
	betaY := []storepkg.ImportedTicket{{Ticket: issue(3), Repo: "acme/beta"}}
	if err := store.ImportTickets(ctx, "project:y", betaY, testNow); err != nil {
		t.Fatalf("seed ImportTickets: %v", err)
	}
	server := openServer(track(t, store, alphaRepo, betaRepo), fixedClock(testNow), "",
		web.WithTrackerSource(trackertest.ByRemote(map[string]tracker.Source{
			"github.com/acme/alpha": &trackertest.Source{
				ByFeature: map[string][]tracker.Ticket{"project:x": {issue(1)}, "project:y": {issue(4), issue(5)}},
			},
			"github.com/acme/beta": &trackertest.Source{ByFeature: map[string][]tracker.Ticket{"project:y": {issue(3)}}},
		})))

	page := apiRepos(t, server)

	want := map[string][]view.FeatureOffer{
		"acme/alpha": {
			{Feature: "project:x", State: view.ImportDone, Ready: 1, Repo: "acme/alpha", Path: "/f/project:x/launch"},
			{Feature: "project:y", State: view.ImportAvailable, Tickets: 2, Repo: "acme/alpha", Path: "/f/project:y/launch",
				OtherRepos: []string{"acme/beta"}},
		},
		"acme/beta": {
			{Feature: "project:y", State: view.ImportDone, Ready: 1, Repo: "acme/beta", Path: "/f/project:y/launch",
				OtherRepos: []string{"acme/alpha"}},
		},
	}
	for name, offers := range want {
		got := repoRow(t, page, name).Offers
		slices.SortFunc(got, func(a, b view.FeatureOffer) int { return strings.Compare(a.Feature, b.Feature) })
		if diff := cmp.Diff(offers, got, cmpopts.EquateEmpty()); diff != "" {
			t.Errorf("%s offers mismatch (-want +got):\n%s", name, diff)
		}
	}
}

func testScopedRepoPageUnknown(t *testing.T) {
	t.Helper()
	t.Parallel()

	var calls atomic.Int32
	server := reposServer(t, &calls)

	body := renderPath(t, server, "/repos/acme/stranger")
	main := htmltest.Parse(t, body).One(t, "main#main")
	if got := main.One(t, "h1").Text(); got != "acme/stranger" {
		t.Errorf("unknown repo heading = %q", got)
	}
	main.One(t, `#repo-banner[data-glyph="ready"]`)
	if got := main.Text(); !strings.Contains(got, "Not tracked.") {
		t.Errorf("unknown repo status = %q", got)
	}
	if board := main.Find("div#board"); len(board) != 0 {
		t.Errorf("unknown repo offers board: %s", board[0].HTML())
	}
}

func testNoticeRaisesRefusedRepo(t *testing.T) {
	t.Helper()
	t.Parallel()

	st := track(t, openStore(t), alphaRepo)
	refused := storepkg.Repo{
		Name: "acme/beta", Remote: "https://github.com/acme/beta.git", Phase: plan.RepoRefused,
		RefusalKind: "clone", Refusal: "default branch is master", TrackedAt: testNow,
	}
	if err := st.UpsertRepo(t.Context(), refused); err != nil {
		t.Fatalf("UpsertRepo(%q): %v", refused.Name, err)
	}
	server := openServer(st, fixedClock(testNow), "")

	for _, tt := range []struct{ name, path string }{
		{name: "refused repo", path: "/repos/acme/beta"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			rec := do(t, server, http.MethodGet, tt.path, req{})
			if rec.Code != http.StatusOK {
				t.Fatalf("GET %s: status = %d", tt.path, rec.Code)
			}
			notices := htmltest.Parse(t, rec.Body).One(t, "#notices")
			link := notices.One(t, `a[href="/repos/acme/beta"]`)
			if got := link.Text(); got != "acme/beta" {
				t.Errorf("GET %s refusal link = %q: %s", tt.path, got, link.HTML())
			}
		})
	}
}

func testReposPageRowStates(t *testing.T) {
	t.Helper()
	t.Parallel()

	st := track(t, openStore(t), alphaRepo)
	refused := storepkg.Repo{
		Name: "acme/beta", Remote: "https://github.com/acme/beta.git", Phase: plan.RepoRefused,
		RefusalKind: plan.RefusalMergeSettings, Refusal: "merge commits allowed", TrackedAt: testNow,
	}
	if err := st.UpsertRepo(t.Context(), refused); err != nil {
		t.Fatalf("UpsertRepo(%q): %v", refused.Name, err)
	}
	page := apiRepos(t, openServer(st, fixedClock(testNow), ""))

	alpha := repoRow(t, page, "acme/alpha")
	if alpha.Glyph != plan.GlyphDone || alpha.Status != "Checks passed" || alpha.Count != "No open tickets" {
		t.Errorf("ready row = %+v, want done, Checks passed, No open tickets", alpha)
	}
	beta := repoRow(t, page, "acme/beta")
	if beta.Glyph != plan.GlyphFailed || beta.Status != "Failed: squash-only merges" || beta.Count != "Refused" {
		t.Errorf("refused row = %+v, want failed, Failed: squash-only merges", beta)
	}
}

func testRepoPageRejectsBadName(t *testing.T) {
	t.Helper()
	t.Parallel()

	var calls atomic.Int32
	server := reposServer(t, &calls)

	path := "/repos/acme/a%20b"
	if rec := do(t, server, http.MethodGet, path, req{}); rec.Code != http.StatusNotFound {
		t.Errorf("GET %s = %d, want 404", path, rec.Code)
	}
}
