package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/review/store/sqlc"
)

var ErrNotFound = errors.New("review comment not found")

type Store struct{ q *sqlc.Queries }

func New(pool *pgxpool.Pool) *Store {
	return &Store{q: sqlc.New(pool)}
}

func (s *Store) Add(ctx context.Context, ticket string, c reconcile.ReviewComment, at time.Time) (int64, error) {
	id, err := s.q.AddReviewComment(ctx, sqlc.AddReviewCommentParams{
		TicketID:  ticket,
		Tip:       string(c.Tip),
		Path:      c.Path,
		Line:      int32(c.Line),
		Side:      string(c.Side),
		Hunk:      c.Hunk,
		Body:      c.Body,
		CreatedAt: stamp(at),
	})
	if err != nil {
		return 0, fmt.Errorf("add review comment on %s: %w", ticket, err)
	}
	return id, nil
}

func (s *Store) Edit(ctx context.Context, ticket string, id int64, body string) error {
	n, err := s.q.EditReviewComment(ctx, sqlc.EditReviewCommentParams{TicketID: ticket, ID: id, Body: body})
	if err != nil {
		return fmt.Errorf("edit review comment %d on %s: %w", id, ticket, err)
	}
	if n == 0 {
		return fmt.Errorf("review comment %d on %s: %w", id, ticket, ErrNotFound)
	}
	return nil
}

func (s *Store) Delete(ctx context.Context, ticket string, id int64) error {
	n, err := s.q.DeleteReviewComment(ctx, sqlc.DeleteReviewCommentParams{TicketID: ticket, ID: id})
	if err != nil {
		return fmt.Errorf("delete review comment %d on %s: %w", id, ticket, err)
	}
	if n == 0 {
		return fmt.Errorf("review comment %d on %s: %w", id, ticket, ErrNotFound)
	}
	return nil
}

func (s *Store) ClearTicket(ctx context.Context, ticket string) error {
	if err := s.q.DeleteTicketReviewComments(ctx, ticket); err != nil {
		return fmt.Errorf("delete review comments of %s: %w", ticket, err)
	}
	return nil
}

func (s *Store) Comments(ctx context.Context, ticket string) ([]reconcile.ReviewComment, error) {
	rows, err := s.q.ListReviewComments(ctx, ticket)
	if err != nil {
		return nil, fmt.Errorf("select review comments for %s: %w", ticket, err)
	}
	return comments(rows), nil
}
