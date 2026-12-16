package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"

	"github.com/urfave/cli/v3"

	"github.com/O-Marsters-1997/command-center/apps/server/client"
)

func bindingCommand(name, usage string, stdout, stderr io.Writer) *cli.Command {
	unbind := name == "unbind"
	argsUsage := "<workflow>"
	defaultUsage := "bind the default workflow"
	if unbind {
		argsUsage = ""
	}
	flags := []cli.Flag{
		&cli.StringFlag{Name: "feature", Usage: "feature slug"},
		&cli.StringFlag{Name: "project", Usage: "project slug"},
		&cli.StringFlag{Name: "repo", Usage: "owner/name"},
	}
	if !unbind {
		flags = append(flags, &cli.StringFlag{Name: "default", Usage: defaultUsage + " (the flag's value is the workflow)"})
	}
	return &cli.Command{
		Name: name, Usage: usage, ArgsUsage: argsUsage, Flags: flags,
		Action: func(ctx context.Context, c *cli.Command) error {
			return withClient(c, stdout, stderr, true, func(cl *client.Client) error {
				in, err := bindingInput(c, unbind)
				if err != nil {
					return err
				}
				call := cl.Bind
				if unbind {
					call = cl.Unbind
				}
				out, err := call(ctx, in)
				if err != nil {
					return err
				}
				if err := json.NewEncoder(stdout).Encode(out); err != nil {
					return fmt.Errorf("print binding: %w", err)
				}
				return nil
			})
		},
	}
}

const (
	bindOneLevel = "give exactly one of --feature, --project, --repo or --default"
	bindUsage    = "usage: ccx bind --feature <slug> | --project <slug> | --repo <owner/name> <workflow>, " +
		"or --default <workflow>"
)

func bindingInput(c *cli.Command, unbind bool) (client.BindingOutput, error) {
	var in client.BindingOutput
	for _, level := range []string{"feature", "project", "repo"} {
		if target := c.String(level); target != "" {
			if in.Level != "" {
				return in, &client.Error{Code: client.ExitUsage, Message: bindOneLevel}
			}
			in.Level, in.Target = level, target
		}
	}
	if def := c.String("default"); def != "" {
		if in.Level != "" {
			return in, &client.Error{Code: client.ExitUsage, Message: bindOneLevel}
		}
		in.Level, in.Workflow = "default", def
	}
	switch {
	case in.Level == "":
		return in, &client.Error{Code: client.ExitUsage, Message: bindUsage}
	case in.Level != "default" && !unbind:
		in.Workflow = c.Args().First()
		if in.Workflow == "" {
			return in, &client.Error{Code: client.ExitUsage, Message: "ccx bind needs a workflow name"}
		}
	}
	return in, nil
}
