package reconcile

import (
	"context"
	"fmt"
	"time"

	"github.com/O-Marsters-1997/command-center/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/internal/store"
)

type (
	Activity         = store.Activity
	RunDetails       = store.RunDetails
	SessionRun       = store.SessionRun
	BoardTicketSpend = store.BoardTicketSpend
	PendingRun       = store.PendingRun
	RunSkeleton      = store.RunSkeleton
	LaunchRequest    = store.LaunchRequest
	EditRequest      = store.EditRequest
	EditTicketIntent = store.EditTicketIntent
	FollowUpPayload  = store.FollowUpPayload
)

func (m *Module) QueueLaunch(ctx context.Context, l LaunchRequest) error { return ErrNotImplemented }

func (m *Module) QueueEditTicket(ctx context.Context, e EditRequest) error { return ErrNotImplemented }

func (m *Module) QueueTrack(ctx context.Context, repo, seedPath string, at time.Time) (bool, error) {
	return false, ErrNotImplemented
}

func (m *Module) PendingEditTicketIntents(ctx context.Context) ([]EditTicketIntent, error) {
	return nil, ErrNotImplemented
}

func (m *Module) EditTicket(ctx context.Context, ticket, branch string, blockedBy []string) error {
	return ErrNotImplemented
}

func (m *Module) TrackPending(ctx context.Context, repo string) (bool, error) {
	return false, ErrNotImplemented
}

func (m *Module) FeatureFirstLaunch(ctx context.Context, feature string) (time.Time, error) {
	return time.Time{}, ErrNotImplemented
}

func (m *Module) RunDetails(ctx context.Context, id derive.RunID) (RunDetails, error) {
	return RunDetails{}, ErrNotImplemented
}

func (m *Module) SessionRunsForTicket(ctx context.Context, ticket string) ([]SessionRun, error) {
	return nil, ErrNotImplemented
}

func (m *Module) IntentHistory(ctx context.Context, since time.Time) ([]derive.IntentRecord, error) {
	return nil, ErrNotImplemented
}

func (m *Module) Activities(ctx context.Context) ([]Activity, error) { return nil, ErrNotImplemented }

func (m *Module) Events(ctx context.Context) ([]Event, error) { return nil, ErrNotImplemented }

func (m *Module) MergedWithdrawnTicket(ctx context.Context, url string) (Ticket, error) {
	return Ticket{}, ErrNotImplemented
}

func (m *Module) BoardTicketSpend(ctx context.Context, repo, feature string) (map[string]BoardTicketSpend, error) {
	return nil, ErrNotImplemented
}

func (m *Module) WithdrawHeld(ctx context.Context, id int64, now time.Time) error {
	return ErrNotImplemented
}

func (m *Module) IntentConsumed(ctx context.Context, id int64) (bool, error) {
	return false, ErrNotImplemented
}

func (m *Module) LatestRunLog(ctx context.Context, ticket string) (path string, ended bool, err error) {
	return "", false, ErrNotImplemented
}

func (m *Module) Raise(ctx context.Context, ticket derive.TicketURL, tip derive.SHA, at time.Time) (int64, error) {
	return 0, ErrNotImplemented
}

func (m *Module) PendingRunsAwaitingDisposition(ctx context.Context) ([]PendingRun, error) {
	runs, err := m.deps.Store.PendingRunsAwaitingDisposition(ctx)
	if err != nil {
		return nil, fmt.Errorf("read pending runs: %w", err)
	}
	return runs, nil
}

func (m *Module) RecordPrompt(ctx context.Context, run derive.RunID, prompt string) error {
	if err := m.deps.Store.RecordPrompt(ctx, int64(run), prompt); err != nil {
		return fmt.Errorf("record prompt: %w", err)
	}
	return nil
}

func (m *Module) RecordQuestion(ctx context.Context, run derive.RunID, question string) error {
	if err := m.deps.Store.RecordQuestion(ctx, int64(run), question); err != nil {
		return fmt.Errorf("record question: %w", err)
	}
	return nil
}

func (m *Module) InsertSessionRunSkeleton(ctx context.Context, r RunSkeleton) (derive.RunID, string, error) {
	id, session, err := m.deps.Store.InsertSessionRunSkeleton(ctx, r)
	if err != nil {
		return 0, "", fmt.Errorf("insert run skeleton: %w", err)
	}
	return derive.RunID(id), session, nil
}

func (m *Module) RequestChanges(
	ctx context.Context, ticket derive.TicketURL, payload FollowUpPayload, at time.Time,
) error {
	return ErrNotImplemented
}

func (m *Module) InsertCutFailedRun(ctx context.Context, r RunSkeleton, at time.Time) (derive.RunID, error) {
	id, err := m.deps.Store.InsertCutFailedRun(ctx, r, at)
	if err != nil {
		return 0, fmt.Errorf("insert cut-failed run: %w", err)
	}
	return derive.RunID(id), nil
}
