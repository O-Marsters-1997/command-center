package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"maps"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server"
)

type command func(ctx context.Context, logger *slog.Logger, configPath string, env server.Env, args []string) error

func subcommands() map[string]command {
	cmds := map[string]command{
		"open": func(ctx context.Context, _ *slog.Logger, configPath string, env server.Env, _ []string) error {
			return server.Open(ctx, configPath, env, os.Stdout, os.Stderr)
		},
		"record-usage": func(ctx context.Context, logger *slog.Logger, configPath string, env server.Env, _ []string) error {
			server.RecordUsage(ctx, logger, configPath, env, os.Stdin, time.Now())
			return nil
		},
	}
	maps.Copy(cmds, e2eCommands())
	maps.Copy(cmds, demoCommands())
	return cmds
}

func main() {
	configPath := flag.String("config", "cc/config.toml", "path to config file")
	flag.Parse()

	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))

	env, err := server.EnvFrom(os.Getenv)
	if err != nil {
		logger.Error("cc exited", "err", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cmd, ok := subcommands()[flag.Arg(0)]
	if !ok {
		cmd = run
	}
	if err := cmd(ctx, logger, *configPath, env, flag.Args()[min(1, flag.NArg()):]); err != nil {
		logger.Error("cc exited", "err", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, logger *slog.Logger, configPath string, env server.Env, _ []string) (err error) {
	logger.Info("loading config", "path", configPath)

	seams := appSeams()
	seams.Assets = assets()
	instance, err := server.New(logger, configPath, env, seams)
	if err != nil {
		return fmt.Errorf("start app: %w", err)
	}
	defer func() { err = errors.Join(err, instance.Close()) }()

	if err := instance.Run(ctx); err != nil {
		return fmt.Errorf("run app: %w", err)
	}
	return nil
}
