package repos_test

import (
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/db/cctest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/repo"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/repos"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/stream"
)

func TestModule_ProjectsGroupTheirRepos(t *testing.T) {
	t.Parallel()
	m := repos.New(cctest.Pool(cctest.Store(t)), nil, nil, nil, nil)
	at := time.Date(2026, 10, 8, 9, 0, 0, 0, time.UTC)
	tracked := repos.Repo{Name: "acme/web", Remote: "r", Phase: repo.Ready, TrackedAt: at}
	if err := m.UpsertRepo(t.Context(), tracked); err != nil {
		t.Fatalf("UpsertRepo: %v", err)
	}
	project := repos.NewProject{Name: "acme", Hue: 2, Repos: []string{"acme/web"}, At: at}
	if err := m.CreateProject(t.Context(), project); err != nil {
		t.Fatalf("CreateProject: %v", err)
	}

	got, err := m.Projects(t.Context())
	if err != nil {
		t.Fatalf("Projects: %v", err)
	}
	want := []repos.Project{{Name: "acme", Hue: 2, Repos: []string{"acme/web"}}}
	if diff := cmp.Diff(want, got, cmpopts.EquateEmpty()); diff != "" {
		t.Errorf("Projects() mismatch (-want +got):\n%s", diff)
	}
}

func TestModule_ErrorsSurviveWrapping(t *testing.T) {
	t.Parallel()
	m := repos.New(cctest.Pool(cctest.Store(t)), nil, nil, nil, nil)
	if err := m.DeleteProject(t.Context(), "ghost"); !errors.Is(err, repos.ErrNotFound) {
		t.Errorf("DeleteProject(ghost) error = %v, want ErrNotFound", err)
	}
	if err := m.EditProject(t.Context(), "a", "b c", 1); !errors.Is(err, repos.ErrInvalidProject) {
		t.Errorf("EditProject(bad name) error = %v, want ErrInvalidProject", err)
	}
}

type recordedTopics struct {
	mu     sync.Mutex
	topics []stream.Topic
}

func (r *recordedTopics) Publish(topic stream.Topic) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.topics = append(r.topics, topic)
}

type fixedClock struct{ at time.Time }

func (c fixedClock) Now() time.Time { return c.at }

func routedModule(t *testing.T) (*repos.Module, *http.ServeMux, *recordedTopics) {
	t.Helper()
	at := time.Date(2026, 10, 8, 9, 0, 0, 0, time.UTC)
	topics := &recordedTopics{}
	m := repos.New(cctest.Pool(cctest.Store(t)), nil, fixedClock{at}, topics, slog.New(slog.DiscardHandler))
	for _, name := range []string{"acme/alpha", "acme/solo"} {
		tracked := repos.Repo{Name: name, Remote: "r", Phase: repo.Ready, TrackedAt: at}
		if err := m.UpsertRepo(t.Context(), tracked); err != nil {
			t.Fatalf("UpsertRepo(%s): %v", name, err)
		}
	}
	mux := http.NewServeMux()
	m.Routes(mux)
	return m, mux, topics
}

func post(mux *http.ServeMux, path string, form url.Values) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodPost, path, strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)
	return w
}

func TestModule_Routes(t *testing.T) {
	t.Parallel()

	t.Run("create, edit, move and delete a project", func(t *testing.T) {
		t.Parallel()
		m, mux, topics := routedModule(t)

		create := url.Values{"name": {"acme"}, "hue": {"1"}, "repo": {"acme/alpha"}}
		rec := post(mux, "/api/projects", create)
		if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/repos" {
			t.Fatalf("create = %d %q, want 303 /repos", rec.Code, rec.Header().Get("Location"))
		}
		edit := url.Values{"name": {"acme-co"}, "hue": {"2"}}
		if rec := post(mux, "/api/projects/acme", edit); rec.Code != http.StatusSeeOther {
			t.Fatalf("edit = %d, want 303", rec.Code)
		}
		move := url.Values{"project": {"acme-co"}, "return": {"/repos/acme/solo"}}
		rec = post(mux, "/api/repos/acme/solo/project", move)
		if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/repos/acme/solo" {
			t.Fatalf("move = %d %q, want 303 /repos/acme/solo", rec.Code, rec.Header().Get("Location"))
		}

		got, err := m.Projects(t.Context())
		if err != nil {
			t.Fatalf("Projects: %v", err)
		}
		want := []repos.Project{{Name: "acme-co", Hue: 2, Repos: []string{"acme/alpha", "acme/solo"}}}
		sorted := cmpopts.SortSlices(func(a, b string) bool { return a < b })
		if diff := cmp.Diff(want, got, cmpopts.EquateEmpty(), sorted); diff != "" {
			t.Errorf("Projects() mismatch (-want +got):\n%s", diff)
		}

		if rec := post(mux, "/api/projects/acme-co/delete", nil); rec.Code != http.StatusSeeOther {
			t.Fatalf("delete = %d, want 303", rec.Code)
		}
		if got, _ := m.Projects(t.Context()); len(got) != 0 {
			t.Errorf("Projects() after delete = %+v, want none", got)
		}
		wantTopics := slices.Repeat([]stream.Topic{stream.Projects}, 4)
		if !slices.Equal(topics.topics, wantTopics) {
			t.Errorf("published = %v, want %v", topics.topics, wantTopics)
		}
	})

	t.Run("a refused write answers its status and publishes nothing", func(t *testing.T) {
		t.Parallel()
		_, mux, topics := routedModule(t)
		post(mux, "/api/projects", url.Values{"name": {"acme"}, "hue": {"1"}})
		post(mux, "/api/projects", url.Values{"name": {"beta"}, "hue": {"1"}})
		before := len(topics.topics)
		withRepo := func(repo string) url.Values {
			return url.Values{"name": {"other"}, "hue": {"1"}, "repo": {repo}}
		}

		for _, c := range []struct {
			name string
			path string
			form url.Values
			want int
		}{
			{"malformed name", "/api/projects", url.Values{"name": {"-bad name"}, "hue": {"1"}}, http.StatusBadRequest},
			{"hue out of range", "/api/projects", url.Values{"name": {"other"}, "hue": {"4"}}, http.StatusBadRequest},
			{"missing hue", "/api/projects", url.Values{"name": {"other"}}, http.StatusBadRequest},
			{"malformed repo", "/api/projects", withRepo("nope"), http.StatusBadRequest},
			{"case-only dupe", "/api/projects", url.Values{"name": {"ACME"}, "hue": {"1"}}, http.StatusConflict},
			{"untracked repo", "/api/projects", withRepo("acme/ghost"), http.StatusNotFound},
			{"edit onto existing", "/api/projects/acme", url.Values{"name": {"beta"}, "hue": {"1"}}, http.StatusConflict},
			{"edit unknown", "/api/projects/ghost", url.Values{"name": {"x"}, "hue": {"1"}}, http.StatusNotFound},
			{"edit bad hue", "/api/projects/acme", url.Values{"name": {"acme"}, "hue": {"9"}}, http.StatusBadRequest},
			{"delete unknown", "/api/projects/ghost/delete", nil, http.StatusNotFound},
			{"move to unknown project", "/api/repos/acme/alpha/project", url.Values{"project": {"ghost"}}, http.StatusNotFound},
			{"move unknown repo", "/api/repos/acme/ghost/project", url.Values{"project": {"acme"}}, http.StatusNotFound},
			{"dot-dot repo", "/api/projects", withRepo("acme/.."), http.StatusBadRequest},
		} {
			if rec := post(mux, c.path, c.form); rec.Code != c.want {
				t.Errorf("%s: POST %s = %d, want %d", c.name, c.path, rec.Code, c.want)
			}
		}
		if len(topics.topics) != before {
			t.Errorf("published %d events on refusals, want none", len(topics.topics)-before)
		}
	})

	t.Run("an offsite return falls back to /repos", func(t *testing.T) {
		t.Parallel()
		_, mux, _ := routedModule(t)
		form := url.Values{"name": {"acme"}, "hue": {"1"}, "return": {"//evil.example/repos"}}
		if rec := post(mux, "/api/projects", form); rec.Header().Get("Location") != "/repos" {
			t.Errorf("Location = %q, want /repos", rec.Header().Get("Location"))
		}
	})
}
