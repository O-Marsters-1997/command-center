package store

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/delivery"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store/sqlc"
)

// RecordPush persists the tip against which later ticks suppress duplicate pushes and PR creation.
func (s *Store) RecordPush(ctx context.Context, p Push) error {
	matches := p.Protected
	if matches == nil {
		matches = []delivery.PathMatch{}
	}
	protected, err := encodeJSON("push protected paths", matches)
	if err != nil {
		return err
	}
	err = s.q.RecordPush(ctx, sqlc.RecordPushParams{
		Protected:     protected,
		TicketID:      string(p.Ticket),
		PushedTip:     string(p.Tip),
		BaseBranch:    p.BaseBranch,
		BaseSHAAtPush: string(p.BaseSHA),
		PushedAt:      p.At.UTC(),
	})
	if err != nil {
		return fmt.Errorf("record push for %s: %w", p.Ticket, err)
	}
	if err := s.ResetCheckingTicks(ctx, p.Ticket); err != nil {
		return fmt.Errorf("reset checking ticks for %s: %w", p.Ticket, err)
	}
	return nil
}

// RestackedSinceLastPush authorizes lease-force pushes when a restack is at or after the last push.
func (s *Store) RestackedSinceLastPush(ctx context.Context) (map[derive.TicketURL]bool, error) {
	rows, err := s.q.RestackedSinceLastPush(ctx, string(EventRestacked))
	if err != nil {
		return nil, fmt.Errorf("select restacked tickets: %w", err)
	}

	restacked := map[derive.TicketURL]bool{}
	for _, ticketID := range rows {
		if !ticketID.Valid {
			continue
		}
		restacked[derive.TicketURL(ticketID.String)] = true
	}
	return restacked, nil
}

// LastPushedTips returns the latest recorded pushed tip per ticket.
func (s *Store) LastPushedTips(ctx context.Context) (map[derive.TicketURL]derive.SHA, error) {
	pushes, err := s.latestPushes(ctx)
	if err != nil {
		return nil, err
	}

	tips := make(map[derive.TicketURL]derive.SHA, len(pushes))
	for ticketID, push := range pushes {
		tips[ticketID] = push.PushedTip
	}
	return tips, nil
}

func (s *Store) latestPushes(ctx context.Context) (map[derive.TicketURL]derive.PushRow, error) {
	rows, err := s.q.ListLatestPushes(ctx)
	if err != nil {
		return nil, fmt.Errorf("select latest pushes: %w", err)
	}

	pushes := map[derive.TicketURL]derive.PushRow{}
	for _, r := range rows {
		var protected []delivery.PathMatch
		if err := json.Unmarshal(r.Protected, &protected); err != nil {
			return nil, fmt.Errorf("read pushes.protected for %s: %w", r.TicketID, err)
		}
		pushes[derive.TicketURL(r.TicketID)] = derive.PushRow{
			PushedTip:     derive.SHA(r.PushedTip),
			BaseBranch:    r.BaseBranch,
			BaseSHAAtPush: derive.SHA(r.BaseSHAAtPush),
			PushedAt:      r.PushedAt,
			Protected:     protected,
		}
	}
	return pushes, nil
}

func decodeDenied(detail string) []delivery.PathMatch {
	var matches []delivery.PathMatch
	if err := json.Unmarshal([]byte(detail), &matches); err != nil || len(matches) == 0 {
		return []delivery.PathMatch{{Path: detail}}
	}
	return matches
}

// PushFacts blocks automatic retries after failures but not refusals.
func (s *Store) PushFacts(ctx context.Context) (map[derive.TicketURL]derive.PushFact, error) {
	kinds, err := encodeJSON("push fact kinds", []EventKind{EventPushRefused, EventPushFailed})
	if err != nil {
		return nil, err
	}
	rows, err := s.q.ListPushFacts(ctx, kinds)
	if err != nil {
		return nil, fmt.Errorf("select push facts: %w", err)
	}

	facts := map[derive.TicketURL]derive.PushFact{}
	for _, row := range rows {
		if !row.TicketID.Valid {
			continue
		}
		kind, err := ParseEventKind(row.Kind)
		if err != nil {
			return nil, fmt.Errorf("read events.kind for %s: %w", row.TicketID.String, err)
		}
		if kind == EventPushRefused {
			facts[derive.TicketURL(row.TicketID.String)] = derive.PushFact{Refused: true, Denied: decodeDenied(row.Detail)}
		}
		if kind == EventPushFailed {
			facts[derive.TicketURL(row.TicketID.String)] = derive.PushFact{Failed: true}
		}
	}
	return facts, nil
}
