package repos

import (
	"context"
	"fmt"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/gh"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/git"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/repo"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
)

func Validate(ctx context.Context, dataDir string, r Repo, now time.Time) (Repo, error) {
	settings, err := gh.CLI{}.ReadRepoSettings(ctx, r.Name)
	if err != nil {
		return r, fmt.Errorf("check %s on github: %w", r.Name, err)
	}
	r.DefaultBranch = settings.DefaultBranch
	kind, reason := repo.Refusal(repo.MergeSettings(settings))
	if kind != repo.RefusalUnknown {
		return Refuse(r, kind, reason), nil
	}

	checkout := config.CheckoutPath(dataDir, r.Name)
	if err := git.EnsureCheckout(ctx, r.Name, r.Remote, r.SeedPath, checkout); err != nil {
		return Refuse(r, repo.RefusalClone, err.Error()), nil
	}
	_, source, err := ReadSettings(ctx, checkout)
	if err != nil {
		return Refuse(r, repo.RefusalSettingsParse, err.Error()), nil
	}

	r.Phase, r.RefusalKind, r.Refusal = repo.Ready, repo.RefusalUnknown, ""
	r.SettingsSource, r.SettingsReadAt = string(source), now
	return r, nil
}

func ReadSettings(ctx context.Context, checkout string) (derive.RepoSettings, config.Source, error) {
	found, err := git.HasFile(ctx, checkout, config.SettingsRef, config.SettingsFile)
	if err != nil {
		return derive.RepoSettings{}, "", fmt.Errorf("look for %s on %s: %w", config.SettingsFile, config.SettingsRef, err)
	}
	var body []byte
	if found {
		text, err := git.ShowFile(ctx, checkout, config.SettingsRef, config.SettingsFile)
		if err != nil {
			return derive.RepoSettings{}, "", fmt.Errorf("read %s on %s: %w", config.SettingsFile, config.SettingsRef, err)
		}
		body = []byte(text)
	}
	settings, source, err := config.ReadRepoSettings(body, found)
	if err != nil {
		return derive.RepoSettings{}, "", fmt.Errorf("parse %s on %s: %w", config.SettingsFile, config.SettingsRef, err)
	}
	return reconcile.Settings(settings), source, nil
}

func Refuse(r Repo, kind repo.RefusalKind, reason string) Repo {
	r.Phase, r.RefusalKind, r.Refusal = repo.Refused, kind, reason
	return r
}
