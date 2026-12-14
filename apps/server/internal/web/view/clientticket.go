package view

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/apperr"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
)

type ClientTicket struct {
	Seq uint64 `json:"seq"`
	InboxRow
}

func (r *Reader) ClientTicket(ctx context.Context, now time.Time, ref string, after uint64) (ClientTicket, error) {
	seq, err := r.awaitFrame(ctx, after)
	if err != nil {
		return ClientTicket{}, err
	}
	f, err := r.loadFrame(ctx, now, Params{})
	if err != nil {
		return ClientTicket{}, fmt.Errorf("load frame: %w", err)
	}
	tickets := make([]derive.Ticket, len(f.snap.Entries))
	for i, e := range f.snap.Entries {
		tickets[i] = e.Ticket
	}
	url, err := ResolveTicket(tickets, ref)
	switch {
	case errors.Is(err, ErrNoTicket):
		return ClientTicket{}, fmt.Errorf("%w: %w", apperr.NotFound(err.Error()), err)
	case errors.Is(err, ErrAmbiguousTicket):
		return ClientTicket{}, fmt.Errorf("%w: %w", apperr.Conflict(err.Error()), err)
	case err != nil:
		return ClientTicket{}, err
	}
	rows, err := r.spentRows(ctx, f)
	if err != nil {
		return ClientTicket{}, err
	}
	entry, _ := f.snap.Entry(url)
	machine, _ := os.Hostname()
	for _, row := range rows {
		if derive.TicketURL(row.URL) == url {
			return ClientTicket{Seq: seq, InboxRow: inboxRow(f, row, entry, machine)}, nil
		}
	}
	return ClientTicket{}, fmt.Errorf("%w: %q", ErrNoTicket, ref)
}
