package store_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/db/cctest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/repo"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/repos/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/repos/store"
)

var trackedAt = time.Date(2026, 10, 8, 9, 0, 0, 0, time.UTC)

func open(t *testing.T) *store.Store {
	t.Helper()
	return store.New(cctest.Pool(cctest.Store(t)))
}

func track(t *testing.T, s *store.Store, names ...string) {
	t.Helper()
	for _, name := range names {
		r := derive.Repo{Name: name, Remote: "git@github.com:" + name + ".git", Phase: repo.Ready, TrackedAt: trackedAt}
		if err := s.UpsertRepo(t.Context(), r); err != nil {
			t.Fatalf("UpsertRepo(%s): %v", name, err)
		}
	}
}

func create(t *testing.T, s *store.Store, p derive.NewProject) {
	t.Helper()
	p.At = trackedAt
	if err := s.CreateProject(t.Context(), p); err != nil {
		t.Fatalf("CreateProject(%s): %v", p.Name, err)
	}
}

func repos(t *testing.T, s *store.Store) []derive.Repo {
	t.Helper()
	got, err := s.Repos(t.Context())
	if err != nil {
		t.Fatalf("Repos: %v", err)
	}
	return got
}

func projects(t *testing.T, s *store.Store) []derive.Project {
	t.Helper()
	got, err := s.Projects(t.Context())
	if err != nil {
		t.Fatalf("Projects: %v", err)
	}
	return got
}

func TestStore_SetRepoState(t *testing.T) {
	t.Parallel()

	t.Run("records a refusal and the settings read", func(t *testing.T) {
		t.Parallel()
		s := open(t)
		r := derive.Repo{Name: "acme/cc", Remote: "git@github.com:acme/cc.git", Phase: repo.Cloning, TrackedAt: trackedAt}
		if err := s.UpsertRepo(t.Context(), r); err != nil {
			t.Fatalf("UpsertRepo: %v", err)
		}
		r.Phase, r.RefusalKind, r.Refusal = repo.Refused, repo.RefusalMergeSettings, "merge commits allowed"
		r.SettingsSource, r.SettingsReadAt = "origin/main", trackedAt.Add(time.Hour)
		if err := s.SetRepoState(t.Context(), r); err != nil {
			t.Fatalf("SetRepoState: %v", err)
		}
		if diff := cmp.Diff([]derive.Repo{r}, repos(t, s)); diff != "" {
			t.Errorf("Repos() mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("an unknown repo is not found", func(t *testing.T) {
		t.Parallel()
		err := open(t).SetRepoState(t.Context(), derive.Repo{Name: "ghost", Phase: repo.Ready})
		if !errors.Is(err, derive.ErrNotFound) {
			t.Errorf("SetRepoState(ghost) error = %v, want ErrNotFound", err)
		}
	})

	t.Run("a refusal without a reason fails the check constraint", func(t *testing.T) {
		t.Parallel()
		s := open(t)
		track(t, s, "acme/cc")
		if err := s.SetRepoState(t.Context(), derive.Repo{Name: "acme/cc", Phase: repo.Refused}); err == nil {
			t.Error("SetRepoState(refused, no refusal) error = nil, want the check constraint to refuse it")
		}
	})
}

func TestStore_Repos(t *testing.T) {
	t.Parallel()
	s := open(t)
	track(t, s, "acme/cc")
	got := repos(t, s)
	if len(got) != 1 || got[0].RefusalKind != repo.RefusalUnknown {
		t.Errorf("Repos() with a NULL refusal kind = %+v, want one repo with RefusalUnknown", got)
	}
}

func TestStore_CreateProject(t *testing.T) {
	t.Parallel()

	t.Run("reads back with sorted repos, leaving others loose", func(t *testing.T) {
		t.Parallel()
		s := open(t)
		track(t, s, "acme/web", "acme/api", "acme/loose")
		create(t, s, derive.NewProject{Name: "acme", Hue: 2, Repos: []string{"acme/web", "acme/api"}})

		want := []derive.Project{{Name: "acme", Hue: 2, Repos: []string{"acme/api", "acme/web"}}}
		if diff := cmp.Diff(want, projects(t, s), cmpopts.EquateEmpty()); diff != "" {
			t.Errorf("Projects() mismatch (-want +got):\n%s", diff)
		}
		for _, r := range repos(t, s) {
			if r.Name == "acme/loose" && (r.Project != "" || r.Hue != 0) {
				t.Errorf("Repos()[acme/loose] = project %q hue %d, want none", r.Project, r.Hue)
			}
		}
	})

	t.Run("a repo moves between projects", func(t *testing.T) {
		t.Parallel()
		s := open(t)
		track(t, s, "acme/web", "acme/api")
		create(t, s, derive.NewProject{Name: "old", Hue: 1, Repos: []string{"acme/web", "acme/api"}})
		create(t, s, derive.NewProject{Name: "new", Hue: 3, Repos: []string{"acme/web"}})

		want := []derive.Project{
			{Name: "new", Hue: 3, Repos: []string{"acme/web"}},
			{Name: "old", Hue: 1, Repos: []string{"acme/api"}},
		}
		if diff := cmp.Diff(want, projects(t, s), cmpopts.EquateEmpty()); diff != "" {
			t.Errorf("Projects() mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("errors", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
			name    string
			project derive.NewProject
			want    error
		}{
			{name: "empty name", project: derive.NewProject{Name: "", Hue: 1}, want: derive.ErrInvalidProject},
			{name: "has a space", project: derive.NewProject{Name: "a b", Hue: 1}, want: derive.ErrInvalidProject},
			{name: "leading dot", project: derive.NewProject{Name: ".acme", Hue: 1}, want: derive.ErrInvalidProject},
			{
				name:    "too long",
				project: derive.NewProject{Name: strings.Repeat("a", 41), Hue: 1},
				want:    derive.ErrInvalidProject,
			},
			{name: "hue zero", project: derive.NewProject{Name: "acme", Hue: 0}, want: derive.ErrInvalidProject},
			{name: "hue four", project: derive.NewProject{Name: "acme", Hue: 4}, want: derive.ErrInvalidProject},
			{
				name:    "unknown repo",
				project: derive.NewProject{Name: "acme", Hue: 1, Repos: []string{"acme/ghost"}},
				want:    derive.ErrNotFound,
			},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()
				s := open(t)
				tt.project.At = trackedAt
				if err := s.CreateProject(t.Context(), tt.project); !errors.Is(err, tt.want) {
					t.Errorf("CreateProject(%q, %d) error = %v, want %v", tt.project.Name, tt.project.Hue, err, tt.want)
				}
				if got := projects(t, s); len(got) != 0 {
					t.Errorf("Projects() after a refused create = %+v, want none", got)
				}
			})
		}
	})

	t.Run("a case-only duplicate is refused and rolls back", func(t *testing.T) {
		t.Parallel()
		s := open(t)
		track(t, s, "acme/web", "acme/api")
		create(t, s, derive.NewProject{Name: "acme", Hue: 1, Repos: []string{"acme/web"}})

		dup := derive.NewProject{Name: "ACME", Hue: 1, Repos: []string{"acme/api"}, At: trackedAt}
		err := s.CreateProject(t.Context(), dup)
		if !errors.Is(err, derive.ErrProjectExists) {
			t.Fatalf("CreateProject(ACME) error = %v, want ErrProjectExists", err)
		}
		want := []derive.Project{{Name: "acme", Hue: 1, Repos: []string{"acme/web"}}}
		if diff := cmp.Diff(want, projects(t, s), cmpopts.EquateEmpty()); diff != "" {
			t.Errorf("Projects() mismatch (-want +got):\n%s", diff)
		}
	})
}

func TestStore_SetRepoProject(t *testing.T) {
	t.Parallel()
	setup := func(t *testing.T) *store.Store {
		t.Helper()
		s := open(t)
		track(t, s, "acme/web")
		create(t, s, derive.NewProject{Name: "one", Hue: 1})
		create(t, s, derive.NewProject{Name: "two", Hue: 2})
		return s
	}

	t.Run("moves a repo case-insensitively, then loosens it", func(t *testing.T) {
		t.Parallel()
		s := setup(t)
		if err := s.SetRepoProject(t.Context(), "acme/web", "TWO"); err != nil {
			t.Fatalf("SetRepoProject(TWO): %v", err)
		}
		if got := repos(t, s)[0]; got.Project != "two" || got.Hue != 2 {
			t.Errorf("Repos()[0] = project %q hue %d, want two 2", got.Project, got.Hue)
		}
		if err := s.SetRepoProject(t.Context(), "acme/web", ""); err != nil {
			t.Fatalf("SetRepoProject(empty): %v", err)
		}
		if got := repos(t, s)[0].Project; got != "" {
			t.Errorf("Repos()[0].Project = %q, want loose", got)
		}
	})

	t.Run("errors", func(t *testing.T) {
		t.Parallel()
		tests := []struct{ name, repo, project string }{
			{name: "unknown project", repo: "acme/web", project: "nope"},
			{name: "unknown repo", repo: "acme/ghost", project: "one"},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()
				if err := setup(t).SetRepoProject(t.Context(), tt.repo, tt.project); !errors.Is(err, derive.ErrNotFound) {
					t.Errorf("SetRepoProject(%s, %s) error = %v, want ErrNotFound", tt.repo, tt.project, err)
				}
			})
		}
	})
}

func TestStore_EditProject(t *testing.T) {
	t.Parallel()
	setup := func(t *testing.T) *store.Store {
		t.Helper()
		s := open(t)
		track(t, s, "acme/web")
		create(t, s, derive.NewProject{Name: "one", Hue: 1, Repos: []string{"acme/web"}})
		create(t, s, derive.NewProject{Name: "two", Hue: 2})
		return s
	}

	t.Run("renames and recolours, keeping membership", func(t *testing.T) {
		t.Parallel()
		s := setup(t)
		if err := s.EditProject(t.Context(), "ONE", "uno", 3); err != nil {
			t.Fatalf("EditProject: %v", err)
		}
		want := []derive.Project{{Name: "two", Hue: 2}, {Name: "uno", Hue: 3, Repos: []string{"acme/web"}}}
		if diff := cmp.Diff(want, projects(t, s), cmpopts.EquateEmpty()); diff != "" {
			t.Errorf("Projects() mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("errors", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
			name, from, to string
			hue            int
			want           error
		}{
			{name: "bad name", from: "one", to: "a b", hue: 1, want: derive.ErrInvalidProject},
			{name: "bad hue", from: "one", to: "x", hue: 9, want: derive.ErrInvalidProject},
			{name: "taken name", from: "one", to: "TWO", hue: 1, want: derive.ErrProjectExists},
			{name: "unknown project", from: "ghost", to: "x", hue: 1, want: derive.ErrNotFound},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()
				if err := setup(t).EditProject(t.Context(), tt.from, tt.to, tt.hue); !errors.Is(err, tt.want) {
					t.Errorf("EditProject(%q, %q, %d) error = %v, want %v", tt.from, tt.to, tt.hue, err, tt.want)
				}
			})
		}
	})
}

func TestStore_DeleteProject(t *testing.T) {
	t.Parallel()
	s := open(t)
	track(t, s, "acme/web")
	create(t, s, derive.NewProject{Name: "acme", Hue: 1, Repos: []string{"acme/web"}})

	if err := s.DeleteProject(t.Context(), "ACME"); err != nil {
		t.Fatalf("DeleteProject: %v", err)
	}
	if got := repos(t, s)[0].Project; got != "" {
		t.Errorf("Repos()[0].Project after delete = %q, want loose", got)
	}
	if err := s.DeleteProject(t.Context(), "acme"); !errors.Is(err, derive.ErrNotFound) {
		t.Errorf("DeleteProject(acme) again error = %v, want ErrNotFound", err)
	}
}
