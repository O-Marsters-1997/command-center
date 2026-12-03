package loop

import (
	"context"
	"errors"
	"fmt"

	"github.com/O-Marsters-1997/command-center/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/internal/services/reconcile/store"
)

func (l *Loop) applyImportIntents(ctx context.Context) error {
	return l.eachPendingIntent(ctx, derive.VerbImport, func(intent derive.Intent) (handled, error) {
		return succeeded, l.importFeature(ctx, string(intent.Ticket), intent.Payload)
	})
}

func (l *Loop) importFeature(ctx context.Context, feature, onlyRepo string) error {
	lastObs, _, err := l.reconcile.LastObservation(ctx)
	if err != nil {
		return fmt.Errorf("last observation: %w", err)
	}
	matched, err := l.repos.FeatureTickets(ctx, feature, onlyRepo, lastObs.Settings)
	if err != nil {
		return fmt.Errorf("read feature tickets: %w", err)
	}

	err = l.reconcile.ImportTickets(ctx, feature, onlyRepo, matched, l.clock.Now())
	var conflict *reconcile.FeatureConflictError
	var closure *reconcile.FeatureClosureError
	switch {
	case errors.As(err, &conflict):
		err = l.reconcile.RecordImportRefusal(ctx, feature, conflict.URL, conflict.Error(), l.clock.Now())
	case errors.As(err, &closure):
		err = l.reconcile.RecordImportRefusal(ctx, feature, "", closure.Error(), l.clock.Now())
	}
	if err != nil {
		return fmt.Errorf("import tickets for %s: %w", feature, err)
	}
	return nil
}

func (l *Loop) applyEditTicketIntents(ctx context.Context) error {
	intents, err := l.reconcile.PendingEditTicketIntents(ctx)
	if err != nil {
		return fmt.Errorf("list pending edit-ticket intents: %w", err)
	}

	now := l.clock.Now()
	for _, intent := range intents {
		err := l.reconcile.EditTicket(ctx, intent.TicketID, intent.Branch, intent.BlockedBy)
		var closure *reconcile.FeatureClosureError
		switch {
		case errors.As(err, &closure):
			if err := l.reconcile.RecordImportRefusal(ctx, closure.Feature, "", closure.Error(), now); err != nil {
				return fmt.Errorf("record import refusal for %s: %w", intent.TicketID, err)
			}
		case err != nil:
			return fmt.Errorf("edit %s: %w", intent.TicketID, err)
		}
		consumption := store.Consumption{At: now, Outcome: derive.IntentDone}
		if err := l.reconcile.Consume(ctx, intent.ID, consumption); err != nil {
			return fmt.Errorf("consume intent %d for %s: %w", intent.ID, intent.TicketID, err)
		}
	}
	return nil
}
