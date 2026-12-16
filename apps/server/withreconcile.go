package server

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/factory"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/usage"
)

func WithReconcile(
	ctx context.Context, env config.Env, logger *slog.Logger,
	fn func(config.Config, *reconcile.Module, *usage.Module) error,
) (err error) {
	cfg, err := config.Load(env)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("open pool: %w", err)
	}
	defer pool.Close()
	spender := usage.New(pool, logger)
	st, err := reconcile.OpenStore(cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("open reconcile store: %w", err)
	}
	builtins, err := factory.Builtin()
	if err != nil {
		return fmt.Errorf("load builtin workflows: %w", err)
	}
	rec := reconcile.New(st, spender, cfg, reconcile.StaticWorkflows(builtins))
	defer func() { err = errors.Join(err, rec.Close()) }()
	return fn(cfg, rec, spender)
}
