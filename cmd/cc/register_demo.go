//go:build demo

package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"strconv"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server"
	"github.com/O-Marsters-1997/command-center/apps/server/demo"
)

func demoCommands() map[string]command {
	return map[string]command{
		"demo": func(ctx context.Context, logger *slog.Logger, _ string, _ server.Env, args []string) error {
			return runDemo(ctx, logger, args)
		},
	}
}

func runDemo(ctx context.Context, logger *slog.Logger, args []string) error {
	flags := flag.NewFlagSet("demo", flag.ContinueOnError)
	seed := flags.Int64("seed", time.Now().UnixNano(), "seed for the generated board; defaults to the time")
	tickets := flags.Int("tickets", 12, "number of tickets to generate")
	speed := flags.Float64("speed", 1, "sim seconds per real second")
	port := flags.Int("port", 7777, "port to serve the board on")
	warm := flags.Duration("warm", 0, "sim time to play before serving")
	if err := flags.Parse(args); err != nil {
		return fmt.Errorf("parse demo flags: %w", err)
	}
	if flags.NArg() > 0 || *tickets < 1 || !(*speed > 0 && *speed <= 1000) || *warm < 0 {
		return errors.New("usage: cc demo [--seed N] [--tickets N] [--speed X] [--warm D] [--port N]")
	}

	addr := net.JoinHostPort("127.0.0.1", strconv.Itoa(*port))
	logger.Info("serving demo", "seed", *seed, "addr", "http://"+addr)
	if err := demo.Serve(ctx, logger, demo.Generate(*seed, *tickets), *speed, *warm, addr, assets()); err != nil {
		return fmt.Errorf("serve demo: %w", err)
	}
	return nil
}
