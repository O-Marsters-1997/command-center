package server

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/agentlog"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/usage"
)

const recordUsageTimeout = 3 * time.Second

func RecordUsage(
	ctx context.Context, logger *slog.Logger, configPath string, env Env, statusline io.Reader, now time.Time,
) {
	ctx, cancel := context.WithTimeout(ctx, recordUsageTimeout)
	defer cancel()
	if err := recordReadings(ctx, logger, configPath, env, statusline, now); err != nil {
		logger.Warn("record usage", "err", err)
	}
}

func recordReadings(
	ctx context.Context, logger *slog.Logger, configPath string, env Env, statusline io.Reader, now time.Time,
) error {
	readings, err := agentlog.ParseStatusline(statusline, now)
	switch {
	case err != nil:
		return fmt.Errorf("parse statusline: %w", err)
	case len(readings) == 0:
		return nil
	}
	err = WithUsage(ctx, configPath, env, logger, func(m *usage.Module) error {
		return m.RecordStatusline(ctx, readings)
	})
	if err != nil {
		return fmt.Errorf("record usage readings: %w", err)
	}
	return nil
}
