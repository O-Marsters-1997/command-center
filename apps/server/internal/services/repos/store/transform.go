package store

import (
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/repo"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/repos/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/repos/store/sqlc"
)

func text(s string) pgtype.Text {
	return pgtype.Text{String: s, Valid: s != ""}
}

func stamp(t time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: t.UTC(), Valid: !t.IsZero()}
}

func toRepo(row sqlc.ListReposRow) (derive.Repo, error) {
	phase, err := repo.ParsePhase(row.State)
	if err != nil {
		return derive.Repo{}, fmt.Errorf("read repos.state of %s: %w", row.Name, err)
	}
	kind := repo.RefusalUnknown
	if row.RefusalKind.Valid {
		kind, err = repo.ParseRefusalKind(row.RefusalKind.String)
		if err != nil {
			return derive.Repo{}, fmt.Errorf("read repos.refusal_kind of %s: %w", row.Name, err)
		}
	}
	return derive.Repo{
		Name: row.Name, Remote: row.Remote, Phase: phase,
		RefusalKind: kind, Refusal: row.Refusal.String,
		SettingsSource: row.SettingsSource.String, SettingsReadAt: row.SettingsReadAt.Time,
		DefaultBranch: row.DefaultBranch.String,
		TrackedAt:     row.TrackedAt.Time, Project: row.Project.String,
		SeedPath: row.SeedPath.String,
	}, nil
}
