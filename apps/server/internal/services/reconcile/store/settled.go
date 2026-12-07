package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store/sqlc"
)

type SettledOutcome string

const (
	SettledMerged SettledOutcome = "merged"
	SettledClosed SettledOutcome = "closed"
)

const RunLogRetention = 90 * 24 * time.Hour

type Settlement struct {
	Outcome       SettledOutcome
	PRNumber      option.Option[int]
	LaunchToMerge option.Option[time.Duration]
	PushesToGreen option.Option[int]
	Runs          int
	CostUSD       float64
}

type SettledTicket struct {
	Ticket
	Settlement
	SettledAt   time.Time
	LogsExpired bool
}

func (s *Store) SettledTicket(ctx context.Context, url string) (SettledTicket, error) {
	row, err := s.q.GetSettledTicket(ctx, url)
	if errors.Is(err, sql.ErrNoRows) {
		return SettledTicket{}, fmt.Errorf("settled ticket %s: %w", url, ErrNotFound)
	}
	if err != nil {
		return SettledTicket{}, fmt.Errorf("select settled ticket %s: %w", url, err)
	}
	return settledFromRow(row), nil
}

func settledFromRow(row sqlc.GetSettledTicketRow) SettledTicket {
	settlement := Settlement{
		Outcome:       SettledOutcome(row.Outcome),
		PRNumber:      optInt32(row.PrNumber),
		PushesToGreen: optInt32(row.PushesToGreen),
		Runs:          int(row.Runs),
		CostUSD:       row.CostUsd,
	}
	if row.HasLaunchToMerge {
		settlement.LaunchToMerge = option.Some(time.Duration(row.LaunchToMergeSecs * float64(time.Second)))
	}
	return SettledTicket{
		Ticket:      Ticket{URL: row.URL, Repo: row.Repo, Branch: row.Branch, Title: row.Title, Feature: row.Feature},
		Settlement:  settlement,
		SettledAt:   row.SettledAt,
		LogsExpired: row.LogsPrunedAt.Valid,
	}
}

type SettledQuery struct {
	Repos   []string
	Feature string
	Since   option.Option[time.Time]
	Search  string
	Limit   int
	Offset  int
}

type SettledPage struct {
	Tickets             []SettledTicket
	Total               int
	Merged              int
	Closed              int
	CostUSD             float64
	MedianLaunchToMerge option.Option[time.Duration]
}

func (s *Store) SettledTickets(ctx context.Context, q SettledQuery) (SettledPage, error) {
	repos, err := json.Marshal(nonNil(q.Repos))
	if err != nil {
		return SettledPage{}, fmt.Errorf("encode settled repos: %w", err)
	}
	var since sql.NullTime
	if at, ok := q.Since.Get(); ok {
		since = notNullTime(at.UTC())
	}
	stats, err := s.q.SettledTicketStats(ctx, sqlc.SettledTicketStatsParams{
		Repos: repos, Feature: q.Feature, Since: since, Search: q.Search,
	})
	if err != nil {
		return SettledPage{}, fmt.Errorf("select settled ticket stats: %w", err)
	}
	rows, err := s.q.ListSettledTickets(ctx, sqlc.ListSettledTicketsParams{
		Repos: repos, Feature: q.Feature, Since: since, Search: q.Search,
		RowLimit: int32(q.Limit), RowOffset: int32(q.Offset),
	})
	if err != nil {
		return SettledPage{}, fmt.Errorf("select settled tickets: %w", err)
	}
	page := SettledPage{
		Tickets: make([]SettledTicket, len(rows)),
		Total:   int(stats.Total), Merged: int(stats.Merged), Closed: int(stats.Closed), CostUSD: stats.CostUsd,
	}
	if stats.HasMedian {
		page.MedianLaunchToMerge = option.Some(time.Duration(stats.MedianSecs * float64(time.Second)))
	}
	for i, row := range rows {
		page.Tickets[i] = settledFromRow(sqlc.GetSettledTicketRow(row))
	}
	return page, nil
}

func (s *Store) SettledFeatures(ctx context.Context, repos []string) ([]string, error) {
	encoded, err := json.Marshal(nonNil(repos))
	if err != nil {
		return nil, fmt.Errorf("encode settled repos: %w", err)
	}
	features, err := s.q.ListSettledFeatures(ctx, encoded)
	if err != nil {
		return nil, fmt.Errorf("select settled features: %w", err)
	}
	return features, nil
}

func (s *Store) ClaimExpiredRunLogs(ctx context.Context, now time.Time) ([]derive.RunID, error) {
	now = now.UTC()
	ids, err := s.q.ClaimExpiredRunLogs(ctx, sqlc.ClaimExpiredRunLogsParams{
		Now: notNullTime(now), Before: now.Add(-RunLogRetention), Batch: pruneBatch,
	})
	if err != nil {
		return nil, fmt.Errorf("claim expired run logs: %w", err)
	}
	runs := make([]derive.RunID, len(ids))
	for i, id := range ids {
		runs[i] = derive.RunID(id)
	}
	return runs, nil
}

func insertSettlement(ctx context.Context, q *sqlc.Queries, url string, now time.Time, s Settlement) error {
	var launchToMerge sql.NullFloat64
	if d, ok := s.LaunchToMerge.Get(); ok {
		launchToMerge = sql.NullFloat64{Float64: d.Seconds(), Valid: true}
	}
	err := q.InsertSettledTicket(ctx, sqlc.InsertSettledTicketParams{
		TicketUrl: url, Outcome: string(s.Outcome), SettledAt: now.UTC(),
		PrNumber: nullInt32(s.PRNumber), LaunchToMergeSecs: launchToMerge, PushesToGreen: nullInt32(s.PushesToGreen),
		Runs: int32(s.Runs), CostUsd: s.CostUSD,
	})
	if err != nil {
		return fmt.Errorf("insert settled ticket %s: %w", url, err)
	}
	return nil
}

func nullInt32(o option.Option[int]) sql.NullInt32 {
	return sql.NullInt32{Int32: int32(o.UnwrapOr(0)), Valid: o.IsSome()}
}

func optInt32(n sql.NullInt32) option.Option[int] {
	if !n.Valid {
		return option.None[int]()
	}
	return option.Some(int(n.Int32))
}
