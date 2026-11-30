package web_test

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/internal/adapter/tracker"
	"github.com/O-Marsters-1997/command-center/internal/adapter/tracker/trackertest"
	storepkg "github.com/O-Marsters-1997/command-center/internal/store"
	"github.com/O-Marsters-1997/command-center/internal/stream"
	"github.com/O-Marsters-1997/command-center/internal/web"
	"github.com/O-Marsters-1997/command-center/internal/web/view"
)

var soloRepo = storepkg.Repo{Name: "acme/solo", Remote: "git@github.com:acme/solo.git"}

func projectsServer(t *testing.T) *web.Server {
	t.Helper()
	empty := &trackertest.Source{}
	return openServer(track(t, openStore(t), alphaRepo, betaRepo, soloRepo), fixedClock(testNow), "",
		web.WithTrackerSource(trackertest.ByRemote(map[string]tracker.Source{
			"github.com/acme/alpha": empty, "github.com/acme/beta": empty, "github.com/acme/solo": empty,
		})))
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
		"create groups its repos under a square":   testCreateProjectGroups,
		"create answers htmx with the fragment":    testCreateProjectHTMX,
		"create refuses bad input":                 testCreateProjectRefusesBadInput,
		"a loose repo has no square":               testLooseRepo,
		"new project form preselects the free hue": testNewProjectFormHue,
		"edit renames and keeps repos and hue":     testEditProjectRenames,
		"edit refusals":                            testEditProjectRefusals,
		"delete leaves repos loose":                testDeleteProject,
		"repo select moves and loosens a repo":     testRepoSelectMoves,
		"a write publishes the projects event":     testProjectWritePublishes,
	} {
		t.Run(name, run)
	}
}

func testCreateProjectGroups(t *testing.T) {
	t.Helper()
	t.Parallel()
	server := projectsServer(t)

	form := url.Values{"name": {"acme"}, "hue": {"1"}, "repo": {"acme/alpha", "acme/beta"}}
	rec := do(t, server, http.MethodPost, "/projects", req{Form: form})

	if rec.Code != http.StatusSeeOther {
		t.Fatalf("POST /projects = %d, want 303", rec.Code)
	}
	page := apiRepos(t, server)
	group, ok := groupNamed(t, page, view.ScopeProject, "acme")
	if !ok {
		t.Fatalf("no project group acme in %+v", page.Groups)
	}
	if group.Scope.Hue != 1 || group.Scope.Initial != "A" || group.Count != 2 {
		t.Errorf("project group = %+v, want hue 1, initial A, two repos", group.Scope)
	}
	if diff := cmp.Diff([]string{"acme/alpha", "acme/beta"}, groupRepos(group)); diff != "" {
		t.Errorf("project repos mismatch (-want +got):\n%s", diff)
	}
	if _, ok := groupNamed(t, page, view.ScopeRepo, ""); !ok {
		t.Errorf("no loose group in %+v", page.Groups)
	}
}

func testCreateProjectHTMX(t *testing.T) {
	t.Helper()
	t.Parallel()
	server := projectsServer(t)
	form := url.Values{"name": {"acme"}, "hue": {"2"}, "repo": {"acme/alpha"}, "return": {"/repos/acme/alpha"}}
	rec := do(t, server, http.MethodPost, "/projects", req{Form: form, Header: http.Header{"Hx-Request": {"true"}}})

	if rec.Code != http.StatusNoContent {
		t.Fatalf("htmx POST /projects = %d, want 204", rec.Code)
	}
	if got := rec.Header.Get("HX-Location"); got != "/repos/acme/alpha" {
		t.Errorf("HX-Location = %q, want /repos/acme/alpha", got)
	}
}

func testCreateProjectRefusesBadInput(t *testing.T) {
	t.Helper()
	server := projectsServer(t)
	form := url.Values{"name": {"acme"}, "hue": {"1"}}
	if rec := do(t, server, http.MethodPost, "/projects", req{Form: form}); rec.Code != http.StatusSeeOther {
		t.Fatalf("first create = %d, want 303", rec.Code)
	}

	for _, c := range []struct {
		name string
		form url.Values
		want int
	}{
		{name: "malformed name", form: url.Values{"name": {"-bad name"}, "hue": {"1"}}, want: http.StatusBadRequest},
		{name: "hue out of range", form: url.Values{"name": {"other"}, "hue": {"4"}}, want: http.StatusBadRequest},
		{name: "missing hue", form: url.Values{"name": {"other"}}, want: http.StatusBadRequest},
		{name: "malformed repo", form: url.Values{"name": {"other"}, "hue": {"1"}, "repo": {"nope"}},
			want: http.StatusBadRequest},
		{name: "case-only dupe", form: url.Values{"name": {"ACME"}, "hue": {"1"}}, want: http.StatusConflict},
		{name: "untracked repo", form: url.Values{"name": {"other"}, "hue": {"1"}, "repo": {"acme/ghost"}},
			want: http.StatusNotFound},
	} {
		t.Run(c.name, func(t *testing.T) {
			before := apiRepos(t, server)
			if rec := do(t, server, http.MethodPost, "/projects", req{Form: c.form}); rec.Code != c.want {
				t.Errorf("POST /projects = %d, want %d", rec.Code, c.want)
			}
			if diff := cmp.Diff(before.Groups, apiRepos(t, server).Groups); diff != "" {
				t.Errorf("POST /projects changed the groups on refusal (-before +after):\n%s", diff)
			}
		})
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
	if loose.Scope.Kind != view.ScopeRepo || loose.Scope.Label != "No project" || loose.Scope.Initial != "" {
		t.Errorf("loose group scope = %+v, want repo kind, No project, no square", loose.Scope)
	}
	if got := repoRow(t, page, "acme/solo").Project; got != "" {
		t.Errorf("loose repo project = %q, want none", got)
	}
}

func testNewProjectFormHue(t *testing.T) {
	t.Helper()
	server := projectsServer(t)
	for _, tt := range []struct {
		name string
		form url.Values
	}{
		{name: "first hue", form: url.Values{"name": {"one"}, "hue": {"1"}}},
		{name: "second hue", form: url.Values{"name": {"two"}, "hue": {"2"}}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if rec := do(t, server, http.MethodPost, "/projects", req{Form: tt.form}); rec.Code != http.StatusSeeOther {
				t.Fatalf("create %v = %d", tt.form, rec.Code)
			}
		})
	}

	form := apiRepos(t, server).NewProject
	if form.DefaultHue != 3 {
		t.Errorf("default hue = %d, want the free hue 3", form.DefaultHue)
	}
	if diff := cmp.Diff([]string{"acme/alpha", "acme/beta", "acme/solo"}, form.Repos); diff != "" {
		t.Errorf("new project repos mismatch (-want +got):\n%s", diff)
	}
}

func testEditProjectRenames(t *testing.T) {
	t.Helper()
	t.Parallel()
	server := projectsServer(t)
	form := url.Values{"name": {"acme"}, "hue": {"2"}, "repo": {"acme/alpha"}}
	do(t, server, http.MethodPost, "/projects", req{Form: form})

	rec := do(t, server, http.MethodPost, "/projects/acme", req{Form: url.Values{"name": {"acme-co"}, "hue": {"2"}}})

	if rec.Code != http.StatusSeeOther {
		t.Fatalf("POST /projects/acme = %d, want 303", rec.Code)
	}
	page := apiRepos(t, server)
	if _, ok := groupNamed(t, page, view.ScopeProject, "acme"); ok {
		t.Error("old project name still has a group")
	}
	group, ok := groupNamed(t, page, view.ScopeProject, "acme-co")
	if !ok {
		t.Fatalf("no group acme-co in %+v", page.Groups)
	}
	if group.Scope.Hue != 2 || group.Scope.Initial != "A" || group.Count != 1 {
		t.Errorf("renamed project = %+v count %d, want hue 2, initial A, one repo", group.Scope, group.Count)
	}
}

func testEditProjectRefusals(t *testing.T) {
	t.Helper()
	server := projectsServer(t)
	do(t, server, http.MethodPost, "/projects", req{Form: url.Values{"name": {"acme"}, "hue": {"1"}}})
	do(t, server, http.MethodPost, "/projects", req{Form: url.Values{"name": {"beta"}, "hue": {"1"}}})

	for _, c := range []struct {
		name string
		path string
		form url.Values
		want int
	}{
		{name: "onto existing", path: "/projects/acme", form: url.Values{"name": {"beta"}, "hue": {"1"}},
			want: http.StatusConflict},
		{name: "unknown", path: "/projects/ghost", form: url.Values{"name": {"x"}, "hue": {"1"}}, want: http.StatusNotFound},
		{name: "bad hue", path: "/projects/acme", form: url.Values{"name": {"acme"}, "hue": {"9"}},
			want: http.StatusBadRequest},
		{name: "delete ghost", path: "/projects/ghost/delete", want: http.StatusNotFound},
		{name: "move unknown project", path: "/repos/acme/alpha/project", form: url.Values{"project": {"ghost"}},
			want: http.StatusNotFound},
		{name: "move unknown repo", path: "/repos/acme/ghost/project", form: url.Values{"project": {"acme"}},
			want: http.StatusNotFound},
	} {
		t.Run(c.name, func(t *testing.T) {
			before := apiRepos(t, server)
			if rec := do(t, server, http.MethodPost, c.path, req{Form: c.form}); rec.Code != c.want {
				t.Errorf("POST %s = %d, want %d", c.path, rec.Code, c.want)
			}
			if diff := cmp.Diff(before.Groups, apiRepos(t, server).Groups); diff != "" {
				t.Errorf("POST %s changed the groups on refusal (-before +after):\n%s", c.path, diff)
			}
		})
	}
}

func testDeleteProject(t *testing.T) {
	t.Helper()
	t.Parallel()
	server := projectsServer(t)
	form := url.Values{"name": {"acme"}, "hue": {"1"}, "repo": {"acme/alpha"}}
	do(t, server, http.MethodPost, "/projects", req{Form: form})

	if rec := do(t, server, http.MethodPost, "/projects/acme/delete", req{}); rec.Code != http.StatusSeeOther {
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
	do(t, server, http.MethodPost, "/projects", req{Form: url.Values{"name": {"acme"}, "hue": {"1"}}})

	move := url.Values{"project": {"acme"}, "return": {"/repos/acme/solo"}}
	moveRec := do(t, server, http.MethodPost, "/repos/acme/solo/project", req{Form: move})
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

	loosenRec := do(t, server, http.MethodPost, "/repos/acme/solo/project", req{Form: url.Values{"project": {""}}})
	if loosenRec.Code != http.StatusSeeOther {
		t.Fatalf("loosen = %d, want 303", loosenRec.Code)
	}
	if got := repoRow(t, apiRepos(t, server), "acme/solo").Project; got != "" {
		t.Errorf("loosened repo project = %q, want none", got)
	}
}

func testProjectWritePublishes(t *testing.T) {
	t.Helper()
	t.Parallel()

	hub := stream.NewHub()
	server := web.NewServer(web.Deps{
		Logger: slog.New(slog.DiscardHandler), Store: track(t, openStore(t), alphaRepo),
		Clock: fixedClock(testNow), Hub: hub,
	}, web.WithStreamHeartbeat(10*time.Millisecond))
	ts := httptest.NewServer(server)
	t.Cleanup(ts.Close)
	events := connectStream(t, ts.URL)

	form := url.Values{"name": {"acme"}, "hue": {"1"}, "repo": {"acme/alpha"}}
	response, err := http.PostForm(ts.URL+"/projects", form)
	if err != nil {
		t.Fatalf("POST /projects: %v", err)
	}
	if err := response.Body.Close(); err != nil {
		t.Fatalf("close POST /projects body: %v", err)
	}

	if got := events.nextData(t); !strings.Contains(got, `"topic":"projects"`) {
		t.Errorf("event after creating a project = %s, want topic projects", got)
	}
}
