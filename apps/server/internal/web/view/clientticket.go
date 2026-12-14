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

func (r *Reader) awaitTicket(
	ctx context.Context, now time.Time, ref string, after uint64,
) (uint64, frame, derive.TicketURL, error) {
	seq, err := r.awaitFrame(ctx, after)
	if err != nil {
		return 0, frame{}, "", err
	}
	f, err := r.loadFrame(ctx, now, Params{})
	if err != nil {
		return 0, frame{}, "", fmt.Errorf("load frame: %w", err)
	}
	tickets := make([]derive.Ticket, len(f.snap.Entries))
	for i, e := range f.snap.Entries {
		tickets[i] = e.Ticket
	}
	url, err := ResolveTicket(tickets, ref)
	switch {
	case errors.Is(err, ErrNoTicket):
		return 0, frame{}, "", apperr.NotFound(err.Error())
	case errors.Is(err, ErrAmbiguousTicket):
		return 0, frame{}, "", apperr.Conflict(err.Error())
	case err != nil:
		return 0, frame{}, "", err
	}
	return seq, f, url, nil
}

func (r *Reader) ClientTicket(ctx context.Context, now time.Time, ref string, after uint64) (ClientTicket, error) {
	seq, f, url, err := r.awaitTicket(ctx, now, ref, after)
	if err != nil {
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
	return ClientTicket{}, apperr.NotFound(fmt.Sprintf("%v: %q has no row", ErrNoTicket, ref))
}
