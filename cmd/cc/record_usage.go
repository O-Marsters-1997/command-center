package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"time"

	"github.com/O-Marsters-1997/command-center/internal/app"
	"github.com/O-Marsters-1997/command-center/internal/config"
	"github.com/O-Marsters-1997/command-center/internal/plan/agentlog"
	"github.com/O-Marsters-1997/command-center/internal/services/usage"
)

const recordUsageTimeout = 3 * time.Second

func recordUsageSubcmd(
	ctx context.Context, logger *slog.Logger, configPath string, env config.Env, _ []string,
) error {
	ctx, cancel := context.WithTimeout(ctx, recordUsageTimeout)
	defer cancel()
	if err := recordUsage(ctx, logger, configPath, env, os.Stdin, time.Now()); err != nil {
		logger.Warn("record usage", "err", err)
	}
	return nil
}

func recordUsage(
	ctx context.Context, logger *slog.Logger, configPath string, env config.Env, statusline io.Reader, now time.Time,
) error {
	readings, err := agentlog.ParseStatusline(statusline, now)
	switch {
	case err != nil:
		return fmt.Errorf("parse statusline: %w", err)
	case len(readings) == 0:
		return nil
	}
	err = app.WithUsage(ctx, configPath, env, logger, func(m *usage.Module) error {
		return m.RecordStatusline(ctx, readings)
	})
	if err != nil {
		return fmt.Errorf("record usage readings: %w", err)
	}
	return nil
}
