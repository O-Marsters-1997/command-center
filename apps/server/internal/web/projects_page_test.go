package web_test

import (
	"net/http"
	"net/url"
	"slices"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/tracker"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/tracker/trackertest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/repos"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/web"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/web/view"
)

var soloRepo = repos.Repo{Name: "acme/solo", Remote: "git@github.com:acme/solo.git"}

func projectsServer(t *testing.T) *web.Server {
	t.Helper()
	empty := &trackertest.Source{}
	return openTrackedServer(track(t, openStore(t), alphaRepo, betaRepo, soloRepo), fixedClock(testNow), "",
		trackertest.ByRemote(map[string]tracker.Source{
			"github.com/acme/alpha": empty, "github.com/acme/beta": empty, "github.com/acme/solo": empty,
		}))
}

func groupNamed(t *testing.T, page view.ReposPage, kind, value string) (view.RepoGroup, bool) {
	t.Helper()
	for _, group := range page.Groups {
		if group.Scope.Kind == kind && group.Scope.Value == value {
			return group, true
		}
	}
	return view.RepoGroup{}, false
}

func groupRepos(group view.RepoGroup) []string {
	names := make([]string, 0, len(group.Rows))
	for _, row := range group.Rows {
		names = append(names, row.FullName)
	}
	slices.Sort(names)
	return names
}

func TestProjectsPage(t *testing.T) {
	t.Parallel()

	for name, run := range map[string]func(*testing.T){
		"create groups its repos under a square": testCreateProjectGroups,
		"a loose repo has no square":             testLooseRepo,
		"new project form lists tracked repos":   testNewProjectFormRepos,
		"edit renames and keeps repos":           testEditProjectRenames,
		"delete leaves repos loose":              testDeleteProject,
		"repo select moves and loosens a repo":   testRepoSelectMoves,
		"shipped toggle lives in the url":        testShippedToggle,
	} {
		t.Run(name, run)
	}
}

func testShippedToggle(t *testing.T) {
	t.Helper()
	t.Parallel()
	server := projectsServer(t)

	off := apiRepos(t, server).Shipped
	on := apiGet[view.ReposPage](t, server, "/api/repos?shipped=1").Shipped

	if want := (view.ShippedToggle{Path: "/repos?shipped=1"}); off != want {
		t.Errorf("default toggle = %+v, want %+v", off, want)
	}
	if want := (view.ShippedToggle{On: true, Path: "/repos"}); on != want {
		t.Errorf("?shipped=1 toggle = %+v, want %+v", on, want)
	}
}

func testCreateProjectGroups(t *testing.T) {
	t.Helper()
	t.Parallel()
	server := projectsServer(t)

	form := url.Values{"name": {"acme"}, "repo": {"acme/alpha", "acme/beta"}}
	rec := do(t, server, http.MethodPost, "/api/projects", req{Form: form})

	if rec.Code != http.StatusSeeOther {
		t.Fatalf("POST /api/projects = %d, want 303", rec.Code)
	}
	page := apiRepos(t, server)
	group, ok := groupNamed(t, page, view.ScopeProject, "acme")
	if !ok {
		t.Fatalf("no project group acme in %+v", page.Groups)
	}
	if group.Count != 2 {
		t.Errorf("project group = %+v count %d, want two repos", group.Scope, group.Count)
	}
	if diff := cmp.Diff([]string{"acme/alpha", "acme/beta"}, groupRepos(group)); diff != "" {
		t.Errorf("project repos mismatch (-want +got):\n%s", diff)
	}
	if _, ok := groupNamed(t, page, view.ScopeRepo, ""); !ok {
		t.Errorf("no loose group in %+v", page.Groups)
	}
}

func testLooseRepo(t *testing.T) {
	t.Helper()
	t.Parallel()
	server := projectsServer(t)

	page := apiRepos(t, server)

	if len(page.Groups) != 1 {
		t.Fatalf("groups = %+v, want only the loose group", page.Groups)
	}
	loose := page.Groups[0]
	if loose.Scope.Kind != view.ScopeRepo || loose.Scope.Label != "No project" {
		t.Errorf("loose group scope = %+v, want repo kind and No project", loose.Scope)
	}
	if got := repoRow(t, page, "acme/solo").Project; got != "" {
		t.Errorf("loose repo project = %q, want none", got)
	}
}

func testNewProjectFormRepos(t *testing.T) {
	t.Helper()
	t.Parallel()
	form := apiRepos(t, projectsServer(t)).NewProject
	if diff := cmp.Diff([]string{"acme/alpha", "acme/beta", "acme/solo"}, form.Repos); diff != "" {
		t.Errorf("new project repos mismatch (-want +got):\n%s", diff)
	}
}

func testEditProjectRenames(t *testing.T) {
	t.Helper()
	t.Parallel()
	server := projectsServer(t)
	form := url.Values{"name": {"acme"}, "repo": {"acme/alpha"}}
	do(t, server, http.MethodPost, "/api/projects", req{Form: form})

	rec := do(t, server, http.MethodPost, "/api/projects/acme", req{Form: url.Values{"name": {"acme-co"}}})

	if rec.Code != http.StatusSeeOther {
		t.Fatalf("POST /api/projects/acme = %d, want 303", rec.Code)
	}
	page := apiRepos(t, server)
	if _, ok := groupNamed(t, page, view.ScopeProject, "acme"); ok {
		t.Error("old project name still has a group")
	}
	group, ok := groupNamed(t, page, view.ScopeProject, "acme-co")
	if !ok {
		t.Fatalf("no group acme-co in %+v", page.Groups)
	}
	if group.Count != 1 {
		t.Errorf("renamed project = %+v count %d, want one repo", group.Scope, group.Count)
	}
}

func testDeleteProject(t *testing.T) {
	t.Helper()
	t.Parallel()
	server := projectsServer(t)
	form := url.Values{"name": {"acme"}, "repo": {"acme/alpha"}}
	do(t, server, http.MethodPost, "/api/projects", req{Form: form})

	if rec := do(t, server, http.MethodPost, "/api/projects/acme/delete", req{}); rec.Code != http.StatusSeeOther {
		t.Fatalf("delete = %d, want 303", rec.Code)
	}

	page := apiRepos(t, server)
	if _, ok := groupNamed(t, page, view.ScopeProject, "acme"); ok {
		t.Error("deleted project group persists")
	}
	if got := repoRow(t, page, "acme/alpha").Project; got != "" {
		t.Errorf("repo of a deleted project = %q, want loose", got)
	}
}

func testRepoSelectMoves(t *testing.T) {
	t.Helper()
	t.Parallel()
	server := projectsServer(t)
	do(t, server, http.MethodPost, "/api/projects", req{Form: url.Values{"name": {"acme"}}})

	move := url.Values{"project": {"acme"}, "return": {"/repos/acme/solo"}}
	moveRec := do(t, server, http.MethodPost, "/api/repos/acme/solo/project", req{Form: move})
	if moveRec.Code != http.StatusSeeOther {
		t.Fatalf("move = %d, want 303", moveRec.Code)
	}
	if got := moveRec.Header.Get("Location"); got != "/repos/acme/solo" {
		t.Errorf("move Location = %q, want /repos/acme/solo", got)
	}
	page := apiRepos(t, server)
	group, ok := groupNamed(t, page, view.ScopeProject, "acme")
	if !ok || !slices.Contains(groupRepos(group), "acme/solo") {
		t.Errorf("project acme = %+v, want it to hold acme/solo", group)
	}
	if got := repoRow(t, page, "acme/solo").Project; got != "acme" {
		t.Errorf("moved repo project = %q, want acme", got)
	}

	loosenRec := do(t, server, http.MethodPost, "/api/repos/acme/solo/project", req{Form: url.Values{"project": {""}}})
	if loosenRec.Code != http.StatusSeeOther {
		t.Fatalf("loosen = %d, want 303", loosenRec.Code)
	}
	if got := repoRow(t, apiRepos(t, server), "acme/solo").Project; got != "" {
		t.Errorf("loosened repo project = %q, want none", got)
	}
}
