package store

import (
	"context"
	"fmt"
	"strings"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
)

// RefreshFacts gates automatic retries after refusal or verification failure, but not manual refreshes.
func (s *Store) RefreshFacts(ctx context.Context) (map[derive.TicketURL]derive.RefreshFact, error) {
	outcomes, err := s.latestRefreshOutcomes(ctx)
	if err != nil {
		return nil, fmt.Errorf("read latest refresh outcomes: %w", err)
	}
	facts := make(map[derive.TicketURL]derive.RefreshFact, len(outcomes))
	for ticketID, o := range outcomes {
		if o.Kind == EventMergeAborted {
			at, _ := parseConflictDetail(o.Detail)
			facts[ticketID] = derive.RefreshFact{Held: option.Some(at)}
			continue
		}
		fact := derive.RefreshFact{Tried: true}
		if o.Kind == EventRefreshRefused {
			fact.Refused, fact.Reason = true, o.Detail
		}
		fact.Advanced = o.Advanced
		if at, ok := parseConflictDetail(o.Detail); ok && o.Kind == EventRefreshConflicted {
			fact.Conflict = option.Some(at)
		}
		facts[ticketID] = fact
	}
	return facts, nil
}

func parseConflictDetail(detail string) (derive.ConflictAt, bool) {
	fields := strings.SplitN(detail, " ", 3)
	if len(fields) < 3 {
		return derive.ConflictAt{}, false
	}
	return derive.ConflictAt{BranchTip: derive.SHA(fields[0]), BaseTip: derive.SHA(fields[1])}, true
}

// RefreshOutcome holds a ticket's latest refresh-domain event.
type RefreshOutcome struct {
	Kind     EventKind
	Detail   string
	Advanced bool
}

func (s *Store) latestRefreshOutcomes(ctx context.Context) (map[derive.TicketURL]RefreshOutcome, error) {
	kinds, err := encodeJSON("refresh outcome kinds", []EventKind{
		EventRefreshRefused, EventRefreshConflicted, EventRefreshed, EventRestacked, EventMergeAborted,
	})
	if err != nil {
		return nil, err
	}
	rows, err := s.q.ListLatestRefreshOutcomes(ctx, kinds)
	if err != nil {
		return nil, fmt.Errorf("select refresh outcomes: %w", err)
	}

	outcomes := map[derive.TicketURL]RefreshOutcome{}
	for _, row := range rows {
		if !row.TicketID.Valid {
			continue
		}
		kind, err := ParseEventKind(row.Kind)
		if err != nil {
			return nil, fmt.Errorf("read events.kind for %s: %w", row.TicketID.String, err)
		}
		outcomes[derive.TicketURL(row.TicketID.String)] = RefreshOutcome{Kind: kind, Detail: row.Detail,
			Advanced: row.Advanced}
	}
	return outcomes, nil
}
