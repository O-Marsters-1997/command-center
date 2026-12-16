package loop

import (
	"cmp"
	"context"
	"fmt"
	"slices"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
)

func (l *Loop) applyLaunchPauseIntents(ctx context.Context, in derive.Input) error {
	intents := append(pendingIntents(in, derive.VerbPauseLaunch), pendingIntents(in, derive.VerbResumeLaunch)...)
	slices.SortFunc(intents, func(a, b derive.Intent) int { return cmp.Compare(a.ID, b.ID) })
	return l.consumeEach(ctx, intents, func(intent derive.Intent) (handled, error) {
		if err := l.reconcile.SetLaunchPause(ctx, intent.Verb == derive.VerbPauseLaunch, l.clock.Now()); err != nil {
			return handled{}, fmt.Errorf("set launch pause: %w", err)
		}
		return succeeded, nil
	})
}
