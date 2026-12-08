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

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/gh"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/tracker"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/tracker/trackertest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/db/cctest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	storepkg "github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/repos"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/web"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/web/view"
)

var (
	alphaRepo = repos.Repo{Name: "acme/alpha", Remote: "git@github.com:acme/alpha.git"}
	betaRepo  = repos.Repo{Name: "acme/beta", Remote: "https://github.com/acme/beta.git"}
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
		response := do(t, server, http.MethodGet, "/api/tickets", req{})
		boardDone <- response.Code
	}()
	if status := <-boardDone; status != http.StatusOK {
		t.Errorf("GET /api/tickets during pushable fetch = %d, want 200", status)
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

func TestProjectsPageImports(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	store := openStore(t)
	issue := func(n int) tracker.Ticket {
		u := "https://github.com/acme/x/issues/" + strconv.Itoa(n)
		return tracker.Ticket{URL: u, Number: n, Title: "t", Status: "ready"}
	}
	alphaX := []storepkg.ImportedTicket{imported(issue(1), "acme/alpha")}
	if err := store.ImportFeatureTickets(ctx, "project:x", alphaX, testNow); err != nil {
		t.Fatalf("seed ImportTickets: %v", err)
	}
	betaY := []storepkg.ImportedTicket{imported(issue(3), "acme/beta")}
	if err := store.ImportFeatureTickets(ctx, "project:y", betaY, testNow); err != nil {
		t.Fatalf("seed ImportTickets: %v", err)
	}
	server := openTrackedServer(track(t, store, alphaRepo, betaRepo), fixedClock(testNow), "",
		trackertest.ByRemote(map[string]tracker.Source{
			"github.com/acme/alpha": &trackertest.Source{
				ByFeature: map[string][]tracker.Ticket{"project:x": {issue(1)}, "project:y": {issue(4), issue(5)}},
			},
			"github.com/acme/beta": &trackertest.Source{ByFeature: map[string][]tracker.Ticket{"project:y": {issue(3)}}},
		}))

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

func testReposPageRowStates(t *testing.T) {
	t.Helper()
	t.Parallel()

	ready := alphaRepo
	ready.DefaultBranch = "main"
	st := track(t, openStore(t), ready)
	refused := repos.Repo{
		Name: "acme/beta", Remote: "https://github.com/acme/beta.git", Phase: derive.RepoRefused,
		RefusalKind: derive.RefusalMergeSettings, Refusal: "merge commits allowed", TrackedAt: testNow,
		DefaultBranch: "trunk",
	}
	if err := repos.New(cctest.Pool(st), nil, nil, nil, nil).UpsertRepo(t.Context(), refused); err != nil {
		t.Fatalf("UpsertRepo(%q): %v", refused.Name, err)
	}
	server := openServer(st, fixedClock(testNow), "")
	page := apiRepos(t, server)

	alpha := repoRow(t, page, "acme/alpha")
	if alpha.Glyph != derive.GlyphDone || alpha.Status != "Checks passed" || alpha.Count != "No open tickets" ||
		alpha.Base != "main" {
		t.Errorf("ready row = %+v, want done, Checks passed, No open tickets on main", alpha)
	}
	wantRefresh := view.RepoAction{Label: "Refresh", Path: "/api/repos/acme/alpha/refresh"}
	if diff := cmp.Diff(wantRefresh, alpha.Action.UnwrapOr(view.RepoAction{})); diff != "" {
		t.Errorf("ready row action mismatch (-want +got):\n%s", diff)
	}
	beta := repoRow(t, page, "acme/beta")
	if beta.Glyph != derive.GlyphFailed || beta.Status != "Failed: squash-only merges" || beta.Count != "Refused" ||
		beta.Base != "trunk" {
		t.Errorf("refused row = %+v, want failed, Failed: squash-only merges on trunk", beta)
	}
	if got := beta.Action.UnwrapOr(view.RepoAction{}).Label; got != "Check again" {
		t.Errorf("refused row action label = %q, want Check again", got)
	}

	if rec := do(t, server, http.MethodPost, "/api/repos/acme/alpha/refresh", req{}); rec.Code != http.StatusNoContent {
		t.Fatalf("POST refresh = %d, want 204", rec.Code)
	}
	wantQueued := view.RepoAction{Label: "Refresh queued", Path: "/api/repos/acme/alpha/refresh", Queued: true}
	queued := repoRow(t, apiRepos(t, server), "acme/alpha").Action.UnwrapOr(view.RepoAction{})
	if diff := cmp.Diff(wantQueued, queued); diff != "" {
		t.Errorf("queued row action mismatch (-want +got):\n%s", diff)
	}
}

func testRepoPageRejectsBadName(t *testing.T) {
	t.Helper()
	t.Parallel()

	var calls atomic.Int32
	server := reposServer(t, &calls)

	path := "/api/repos/acme/a%20b"
	if rec := do(t, server, http.MethodGet, path, req{}); rec.Code != http.StatusNotFound {
		t.Errorf("GET %s = %d, want 404", path, rec.Code)
	}
}
