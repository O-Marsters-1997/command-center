package repos

import "context"

type Store interface {
	Repos(ctx context.Context) ([]Repo, error)
	UpsertRepo(ctx context.Context, r Repo) error
	SetRepoState(ctx context.Context, r Repo) error
	Projects(ctx context.Context) ([]Project, error)
	CreateProject(ctx context.Context, p NewProject) error
	EditProject(ctx context.Context, name, newName string, hue int) error
	DeleteProject(ctx context.Context, name string) error
	SetRepoProject(ctx context.Context, repo, project string) error
}
