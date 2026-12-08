package loop

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/git"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/repos"
)

type ValidateFunc func(ctx context.Context, dataDir string, r repos.Repo, now time.Time) (repos.Repo, error)

type RemoteFunc func(ctx context.Context, fullName string) (string, error)

func (l *Loop) validateCloningRepos(ctx context.Context) error {
	tracked, err := l.repos.Repos(ctx)
	if err != nil {
		return fmt.Errorf("list repos: %w", err)
	}
	var failures []error
	for _, repo := range tracked {
		if repo.Phase != derive.RepoCloning {
			continue
		}
		settled, err := l.validate(ctx, l.cfg.DataDir, repo, l.clock.Now())
		if err != nil {
			failures = append(failures, fmt.Errorf("validate %s: %w", repo.Name, err))
			continue
		}
		if err := l.repos.SetRepoState(ctx, settled); err != nil {
			return fmt.Errorf("set state of %s: %w", repo.Name, err)
		}
	}
	if len(failures) == 0 {
		return nil
	}
	return l.recordTickError(ctx, errors.Join(failures...).Error())
}

func (l *Loop) recordTickError(ctx context.Context, message string) error {
	if err := l.reconcile.RecordTickError(ctx, l.clock.Now(), message); err != nil {
		return fmt.Errorf("record tick error: %w", err)
	}
	return nil
}

func (l *Loop) applyTrackIntents(ctx context.Context, in derive.Input) error {
	return l.eachPendingIntent(ctx, in, derive.VerbTrack, func(intent derive.Intent) (handled, error) {
		tracked, err := l.repos.Repos(ctx)
		if err != nil {
			return handled{}, fmt.Errorf("list repos: %w", err)
		}
		repo, ok := findRepo(tracked, string(intent.Ticket))
		if ok && repo.Phase == derive.RepoReady {
			return succeeded, nil
		}
		if !ok {
			repo = repos.Repo{Name: string(intent.Ticket), TrackedAt: l.clock.Now()}
		}
		repo.SeedPath = intent.Payload
		if repo.Remote == "" {
			remote, err := l.remoteOf(ctx, repo.Name)
			if err != nil {
				if upsertErr := l.repos.UpsertRepo(ctx, repos.Refuse(repo, derive.RefusalClone, err.Error())); upsertErr != nil {
					return handled{}, fmt.Errorf("refuse %s: %w", repo.Name, upsertErr)
				}
				return failedWith(err.Error()), nil
			}
			repo.Remote = remote
		}
		repo.Phase, repo.RefusalKind, repo.Refusal = derive.RepoCloning, derive.RefusalUnknown, ""
		if err := l.repos.UpsertRepo(ctx, repo); err != nil {
			return handled{}, fmt.Errorf("start cloning %s: %w", repo.Name, err)
		}
		return succeeded, nil
	})
}

func (l *Loop) applyRepoRefreshIntents(ctx context.Context, in derive.Input) error {
	return l.eachPendingIntent(ctx, in, derive.VerbRefreshRepo, func(intent derive.Intent) (handled, error) {
		tracked, err := l.repos.Repos(ctx)
		if err != nil {
			return handled{}, fmt.Errorf("list repos: %w", err)
		}
		repo, ok := findRepo(tracked, string(intent.Ticket))
		if !ok {
			return failedWith("the repo is not tracked"), nil
		}
		if repo.Phase == derive.RepoCloning {
			return succeeded, nil
		}
		settled, err := l.validate(ctx, l.cfg.DataDir, repo, l.clock.Now())
		if err != nil {
			return failedWith(err.Error()), nil
		}
		if err := l.repos.SetRepoState(ctx, settled); err != nil {
			return handled{}, fmt.Errorf("set state of %s: %w", repo.Name, err)
		}
		return succeeded, nil
	})
}

func findRepo(tracked []repos.Repo, name string) (repos.Repo, bool) {
	i := slices.IndexFunc(tracked, func(r repos.Repo) bool { return strings.EqualFold(r.Name, name) })
	if i < 0 {
		return repos.Repo{}, false
	}
	return tracked[i], true
}

func RepoNameForDir(ctx context.Context, dir string, tracked []repos.Repo) (name string, ok bool) {
	origin, err := git.OriginURL(ctx, dir)
	if err != nil {
		return "", false
	}
	for _, r := range tracked {
		if git.SameRemote(origin, r.Remote) {
			return r.Name, true
		}
	}
	return "", false
}
