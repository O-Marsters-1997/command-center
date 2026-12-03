package server

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/usage"
)

func WithUsage(
	ctx context.Context, configPath string, env config.Env, logger *slog.Logger, fn func(*usage.Module) error,
) error {
	cfg, err := config.Load(configPath, env)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("open usage pool: %w", err)
	}
	defer pool.Close()
	return fn(usage.New(pool, logger))
}
