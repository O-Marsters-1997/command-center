package store

import (
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/review/store/sqlc"
)

func stamp(t time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: t.UTC(), Valid: true}
}

func comments(rows []sqlc.ListReviewCommentsRow) []reconcile.ReviewComment {
	out := make([]reconcile.ReviewComment, len(rows))
	for i, r := range rows {
		out[i] = reconcile.ReviewComment{
			ID: r.ID, Tip: derive.SHA(r.Tip), Path: r.Path, Line: int(r.Line),
			Side: derive.Side(r.Side), Hunk: r.Hunk, Body: r.Body,
		}
	}
	return out
}
