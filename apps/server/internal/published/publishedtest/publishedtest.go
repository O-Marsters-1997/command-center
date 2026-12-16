package publishedtest

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/published"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/stream"
)

func Publish(ctx context.Context, rec *reconcile.Module, board *published.Board, now time.Time) error {
	in, err := rec.Load(ctx)
	if err != nil {
		return fmt.Errorf("load plan input: %w", err)
	}
	f, err := rec.Frame(ctx, now, in.Obs, derive.Observation{})
	if err != nil {
		return fmt.Errorf("frame at %v: %w", now, err)
	}
	if err := board.Publish(ctx, f); err != nil {
		return fmt.Errorf("publish frame: %w", err)
	}
	return nil
}

func Board(t *testing.T, rec *reconcile.Module, now time.Time) *published.Board {
	t.Helper()
	board := published.New(stream.Discard{})
	if err := Publish(t.Context(), rec, board, now); err != nil {
		t.Fatalf("Publish(%v): %v", now, err)
	}
	return board
}
