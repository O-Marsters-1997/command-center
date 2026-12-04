package view

import (
	"context"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/usage"
)

type Spender interface {
	Spend(ctx context.Context, now time.Time) (usage.Spend, error)
}
