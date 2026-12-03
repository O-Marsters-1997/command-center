package review

import (
	"context"
	"time"
)

type Store interface {
	Add(ctx context.Context, ticket string, c Comment, at time.Time) (int64, error)
	Edit(ctx context.Context, ticket string, id int64, body string) error
	Delete(ctx context.Context, ticket string, id int64) error
	ClearTicket(ctx context.Context, ticket string) error
	Comments(ctx context.Context, ticket string) ([]Comment, error)
}
