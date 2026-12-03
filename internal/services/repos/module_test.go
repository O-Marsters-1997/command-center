package repos_test

import (
	"errors"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/O-Marsters-1997/command-center/internal/plan/repo"
	"github.com/O-Marsters-1997/command-center/internal/services/repos"
	"github.com/O-Marsters-1997/command-center/internal/store/cctest"
)

func TestModule_ProjectsGroupTheirRepos(t *testing.T) {
	t.Parallel()
	m := repos.New(cctest.Pool(cctest.Store(t)), nil, nil, nil)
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
	m := repos.New(cctest.Pool(cctest.Store(t)), nil, nil, nil)
	if err := m.DeleteProject(t.Context(), "ghost"); !errors.Is(err, repos.ErrNotFound) {
		t.Errorf("DeleteProject(ghost) error = %v, want ErrNotFound", err)
	}
	if err := m.EditProject(t.Context(), "a", "b c", 1); !errors.Is(err, repos.ErrInvalidProject) {
		t.Errorf("EditProject(bad name) error = %v, want ErrInvalidProject", err)
	}
}
