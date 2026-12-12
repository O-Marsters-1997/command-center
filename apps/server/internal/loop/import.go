package loop

import (
	"context"
	"errors"
	"fmt"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
)

func (l *Loop) applyImportIntents(ctx context.Context, in derive.Input) error {
	return l.eachPendingIntent(ctx, in, derive.VerbImport, func(intent derive.Intent) (handled, error) {
		return succeeded, l.importFeature(ctx, in, string(intent.Ticket), intent.Payload)
	})
}

func (l *Loop) importFeature(ctx context.Context, in derive.Input, feature, onlyRepo string) error {
	matched, err := l.repos.FeatureTickets(ctx, feature, onlyRepo, in.Obs.Settings)
	if err != nil {
		return fmt.Errorf("read feature tickets: %w", err)
	}

	err = l.reconcile.ImportTickets(ctx, feature, onlyRepo, matched, l.clock.Now())
	var conflict *reconcile.FeatureConflictError
	var closure *reconcile.FeatureClosureError
	switch {
	case errors.As(err, &conflict):
		err = l.reconcile.RecordImportRefusal(
			ctx, feature, repoOfImported(matched, conflict.URL), conflict.URL, conflict.Error(), l.clock.Now())
	case errors.As(err, &closure):
		err = l.reconcile.RecordImportRefusal(
			ctx, feature, repoOfImported(matched, closure.URL), "", closure.Error(), l.clock.Now())
	}
	if err != nil {
		return fmt.Errorf("import tickets for %s: %w", feature, err)
	}
	return nil
}

func repoOfImported(tickets []reconcile.ImportedTicket, url string) string {
	for _, t := range tickets {
		if t.URL == url {
			return t.Repo
		}
	}
	return ""
}

func (l *Loop) applyEditTicketIntents(ctx context.Context, in derive.Input) error {
	now := l.clock.Now()
	byURL := ticketsByURL(in.Tickets)
	for _, intent := range in.Edits {
		err := l.reconcile.EditTicket(ctx, intent.TicketID, intent.Branch, intent.BlockedBy)
		var closure *reconcile.FeatureClosureError
		switch {
		case errors.As(err, &closure):
			repo := byURL[derive.TicketURL(closure.URL)].Repo
			if err := l.reconcile.RecordImportRefusal(ctx, closure.Feature, repo, "", closure.Error(), now); err != nil {
				return fmt.Errorf("record import refusal for %s: %w", intent.TicketID, err)
			}
		case err != nil:
			return fmt.Errorf("edit %s: %w", intent.TicketID, err)
		}
		consumption := reconcile.Consumption{At: now, Outcome: derive.IntentDone}
		if err := l.reconcile.Consume(ctx, intent.ID, consumption); err != nil {
			return fmt.Errorf("consume intent %d for %s: %w", intent.ID, intent.TicketID, err)
		}
	}
	return nil
}
