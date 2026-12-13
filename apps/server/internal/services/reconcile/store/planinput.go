package store

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
)

func (s *Store) autoHistories(ctx context.Context) (map[derive.TicketURL]derive.AutoHistory, error) {
	rows, err := s.q.AutoHistories(ctx)
	if err != nil {
		return nil, fmt.Errorf("select auto histories: %w", err)
	}
	out := make(map[derive.TicketURL]derive.AutoHistory, len(rows))
	for _, row := range rows {
		out[derive.TicketURL(row.TicketID)] = derive.AutoHistory{Rounds: int(row.Rounds), LastTip: derive.SHA(row.LastTip)}
	}
	return out, nil
}

// VerdictFacts measures checking time in successful ticks rather than wall time.
func (s *Store) VerdictFacts(ctx context.Context) (derive.VerdictFacts, error) {
	pushRows, err := s.latestPushes(ctx)
	if err != nil {
		return derive.VerdictFacts{}, fmt.Errorf("read latest pushes: %w", err)
	}
	checkingTicks, err := s.checkingTicks(ctx)
	if err != nil {
		return derive.VerdictFacts{}, fmt.Errorf("read checking ticks: %w", err)
	}
	checkingFor := make(map[derive.TicketURL]time.Duration, len(checkingTicks))
	for url, ticks := range checkingTicks {
		checkingFor[url] = time.Duration(ticks) * TickPeriod
	}
	return derive.VerdictFacts{PushRows: pushRows, CheckingFor: checkingFor}, nil
}

func (s *Store) PlanInput(ctx context.Context) (derive.Input, error) {
	tickets, err := s.Tickets(ctx)
	if err != nil {
		return derive.Input{}, fmt.Errorf("read tickets: %w", err)
	}
	obs, observed, err := s.LastObservation(ctx)
	if err != nil {
		return derive.Input{}, fmt.Errorf("read last observation: %w", err)
	}
	memberships, err := s.launchMemberships(ctx)
	if err != nil {
		return derive.Input{}, fmt.Errorf("read launch memberships: %w", err)
	}
	runs, err := s.LatestRunsByTicket(ctx)
	if err != nil {
		return derive.Input{}, fmt.Errorf("read latest runs: %w", err)
	}
	pushes, err := s.PushFacts(ctx)
	if err != nil {
		return derive.Input{}, fmt.Errorf("read push facts: %w", err)
	}
	refreshes, err := s.RefreshFacts(ctx)
	if err != nil {
		return derive.Input{}, fmt.Errorf("read refresh facts: %w", err)
	}
	intents, err := s.PendingIntentsByTicket(ctx)
	if err != nil {
		return derive.Input{}, fmt.Errorf("read pending intents: %w", err)
	}
	latest, err := s.LatestRowIntents(ctx)
	if err != nil {
		return derive.Input{}, fmt.Errorf("read latest intents: %w", err)
	}
	repos, err := s.repoStatuses(ctx)
	if err != nil {
		return derive.Input{}, err
	}
	restacked, err := s.RestackedSinceLastPush(ctx)
	if err != nil {
		return derive.Input{}, fmt.Errorf("read restacked tickets: %w", err)
	}
	lastVerdicts, err := s.lastVerdicts(ctx)
	if err != nil {
		return derive.Input{}, fmt.Errorf("read last verdicts: %w", err)
	}
	removals, err := s.RemovalRefusals(ctx)
	if err != nil {
		return derive.Input{}, fmt.Errorf("read removal refusals: %w", err)
	}
	verdictFacts, err := s.VerdictFacts(ctx)
	if err != nil {
		return derive.Input{}, fmt.Errorf("read verdict facts: %w", err)
	}

	passes, err := s.PassRuns(ctx)
	if err != nil {
		return derive.Input{}, fmt.Errorf("read pass runs: %w", err)
	}

	auto, err := s.autoHistories(ctx)
	if err != nil {
		return derive.Input{}, fmt.Errorf("read auto histories: %w", err)
	}

	verifies, err := s.latestVerifyRuns(ctx)
	if err != nil {
		return derive.Input{}, fmt.Errorf("read verify runs: %w", err)
	}

	pending, err := s.PendingRunsAwaitingDisposition(ctx)
	if err != nil {
		return derive.Input{}, fmt.Errorf("read pending runs: %w", err)
	}

	edits, err := s.PendingEditTicketIntents(ctx)
	if err != nil {
		return derive.Input{}, fmt.Errorf("read edit ticket intents: %w", err)
	}

	taken, err := s.Taken(ctx)
	if err != nil {
		return derive.Input{}, fmt.Errorf("read taken tickets: %w", err)
	}

	planTickets := make([]derive.Ticket, len(tickets))
	recorded, err := s.recordedEvents(ctx, tickets)
	if err != nil {
		return derive.Input{}, fmt.Errorf("read recorded events: %w", err)
	}
	verdicts := make(map[derive.TicketURL]string, len(lastVerdicts))
	for i, t := range tickets {
		planTickets[i] = t.Plan()
	}
	for url, v := range lastVerdicts {
		verdicts[derive.TicketURL(url)] = v
	}
	return derive.Input{
		Observed: observed, Tickets: planTickets, Obs: obs, Repos: repos,
		Memberships: memberships, Runs: runs, Pushes: pushes, Refreshes: refreshes,
		Restacked: restacked, Recorded: recorded, LastVerdicts: verdicts,
		Verdict: verdictFacts, Intents: intents, Latest: latest, Removals: removals,
		Passes:   passes,
		Auto:     auto,
		Verifies: verifies,
		Pending:  pending,
		Edits:    edits,
		Taken:    taken,
	}, nil
}

func (s *Store) recordedEvents(ctx context.Context, tickets []Ticket) (map[derive.TicketURL]derive.Recorded, error) {
	kinds, err := encodeJSON("recorded event kinds", []EventKind{EventPROpened, EventPRMerged, EventParked})
	if err != nil {
		return nil, err
	}
	rows, err := s.q.ListRecordedEvents(ctx, kinds)
	if err != nil {
		return nil, fmt.Errorf("select recorded events: %w", err)
	}
	recorded := make(map[derive.TicketURL]derive.Recorded, len(tickets))
	for _, t := range tickets {
		recorded[derive.TicketURL(t.URL)] = derive.Recorded{}
	}
	for _, row := range rows {
		url := derive.TicketURL(row.TicketID.String)
		rec, ok := recorded[url]
		if !ok {
			continue
		}
		kind := EventKind(row.Kind)
		rec.Opened = rec.Opened || kind == EventPROpened
		rec.Merged = rec.Merged || kind == EventPRMerged
		rec.Parked = rec.Parked || kind == EventParked
		recorded[url] = rec
	}
	stages, err := s.q.ListLatestEventsOfKind(ctx, string(EventStageEntered))
	if err != nil {
		return nil, fmt.Errorf("select latest stage events: %w", err)
	}
	for _, row := range stages {
		url := derive.TicketURL(row.TicketID.String)
		if rec, ok := recorded[url]; ok {
			rec.Stage, rec.StageSince = derive.Stage(row.Detail), option.Some(row.At)
			recorded[url] = rec
		}
	}
	states, err := s.q.ListLatestEventsOfKind(ctx, string(EventStateEntered))
	if err != nil {
		return nil, fmt.Errorf("select latest state events: %w", err)
	}
	for _, row := range states {
		url := derive.TicketURL(row.TicketID.String)
		rec, ok := recorded[url]
		if !ok {
			continue
		}
		name, _, _ := strings.Cut(row.Detail, ":")
		state, err := derive.ParseState(name)
		if err != nil {
			return nil, fmt.Errorf("read state_entered of %s: %w", url, err)
		}
		rec.State, rec.StateSince = state, option.Some(row.At)
		recorded[url] = rec
	}
	return recorded, nil
}

func (s *Store) repoStatuses(ctx context.Context) ([]derive.RepoStatus, error) {
	rows, err := s.q.ListRepos(ctx)
	if err != nil {
		return nil, fmt.Errorf("select repos: %w", err)
	}
	statuses := make([]derive.RepoStatus, len(rows))
	for i, row := range rows {
		phase, err := derive.ParseRepoPhase(row.State)
		if err != nil {
			return nil, fmt.Errorf("read repos.state of %s: %w", row.Name, err)
		}
		refusalKind := derive.RefusalUnknown
		if row.RefusalKind.Valid {
			refusalKind, err = derive.ParseRefusalKind(row.RefusalKind.String)
			if err != nil {
				return nil, fmt.Errorf("read repos.refusal_kind of %s: %w", row.Name, err)
			}
		}
		statuses[i] = derive.RepoStatus{Name: row.Name, Phase: phase, RefusalKind: refusalKind, Refusal: row.Refusal.String}
	}
	return statuses, nil
}
