package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/O-Marsters-1997/command-center/internal/services/repos/derive"
	"github.com/O-Marsters-1997/command-center/internal/services/repos/store/sqlc"
)

type Store struct {
	pool *pgxpool.Pool
	q    *sqlc.Queries
}

func New(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool, q: sqlc.New(pool)}
}

func isUniqueViolation(err error, constraint string) bool {
	pgErr, ok := errors.AsType[*pgconn.PgError](err)
	return ok && pgErr.Code == "23505" && pgErr.ConstraintName == constraint
}

func matchedRow(n int64, err error, what string) error {
	if err != nil {
		return fmt.Errorf("%s: %w", what, err)
	}
	if n == 0 {
		return fmt.Errorf("%s: %w", what, derive.ErrNotFound)
	}
	return nil
}

func (s *Store) Repos(ctx context.Context) ([]derive.Repo, error) {
	rows, err := s.q.ListRepos(ctx)
	if err != nil {
		return nil, fmt.Errorf("select repos: %w", err)
	}
	repos := make([]derive.Repo, 0, len(rows))
	for _, row := range rows {
		r, err := toRepo(row)
		if err != nil {
			return nil, err
		}
		repos = append(repos, r)
	}
	return repos, nil
}

func (s *Store) UpsertRepo(ctx context.Context, r derive.Repo) error {
	err := s.q.UpsertRepo(ctx, sqlc.UpsertRepoParams{
		Name: r.Name, Remote: r.Remote, State: string(r.Phase),
		RefusalKind: text(string(r.RefusalKind)), Refusal: text(r.Refusal),
		TrackedAt: stamp(r.TrackedAt), SeedPath: text(r.SeedPath),
	})
	if err != nil {
		return fmt.Errorf("upsert repo %s: %w", r.Name, err)
	}
	return nil
}

func (s *Store) SetRepoState(ctx context.Context, r derive.Repo) error {
	n, err := s.q.SetRepoState(ctx, sqlc.SetRepoStateParams{
		Name: r.Name, State: string(r.Phase),
		RefusalKind: text(string(r.RefusalKind)), Refusal: text(r.Refusal),
		SettingsSource: text(r.SettingsSource), SettingsReadAt: stamp(r.SettingsReadAt),
	})
	return matchedRow(n, err, fmt.Sprintf("set repo %s phase %s", r.Name, r.Phase))
}

func (s *Store) Projects(ctx context.Context) ([]derive.Project, error) {
	rows, err := s.q.ListProjects(ctx)
	if err != nil {
		return nil, fmt.Errorf("select projects: %w", err)
	}
	repos, err := s.Repos(ctx)
	if err != nil {
		return nil, fmt.Errorf("select repos: %w", err)
	}
	projects := make([]derive.Project, len(rows))
	for i, row := range rows {
		projects[i] = derive.Project{Name: row.Name, Hue: int(row.Hue)}
	}
	return derive.Group(projects, repos), nil
}

func (s *Store) CreateProject(ctx context.Context, p derive.NewProject) error {
	if !derive.ValidProject(p.Name, p.Hue) {
		return fmt.Errorf("create project %q with hue %d: %w", p.Name, p.Hue, derive.ErrInvalidProject)
	}
	return s.inTx(ctx, func(q *sqlc.Queries) error {
		id, err := q.CreateProject(ctx, sqlc.CreateProjectParams{Name: p.Name, Hue: int16(p.Hue), CreatedAt: stamp(p.At)})
		if isUniqueViolation(err, "projects_name_key") {
			return fmt.Errorf("create project %q: %w", p.Name, derive.ErrProjectExists)
		}
		if err != nil {
			return fmt.Errorf("create project %q: %w", p.Name, err)
		}
		for _, repo := range p.Repos {
			if err := setRepoProjectID(ctx, q, repo, pgtype.Int8{Int64: id, Valid: true}); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Store) SetRepoProject(ctx context.Context, repo, project string) error {
	var id pgtype.Int8
	if project != "" {
		projectID, err := s.q.GetProjectID(ctx, project)
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("project %q: %w", project, derive.ErrNotFound)
		}
		if err != nil {
			return fmt.Errorf("select project %q: %w", project, err)
		}
		id = pgtype.Int8{Int64: projectID, Valid: true}
	}
	return setRepoProjectID(ctx, s.q, repo, id)
}

func setRepoProjectID(ctx context.Context, q *sqlc.Queries, repo string, id pgtype.Int8) error {
	n, err := q.SetRepoProjectID(ctx, sqlc.SetRepoProjectIDParams{Name: repo, ProjectID: id})
	if err != nil {
		return fmt.Errorf("set project of repo %s: %w", repo, err)
	}
	if n == 0 {
		return fmt.Errorf("repo %q: %w", repo, derive.ErrNotFound)
	}
	return nil
}

func (s *Store) EditProject(ctx context.Context, name, newName string, hue int) error {
	if !derive.ValidProject(newName, hue) {
		return fmt.Errorf("edit project %q to %q with hue %d: %w", name, newName, hue, derive.ErrInvalidProject)
	}
	n, err := s.q.EditProject(ctx, sqlc.EditProjectParams{OldName: name, NewName: newName, Hue: int16(hue)})
	if isUniqueViolation(err, "projects_name_key") {
		return fmt.Errorf("edit project %q to %q: %w", name, newName, derive.ErrProjectExists)
	}
	if err != nil {
		return fmt.Errorf("edit project %q: %w", name, err)
	}
	if n == 0 {
		return fmt.Errorf("project %q: %w", name, derive.ErrNotFound)
	}
	return nil
}

func (s *Store) DeleteProject(ctx context.Context, name string) error {
	n, err := s.q.DeleteProject(ctx, name)
	if err != nil {
		return fmt.Errorf("delete project %q: %w", name, err)
	}
	return matchedRow(n, nil, fmt.Sprintf("project %q", name))
}

func (s *Store) inTx(ctx context.Context, fn func(q *sqlc.Queries) error) (err error) {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	tx, err := s.pool.Begin(context.WithoutCancel(ctx))
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	if err := fn(s.q.WithTx(tx)); err != nil {
		if rbErr := tx.Rollback(context.WithoutCancel(ctx)); rbErr != nil && !errors.Is(rbErr, pgx.ErrTxClosed) {
			return errors.Join(err, rbErr)
		}
		return err
	}
	if err := tx.Commit(context.WithoutCancel(ctx)); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	return nil
}
