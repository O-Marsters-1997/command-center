package store

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/harness"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/workflow"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/insights/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/insights/store/sqlc"
)

type Store struct{ q *sqlc.Queries }

func New(pool *pgxpool.Pool) *Store {
	return &Store{q: sqlc.New(pool)}
}

type Query struct {
	Repo, Feature string
	Loc           *time.Location
	Since, Until  time.Time
}

func (q Query) timezone() string {
	if q.Loc == nil {
		return "UTC"
	}
	return q.Loc.String()
}

func text(s string) pgtype.Text {
	return pgtype.Text{String: s, Valid: s != ""}
}

func (s *Store) MergedTicketFacts(ctx context.Context, q Query) ([]derive.TicketFact, error) {
	repo, feature, tz := text(q.Repo), text(q.Feature), q.timezone()
	rows, err := s.q.MergedTicketFacts(ctx, sqlc.MergedTicketFactsParams{
		Repo: repo, Feature: feature, Timezone: tz, Since: q.Since, Until: q.Until,
	})
	if err != nil {
		return nil, fmt.Errorf("select merged ticket facts: %w", err)
	}
	pushRows, err := s.q.MergedTicketPushes(ctx, sqlc.MergedTicketPushesParams{
		Repo: repo, Feature: feature, Timezone: tz, Since: q.Since, Until: q.Until,
	})
	if err != nil {
		return nil, fmt.Errorf("select merged ticket pushes: %w", err)
	}
	pushes := make(map[string][]derive.PushFact)
	for _, p := range pushRows {
		push := derive.PushFact{At: p.PushedAt.Time, Verdict: derive.PushVerdict(p.Verdict)}
		pushes[p.TicketID] = append(pushes[p.TicketID], push)
	}

	facts := make([]derive.TicketFact, len(rows))
	for i, row := range rows {
		facts[i] = derive.TicketFact{
			Ticket: row.TicketID, Title: row.Title, Repo: row.Repo, Feature: row.Feature,
			FirstRunAt: row.FirstRunAt.Time, MergedAt: row.MergedAt.Time,
			WeightUSD: row.WeightUsd, Tokens: row.Tokens, ToolCalls: int(row.ToolCalls),
			Pushes: pushes[row.TicketID], Refreshes: int(row.Refreshes), Conflicted: int(row.Conflicted),
		}
	}
	return facts, nil
}

func (s *Store) DailySpend(ctx context.Context, q Query) ([]derive.SpendDay, error) {
	rows, err := s.q.DailySpend(ctx, sqlc.DailySpendParams{
		Repo: text(q.Repo), Feature: text(q.Feature), Timezone: q.timezone(), Since: q.Since, Until: q.Until,
	})
	if err != nil {
		return nil, fmt.Errorf("select daily spend: %w", err)
	}
	days := make([]derive.SpendDay, len(rows))
	for i, row := range rows {
		days[i] = derive.SpendDay{Day: row.Day, USD: row.SpendUsd}
	}
	return days, nil
}

func stateFact(at time.Time, detail string) derive.StateFact {
	state, _, _ := strings.Cut(detail, ":")
	return derive.StateFact{State: state, EnteredAt: at}
}

func causeOf(kind, step, verdict, input string, prior []derive.RunFact) derive.RepeatCause {
	c := derive.RepeatCause{Kind: kind, Step: step, Verdict: verdict}
	if workflow.CauseKind(kind) != workflow.CauseInput {
		return c
	}
	c.Input = input
	if input == "" && len(prior) > 0 {
		c.Input = prior[len(prior)-1].Cause.Input
	}
	return c
}

func (s *Store) BreakdownFacts(ctx context.Context, q Query) ([]derive.TicketFacts, error) {
	repo, feature, tz := text(q.Repo), text(q.Feature), q.timezone()
	runRows, err := s.q.BreakdownRuns(ctx, sqlc.BreakdownRunsParams{
		Repo: repo, Feature: feature, Timezone: tz, Since: q.Since, Until: q.Until,
	})
	if err != nil {
		return nil, fmt.Errorf("select breakdown runs: %w", err)
	}
	stateRows, err := s.q.BreakdownStates(ctx, sqlc.BreakdownStatesParams{
		Repo: repo, Feature: feature, Timezone: tz, Since: q.Since, Until: q.Until,
	})
	if err != nil {
		return nil, fmt.Errorf("select breakdown states: %w", err)
	}

	states := make(map[string][]derive.StateFact)
	for _, row := range stateRows {
		states[row.TicketID] = append(states[row.TicketID], stateFact(row.At.Time, row.Detail))
	}
	var facts []derive.TicketFacts
	var last string
	for _, row := range runRows {
		if len(facts) == 0 || row.TicketID != last {
			last = row.TicketID
			ticket := derive.TicketFacts{States: states[row.TicketID], MergedAt: option.Some(row.MergedAt.Time)}
			if row.LaunchedAt.Valid {
				ticket.LaunchedAt = option.Some(row.LaunchedAt.Time)
			}
			facts = append(facts, ticket)
		}
		if !row.EndedAt.Valid {
			continue
		}
		ticket := &facts[len(facts)-1]
		ticket.Runs = append(ticket.Runs, derive.RunFact{
			Step: row.Step, Kind: row.Kind, WeightUSD: row.CostUsd,
			StartedAt: row.ProcStartedAt.Time, EndedAt: row.EndedAt.Time,
			Verdict: row.Verdict,
			Cause:   causeOf(row.CauseKind, row.CauseStep, row.CauseVerdict, row.InputKind, ticket.Runs),
		})
	}
	return facts, nil
}

func (s *Store) TicketFacts(ctx context.Context, ticketURL string) (derive.TicketFacts, error) {
	key := text(ticketURL)
	runRows, err := s.q.TicketInsightRuns(ctx, key)
	if err != nil {
		return derive.TicketFacts{}, fmt.Errorf("select ticket runs: %w", err)
	}
	pushRows, err := s.q.TicketInsightPushes(ctx, key)
	if err != nil {
		return derive.TicketFacts{}, fmt.Errorf("select ticket pushes: %w", err)
	}
	merged, err := s.q.TicketMergedAt(ctx, key)
	if err != nil {
		return derive.TicketFacts{}, fmt.Errorf("select ticket merge: %w", err)
	}

	stateRows, err := s.q.TicketStateEvents(ctx, key)
	if err != nil {
		return derive.TicketFacts{}, fmt.Errorf("select ticket states: %w", err)
	}
	launched, err := s.q.TicketLaunchedAt(ctx, key)
	if err != nil {
		return derive.TicketFacts{}, fmt.Errorf("select ticket launch: %w", err)
	}

	var facts derive.TicketFacts
	for _, row := range stateRows {
		facts.States = append(facts.States, stateFact(row.At.Time, row.Detail))
	}
	if len(launched) > 0 {
		facts.LaunchedAt = option.Some(launched[0].Time)
	}
	for _, row := range runRows {
		var m harness.RunMetrics
		if err := json.Unmarshal(row.Metrics, &m); err != nil {
			return derive.TicketFacts{}, fmt.Errorf("decode metrics of run %d: %w", row.ID, err)
		}
		facts.Runs = append(facts.Runs, derive.RunFact{
			ID: row.ID, Step: row.Step, Kind: row.Kind,
			StartedAt: row.ProcStartedAt.Time, EndedAt: row.EndedAt.Time,
			WeightUSD: row.CostUsd, Tokens: m.Input + m.CacheWrite + m.Output, Tools: m.Tools,
			Outcome: row.Outcome, Verdict: row.Verdict,
			Cause: causeOf(row.CauseKind, row.CauseStep, row.CauseVerdict, row.InputKind, facts.Runs),
		})
	}
	for _, row := range pushRows {
		facts.Pushes = append(facts.Pushes, derive.PushFact{At: row.PushedAt.Time, Verdict: derive.PushVerdict(row.Verdict)})
	}
	if len(merged) > 0 {
		facts.MergedAt = option.Some(merged[0].Time)
	}
	return facts, nil
}

func (s *Store) ConflictFacts(ctx context.Context, q Query) (derive.ConflictFacts, error) {
	repo, feature, tz := text(q.Repo), text(q.Feature), q.timezone()
	rows, err := s.q.ConflictPathEvents(ctx, sqlc.ConflictPathEventsParams{
		Repo: repo, Feature: feature, Timezone: tz, Since: q.Since, Until: q.Until,
	})
	if err != nil {
		return derive.ConflictFacts{}, fmt.Errorf("select conflict paths: %w", err)
	}
	spans, err := s.q.ConflictOpenSpans(ctx, sqlc.ConflictOpenSpansParams{
		Repo: repo, Feature: feature, Timezone: tz, Since: q.Since, Until: q.Until,
	})
	if err != nil {
		return derive.ConflictFacts{}, fmt.Errorf("select conflict open spans: %w", err)
	}

	var facts derive.ConflictFacts
	var lastEvent int64
	for _, row := range rows {
		if len(facts.Conflicts) == 0 || row.EventID != lastEvent {
			lastEvent = row.EventID
			facts.Conflicts = append(facts.Conflicts, derive.ConflictFact{
				Ticket: row.TicketID, Repo: row.Repo, Feature: row.Feature, At: row.At.Time,
			})
		}
		last := &facts.Conflicts[len(facts.Conflicts)-1]
		last.Paths = append(last.Paths, derive.ConflictPath{Path: row.Path, Generated: row.Generated})
	}
	for _, row := range spans {
		span := derive.OpenSpan{Ticket: row.TicketID, Feature: row.Feature, From: row.FromAt.Time}
		if row.ToAt.Valid {
			span.To = option.Some(row.ToAt.Time)
		}
		facts.Spans = append(facts.Spans, span)
	}
	return facts, nil
}

type landedCheck struct {
	at     time.Time
	name   string
	failed bool
}

func (s *Store) ReworkFacts(ctx context.Context, q Query) (derive.ReworkFacts, error) {
	repo, feature, tz := text(q.Repo), text(q.Feature), q.timezone()
	var facts derive.ReworkFacts

	parks, err := s.q.ParkEvents(ctx, sqlc.ParkEventsParams{
		Repo: repo, Feature: feature, Timezone: tz, Since: q.Since, Until: q.Until,
	})
	if err != nil {
		return derive.ReworkFacts{}, fmt.Errorf("select park events: %w", err)
	}
	for _, p := range parks {
		facts.Parks = append(facts.Parks, derive.ParkFact{
			Ticket: p.TicketID, Repo: p.Repo, Reason: derive.ParkReason(p.Detail), Detail: p.Detail,
			At: p.At.Time, Tokens: p.Tokens,
		})
	}

	landed, err := s.q.ChecksLandedEvents(ctx, sqlc.ChecksLandedEventsParams{
		Repo: repo, Feature: feature, Timezone: tz, Until: q.Until,
	})
	if err != nil {
		return derive.ReworkFacts{}, fmt.Errorf("select landed checks: %w", err)
	}
	loc := cmp.Or(q.Loc, time.UTC)
	sinceY, sinceM, sinceD := q.Since.Date()
	since := time.Date(sinceY, sinceM, sinceD, 0, 0, 0, 0, loc)
	byTicket := make(map[string][]landedCheck)
	for _, e := range landed {
		i := strings.LastIndexByte(e.Detail, ' ')
		if i < 0 {
			continue
		}
		check := landedCheck{at: e.At.Time, name: e.Detail[:i], failed: e.Detail[i+1:] == "failed"}
		byTicket[e.TicketID] = append(byTicket[e.TicketID], check)
		if check.failed && !check.at.Before(since) {
			facts.Failed = append(facts.Failed, derive.FailedCheck{
				Ticket: e.TicketID, Repo: e.Repo, Name: check.name, At: check.at,
			})
		}
	}

	fixes, err := s.q.CIFixRuns(ctx, sqlc.CIFixRunsParams{
		Repo: repo, Feature: feature, Timezone: tz, Since: q.Since, Until: q.Until,
	})
	if err != nil {
		return derive.ReworkFacts{}, fmt.Errorf("select ci fix runs: %w", err)
	}
	for _, f := range fixes {
		launched := f.LaunchedAt.Time
		latest := make(map[string]bool)
		for _, c := range byTicket[f.TicketID] {
			if c.at.After(launched) {
				break
			}
			latest[c.name] = c.failed
		}
		var red []string
		for name, failed := range latest {
			if failed {
				red = append(red, name)
			}
		}
		slices.Sort(red)
		facts.Fixes = append(facts.Fixes, derive.FixRun{
			Ticket: f.TicketID, LaunchedAt: launched, Tokens: f.Tokens, Checks: red,
		})
	}
	return facts, nil
}

func (s *Store) StepFacts(ctx context.Context, q Query) ([]derive.StepRunFact, []derive.StepParkFact, error) {
	repo, feature, tz := text(q.Repo), text(q.Feature), q.timezone()
	runRows, err := s.q.StepRunFacts(ctx, sqlc.StepRunFactsParams{
		Repo: repo, Feature: feature, Timezone: tz, Since: q.Since, Until: q.Until,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("select step run facts: %w", err)
	}
	parkRows, err := s.q.StepParkFacts(ctx, sqlc.StepParkFactsParams{
		Repo: repo, Feature: feature, Timezone: tz, Since: q.Since, Until: q.Until,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("select step park facts: %w", err)
	}
	runs := make([]derive.StepRunFact, len(runRows))
	for i, r := range runRows {
		runs[i] = derive.StepRunFact{
			Workflow: r.Workflow, Revision: int(r.Revision), Step: r.Step, Round: int(r.Round),
			Verdict: r.Verdict, Seconds: r.Seconds, Spend: r.Spend,
		}
	}
	parks := make([]derive.StepParkFact, len(parkRows))
	for i, p := range parkRows {
		parks[i] = derive.StepParkFact{Workflow: p.Workflow, Revision: int(p.Revision), Step: p.Step}
	}
	return runs, parks, nil
}
