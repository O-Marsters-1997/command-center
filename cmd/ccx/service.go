package main

import (
	"context"
	"errors"
	"os"

	"github.com/urfave/cli/v3"

	"github.com/O-Marsters-1997/command-center/apps/server"
)

func serviceCommand() *cli.Command {
	verbs := []struct {
		name, usage string
		run         func(server.Service, context.Context) error
	}{
		{"install", "write the launchd plist and start the daemon", server.Service.Install},
		{"start", "start the daemon", server.Service.Start},
		{"stop", "stop the daemon until start", server.Service.Stop},
		{"restart", "restart the daemon", server.Service.Restart},
		{"installed", "exit 0 when the service is installed", func(s server.Service, _ context.Context) error {
			if !s.Installed() {
				return errors.New("service not installed")
			}
			return nil
		}},
	}
	cmd := &cli.Command{Name: "service", Usage: "manage the daemon as a launchd service"}
	for _, v := range verbs {
		cmd.Commands = append(cmd.Commands, &cli.Command{
			Name:  v.name,
			Usage: v.usage,
			Action: func(ctx context.Context, _ *cli.Command) error {
				env, err := server.EnvFrom(os.Getenv)
				if err != nil {
					return err
				}
				svc, err := server.NewService(env)
				if err != nil {
					return err
				}
				return v.run(svc, ctx)
			},
		})
	}
	return cmd
}
