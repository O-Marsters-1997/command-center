package view

import (
	"errors"
	"fmt"
	"path"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
)

var (
	ErrNoTicket        = errors.New("no tracked ticket matches")
	ErrAmbiguousTicket = errors.New("several tracked tickets match")
)

func ResolveTicket(tickets []derive.Ticket, ref string) (derive.TicketURL, error) {
	var matches []derive.TicketURL
	for _, t := range tickets {
		if string(t.URL) == ref || t.Repo+"#"+path.Base(string(t.URL)) == ref {
			matches = append(matches, t.URL)
		}
	}
	switch len(matches) {
	case 0:
		return "", fmt.Errorf("%w: %q", ErrNoTicket, ref)
	case 1:
		return matches[0], nil
	}
	return "", fmt.Errorf("%w: %q", ErrAmbiguousTicket, ref)
}
