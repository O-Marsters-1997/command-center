package repos

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/tracker"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/handlers"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/repos/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/repos/store"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/stream"
)

type (
	Repo       = derive.Repo
	Project    = derive.Project
	NewProject = derive.NewProject
)

const (
	MinHue = derive.MinHue
	MaxHue = derive.MaxHue
)

var (
	ProjectNamePattern = derive.ProjectNamePattern
	ErrProjectExists   = derive.ErrProjectExists
	ErrInvalidProject  = derive.ErrInvalidProject
	ErrNotFound        = derive.ErrNotFound
)

type Clock interface{ Now() time.Time }

type Deps struct {
	Store     Store
	Resolve   tracker.Resolver
	Clock     Clock
	Publisher stream.Publisher
	Logger    *slog.Logger
}

type Module struct{ deps Deps }

func Build(deps Deps) *Module { return &Module{deps: deps} }

func New(
	pool *pgxpool.Pool, resolve tracker.Resolver, clock Clock, publisher stream.Publisher, logger *slog.Logger,
) *Module {
	return Build(Deps{Store: store.New(pool), Resolve: resolve, Clock: clock, Publisher: publisher, Logger: logger})
}

func (m *Module) Routes(mux *http.ServeMux) {
	log := m.deps.Logger
	mux.Handle("POST /api/projects", handlers.Serve(log, handlers.DecodeForm[projectForm], m.createProject, m.redirect))
	mux.Handle("POST /api/projects/{name}", handlers.Serve(log, handlers.DecodeForm[projectForm], m.editProject, m.redirect))
	mux.Handle("POST /api/projects/{name}/delete",
		handlers.Serve(log, handlers.DecodeForm[projectForm], m.deleteProject, m.redirect))
	mux.Handle("POST /api/repos/{owner}/{name}/project",
		handlers.Serve(log, handlers.DecodeForm[projectForm], m.setRepoProject, m.redirect))
}

func (m *Module) Repos(ctx context.Context) ([]Repo, error) {
	repos, err := m.deps.Store.Repos(ctx)
	if err != nil {
		return nil, fmt.Errorf("read repos: %w", err)
	}
	return repos, nil
}

func (m *Module) Projects(ctx context.Context) ([]Project, error) {
	projects, err := m.deps.Store.Projects(ctx)
	if err != nil {
		return nil, fmt.Errorf("read projects: %w", err)
	}
	return projects, nil
}

func (m *Module) UpsertRepo(ctx context.Context, r Repo) error {
	if err := m.deps.Store.UpsertRepo(ctx, r); err != nil {
		return fmt.Errorf("write repo: %w", err)
	}
	return nil
}

func (m *Module) SetRepoState(ctx context.Context, r Repo) error {
	if err := m.deps.Store.SetRepoState(ctx, r); err != nil {
		return fmt.Errorf("write repo state: %w", err)
	}
	return nil
}

func (m *Module) CreateProject(ctx context.Context, p NewProject) error {
	if err := m.deps.Store.CreateProject(ctx, p); err != nil {
		return fmt.Errorf("write project: %w", err)
	}
	return nil
}

func (m *Module) EditProject(ctx context.Context, name, newName string, hue int) error {
	if err := m.deps.Store.EditProject(ctx, name, newName, hue); err != nil {
		return fmt.Errorf("write project edit: %w", err)
	}
	return nil
}

func (m *Module) DeleteProject(ctx context.Context, name string) error {
	if err := m.deps.Store.DeleteProject(ctx, name); err != nil {
		return fmt.Errorf("write project delete: %w", err)
	}
	return nil
}

func (m *Module) SetRepoProject(ctx context.Context, repo, project string) error {
	if err := m.deps.Store.SetRepoProject(ctx, repo, project); err != nil {
		return fmt.Errorf("write repo project: %w", err)
	}
	return nil
}
