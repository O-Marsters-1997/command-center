package review

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/review/store"
)

type Deps struct {
	Store  Store
	Logger *slog.Logger
}

type Module struct{ deps Deps }

func Build(deps Deps) *Module { return &Module{deps: deps} }

func New(pool *pgxpool.Pool, logger *slog.Logger) *Module {
	return Build(Deps{Store: store.New(pool), Logger: logger})
}

type Comment = reconcile.ReviewComment

var ErrNotFound = store.ErrNotFound

func (m *Module) Add(ctx context.Context, ticket string, c Comment, at time.Time) (int64, error) {
	id, err := m.deps.Store.Add(ctx, ticket, c, at)
	if err != nil {
		return 0, fmt.Errorf("add comment: %w", err)
	}
	return id, nil
}

func (m *Module) Edit(ctx context.Context, ticket string, id int64, body string) error {
	if err := m.deps.Store.Edit(ctx, ticket, id, body); err != nil {
		return fmt.Errorf("edit comment: %w", err)
	}
	return nil
}

func (m *Module) Delete(ctx context.Context, ticket string, id int64) error {
	if err := m.deps.Store.Delete(ctx, ticket, id); err != nil {
		return fmt.Errorf("delete comment: %w", err)
	}
	return nil
}

func (m *Module) Get(ctx context.Context, id int64) (string, Comment, bool, error) {
	ticket, c, deleted, err := m.deps.Store.Get(ctx, id)
	if err != nil {
		return "", Comment{}, false, fmt.Errorf("get comment: %w", err)
	}
	return ticket, c, deleted, nil
}

func (m *Module) SetDeleted(ctx context.Context, id int64, deleted bool, at time.Time) error {
	if err := m.deps.Store.SetDeleted(ctx, id, deleted, at); err != nil {
		return fmt.Errorf("set comment deleted: %w", err)
	}
	return nil
}

func (m *Module) ClearTicket(ctx context.Context, ticket string) error {
	if err := m.deps.Store.ClearTicket(ctx, ticket); err != nil {
		return fmt.Errorf("clear comments: %w", err)
	}
	return nil
}

func (m *Module) Comments(ctx context.Context, ticket string) ([]Comment, error) {
	comments, err := m.deps.Store.Comments(ctx, ticket)
	if err != nil {
		return nil, fmt.Errorf("list comments: %w", err)
	}
	return comments, nil
}
