package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"syscall"

	"github.com/urfave/cli/v3"

	"github.com/O-Marsters-1997/command-center/apps/server"
	"github.com/O-Marsters-1997/command-center/apps/server/client"
)

type command func(ctx context.Context, logger *slog.Logger, env server.Env, args []string) error

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	err := client.RefuseSpawned(os.Getenv)
	if err == nil {
		err = newApp(logger, os.Stdout, os.Stderr).Run(ctx, os.Args)
	}
	stop()
	if err == nil {
		return
	}
	cerr := asClientError(err)
	fmt.Fprintln(os.Stderr, "ccx:", strings.Join(strings.Fields(cerr.Message), " "))
	os.Exit(int(cerr.Code))
}

func newApp(logger *slog.Logger, stdout, stderr io.Writer) *cli.Command {
	jsonFlag := &cli.BoolFlag{Name: "json", Usage: "print JSON"}

	root := &cli.Command{
		Name:  "ccx",
		Usage: "run Command Centre and talk to it",
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "url", Usage: "cc base url, overriding the config's port"},
		},
		Writer:         stdout,
		ErrWriter:      stderr,
		ExitErrHandler: func(context.Context, *cli.Command, error) {},
		Commands: []*cli.Command{
			{
				Name:   "serve",
				Usage:  "run the Command Centre daemon",
				Action: func(ctx context.Context, c *cli.Command) error { return serve(ctx, logger) },
			},
			serviceCommand(),
			{
				Name:  "record-usage",
				Usage: "send a statusline payload from stdin to the Daemon",
				Action: func(ctx context.Context, c *cli.Command) error {
					cl, err := newClient(c, stderr)
					if err != nil {
						return err
					}
					cl.RecordUsage(ctx, os.Stdin)
					return nil
				},
			},
			{
				Name:  "status",
				Usage: "say whether the Daemon is up",
				Flags: []cli.Flag{jsonFlag},
				Action: func(ctx context.Context, c *cli.Command) error {
					cl, err := newClient(c, stderr)
					if err != nil {
						return err
					}
					st := cl.Status(ctx)
					if c.Bool("json") {
						if err := json.NewEncoder(stdout).Encode(st); err != nil {
							return fmt.Errorf("print status: %w", err)
						}
					} else if _, err := fmt.Fprintf(stdout, "%s %s\n", st.State, st.URL); err != nil {
						return fmt.Errorf("print status: %w", err)
					}
					return client.StatusError(st)
				},
			},
			{
				Name:  "inbox",
				Usage: "print the inbox",
				Flags: []cli.Flag{jsonFlag, &cli.StringFlag{Name: "after", Usage: "wait until the frame seq exceeds this"}},
				Action: func(ctx context.Context, c *cli.Command) error {
					return withClient(c, stdout, stderr, c.Bool("json"), func(cl *client.Client) error {
						if !c.Bool("json") {
							return &client.Error{Code: client.ExitUsage, Message: "inbox needs --json"}
						}
						after, err := client.AfterFlag(c.String("after"))
						if err != nil {
							return err
						}
						body, err := cl.Inbox(ctx, after)
						return printBody(stdout, body, err)
					})
				},
			},
			{
				Name:      "ticket",
				Usage:     "print one ticket's row",
				ArgsUsage: "<url|owner/repo#n>",
				Flags:     []cli.Flag{jsonFlag, &cli.StringFlag{Name: "after", Usage: "wait until the frame seq exceeds this"}},
				Action: func(ctx context.Context, c *cli.Command) error {
					return withClient(c, stdout, stderr, c.Bool("json"), func(cl *client.Client) error {
						if !c.Bool("json") {
							return &client.Error{Code: client.ExitUsage, Message: "ticket needs --json"}
						}
						if c.NArg() != 1 {
							return &client.Error{Code: client.ExitUsage, Message: "ticket needs one <url|owner/repo#n>"}
						}
						after, err := client.AfterFlag(c.String("after"))
						if err != nil {
							return err
						}
						body, err := cl.Ticket(ctx, c.Args().First(), after)
						return printBody(stdout, body, err)
					})
				},
			},
			{
				Name:      "transcript",
				Usage:     "print a ticket's transcript",
				ArgsUsage: "<url|owner/repo#n>",
				Flags:     []cli.Flag{jsonFlag, &cli.StringFlag{Name: "after", Usage: "wait until the frame seq exceeds this"}},
				Action: func(ctx context.Context, c *cli.Command) error {
					return withClient(c, stdout, stderr, c.Bool("json"), func(cl *client.Client) error {
						if c.NArg() == 0 {
							return &client.Error{Code: client.ExitUsage, Message: "transcript needs <url|owner/repo#n>"}
						}
						if !c.Bool("json") {
							return &client.Error{Code: client.ExitUsage, Message: "transcript needs --json"}
						}
						after, err := client.AfterFlag(c.String("after"))
						if err != nil {
							return err
						}
						body, err := cl.Transcript(ctx, c.Args().First(), after)
						return printBody(stdout, body, err)
					})
				},
			},
			{
				Name:      "trace",
				Usage:     "print a ticket's trace: launch, steps, factory events, pushes and settling",
				ArgsUsage: "<url|owner/repo#n>",
				Flags:     []cli.Flag{jsonFlag},
				Action: func(ctx context.Context, c *cli.Command) error {
					return withClient(c, stdout, stderr, c.Bool("json"), func(cl *client.Client) error {
						if c.NArg() == 0 {
							return &client.Error{Code: client.ExitUsage, Message: "trace needs <url|owner/repo#n>"}
						}
						if !c.Bool("json") {
							return &client.Error{Code: client.ExitUsage, Message: "trace needs --json"}
						}
						body, err := cl.Trace(ctx, c.Args().First())
						return printBody(stdout, body, err)
					})
				},
			},
			{
				Name:      "schema",
				Usage:     "print the JSON Schema of a command's --json output",
				ArgsUsage: "[command]",
				Action: func(ctx context.Context, c *cli.Command) error {
					if c.NArg() == 0 {
						if _, err := fmt.Fprintln(stdout, strings.Join(client.Commands(), "\n")); err != nil {
							return fmt.Errorf("print commands: %w", err)
						}
						return nil
					}
					body, err := client.Schema(c.Args().First())
					if err != nil {
						return err
					}
					return printBody(stdout, append(body, '\n'), nil)
				},
			},
			{
				Name:  "open",
				Usage: "open the page for the repo in this directory",
				Action: func(ctx context.Context, c *cli.Command) error {
					return withClient(c, stdout, stderr, false, func(cl *client.Client) error {
						return openPage(ctx, cl, stdout, stderr)
					})
				},
			},
			{
				Name:      "verb",
				Usage:     "apply a verb to a ticket",
				ArgsUsage: "<owner/repo#n> <verb>",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "note", Usage: "message for a note-taking verb"},
					&cli.BoolFlag{Name: "wait", Usage: "wait until the verb has finished"},
				},
				Action: func(ctx context.Context, c *cli.Command) error {
					return withClient(c, stdout, stderr, true, func(cl *client.Client) error {
						if c.NArg() < 2 {
							return &client.Error{
								Code:    client.ExitUsage,
								Message: "usage: ccx verb <owner/repo#n> <verb> [--note <text>] [--wait]",
							}
						}
						queued, err := cl.Verb(ctx, c.Args().Get(0), client.Verb(c.Args().Get(1)), c.String("note"))
						if err != nil {
							return err
						}
						if !c.Bool("wait") {
							return json.NewEncoder(stdout).Encode(queued)
						}
						wait, err := cl.Wait(ctx, queued.Intent)
						if err != nil {
							return err
						}
						return json.NewEncoder(stdout).Encode(wait)
					})
				},
			},
			commentsCommand(stdout, stderr),
			{
				Name:      "request-changes",
				Usage:     "send a ticket's pending comments and note to its agent",
				ArgsUsage: "<owner/repo#n>",
				Flags:     []cli.Flag{&cli.StringFlag{Name: "note", Usage: "message sent with the comments"}},
				Action: func(ctx context.Context, c *cli.Command) error {
					return withClient(c, stdout, stderr, true, func(cl *client.Client) error {
						if c.NArg() != 1 {
							return &client.Error{
								Code:    client.ExitUsage,
								Message: "usage: ccx request-changes <owner/repo#n> [--note <text>]",
							}
						}
						body, err := cl.RequestChanges(ctx, c.Args().First(), c.String("note"))
						return printBody(stdout, append(body, '\n'), err)
					})
				},
			},
			{
				Name:      "undo",
				Usage:     "withdraw a held intent",
				ArgsUsage: "<intent-id>",
				Action: func(ctx context.Context, c *cli.Command) error {
					return withClient(c, stdout, stderr, true, func(cl *client.Client) error {
						id, err := strconv.ParseInt(c.Args().First(), 10, 64)
						if c.NArg() != 1 || err != nil {
							return &client.Error{Code: client.ExitUsage, Message: "usage: ccx undo <intent-id>"}
						}
						queued, err := cl.Undo(ctx, id)
						if err != nil {
							return err
						}
						return json.NewEncoder(stdout).Encode(queued)
					})
				},
			},
			{
				Name:  "repo",
				Usage: "manage tracked repos",
				Commands: []*cli.Command{{
					Name:      "track",
					Usage:     "track a repo",
					ArgsUsage: "<owner/repo>",
					Action: func(ctx context.Context, c *cli.Command) error {
						return withClient(c, stdout, stderr, true, func(cl *client.Client) error {
							if c.NArg() != 1 {
								return &client.Error{Code: client.ExitUsage, Message: "usage: ccx repo track <owner/repo>"}
							}
							queued, err := cl.Track(ctx, c.Args().First())
							if err != nil {
								return err
							}
							return json.NewEncoder(stdout).Encode(queued)
						})
					},
				}},
			},
			{
				Name:  "workflow",
				Usage: "manage workflows",
				Commands: []*cli.Command{{
					Name:  "apply",
					Usage: "apply the workflow documents in a directory",
					Flags: []cli.Flag{&cli.StringFlag{Name: "f", Usage: "directory holding workflow YAML and its prompt files"}},
					Action: func(ctx context.Context, c *cli.Command) error {
						return withClient(c, stdout, stderr, true, func(cl *client.Client) error {
							if c.String("f") == "" {
								return &client.Error{Code: client.ExitUsage, Message: "usage: ccx workflow apply -f <dir>"}
							}
							inputs, err := client.ReadWorkflowDir(c.String("f"))
							if err != nil {
								return err
							}
							for _, in := range inputs {
								out, err := cl.ApplyWorkflow(ctx, in)
								if err != nil {
									return err
								}
								if err := json.NewEncoder(stdout).Encode(out); err != nil {
									return fmt.Errorf("print workflow: %w", err)
								}
							}
							return nil
						})
					},
				}, {
					Name:  "preview",
					Usage: "validate the workflow documents in a directory and print a preview URL, applying nothing",
					Flags: []cli.Flag{&cli.StringFlag{Name: "f", Usage: "directory holding workflow YAML and its prompt files"}},
					Action: func(ctx context.Context, c *cli.Command) error {
						return withClient(c, stdout, stderr, true, func(cl *client.Client) error {
							if c.String("f") == "" {
								return &client.Error{Code: client.ExitUsage, Message: "usage: ccx workflow preview -f <dir>"}
							}
							inputs, err := client.ReadWorkflowDir(c.String("f"))
							if err != nil {
								return err
							}
							outs := make([]client.WorkflowPreviewOutput, len(inputs))
							for i, in := range inputs {
								if outs[i], err = cl.PreviewWorkflow(ctx, in); err != nil {
									return err
								}
							}
							for _, out := range outs {
								if err := json.NewEncoder(stdout).Encode(out); err != nil {
									return fmt.Errorf("print workflow preview: %w", err)
								}
							}
							return nil
						})
					},
				}, {
					Name:  "list",
					Usage: "list each workflow's current revision",
					Flags: []cli.Flag{jsonFlag},
					Action: func(ctx context.Context, c *cli.Command) error {
						return withClient(c, stdout, stderr, c.Bool("json"), func(cl *client.Client) error {
							list, err := cl.Workflows(ctx)
							if err != nil {
								return err
							}
							if c.Bool("json") {
								return json.NewEncoder(stdout).Encode(list)
							}
							for _, w := range list.Workflows {
								if _, err := fmt.Fprintf(stdout, "%s\trevision %d\t%s\n", w.Name, w.Revision, w.Hash); err != nil {
									return fmt.Errorf("print workflows: %w", err)
								}
							}
							return nil
						})
					},
				}},
			},
			bindingCommand("bind", "bind a workflow to a feature, project, repo or the default", stdout, stderr),
			bindingCommand("unbind", "remove a feature, project or repo binding", stdout, stderr),
			{
				Name:      "plan",
				Usage:     "plan a feature from a spec",
				ArgsUsage: "<feature>",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "spec", Usage: "path or URL of the spec"},
					&cli.StringFlag{Name: "workflow", Usage: "workflow whose planner runs"},
				},
				Commands: []*cli.Command{
					planVerbCommand("approve", "approve the proposed plan and file its tickets", stdout, stderr),
					planVerbCommand("request-changes", "send the proposed plan back to the planner with a note", stdout, stderr),
					planVerbCommand("discard", "discard the proposed plan", stdout, stderr),
				},
				Action: func(ctx context.Context, c *cli.Command) error {
					return withClient(c, stdout, stderr, true, func(cl *client.Client) error {
						if c.NArg() != 1 || c.String("spec") == "" {
							return &client.Error{
								Code:    client.ExitUsage,
								Message: "usage: ccx plan <feature> --spec <path or URL> [--workflow <name>]",
							}
						}
						out, err := cl.StartPlan(ctx, c.Args().First(), c.String("spec"), c.String("workflow"))
						if err != nil {
							return err
						}
						if err := json.NewEncoder(stdout).Encode(out); err != nil {
							return fmt.Errorf("print plan: %w", err)
						}
						return nil
					})
				},
			},
			{
				Name:  "feature",
				Usage: "manage features",
				Commands: []*cli.Command{{
					Name:      "import",
					Usage:     "import a feature's tickets",
					ArgsUsage: "<feature>",
					Flags: []cli.Flag{
						&cli.StringFlag{Name: "repo", Usage: "owner/repo to import from"},
						&cli.BoolFlag{Name: "wait", Usage: "wait until the import has finished"},
					},
					Action: func(ctx context.Context, c *cli.Command) error {
						return withClient(c, stdout, stderr, true, func(cl *client.Client) error {
							if c.NArg() != 1 {
								return &client.Error{
									Code:    client.ExitUsage,
									Message: "usage: ccx feature import <feature> [--repo <owner/repo>] [--wait]",
								}
							}
							queued, err := cl.Import(ctx, c.Args().First(), c.String("repo"))
							if err != nil {
								return err
							}
							if !c.Bool("wait") {
								return json.NewEncoder(stdout).Encode(queued)
							}
							wait, err := cl.Wait(ctx, queued.Intent)
							if err != nil {
								return err
							}
							return json.NewEncoder(stdout).Encode(wait)
						})
					},
				}},
			},
			{
				Name:      "launch",
				Usage:     "launch a ticket",
				ArgsUsage: "<url|owner/repo#n>",
				Flags:     []cli.Flag{&cli.BoolFlag{Name: "wait", Usage: "wait until the ticket is running"}},
				Commands: []*cli.Command{
					launchPauseCommand("pause", "stop launching tickets", true, stdout, stderr),
					launchPauseCommand("resume", "start launching tickets again", false, stdout, stderr),
					{
						Name:      "preview",
						Usage:     "say what launching a feature would start",
						ArgsUsage: "<feature>",
						Flags:     []cli.Flag{&cli.StringFlag{Name: "workflow", Usage: "workflow to preview under"}},
						Action: func(ctx context.Context, c *cli.Command) error {
							return withClient(c, stdout, stderr, true, func(cl *client.Client) error {
								if c.NArg() != 1 {
									return &client.Error{
										Code:    client.ExitUsage,
										Message: "usage: ccx launch preview <feature> [--workflow <name>]",
									}
								}
								body, err := cl.LaunchPreview(ctx, c.Args().First(), c.String("workflow"))
								return printBody(stdout, append(body, '\n'), err)
							})
						},
					},
				},
				Action: func(ctx context.Context, c *cli.Command) error {
					return withClient(c, stdout, stderr, true, func(cl *client.Client) error {
						if c.NArg() != 1 {
							return &client.Error{Code: client.ExitUsage, Message: "usage: ccx launch <url|owner/repo#n> [--wait]"}
						}
						queued, err := cl.Launch(ctx, c.Args().First())
						if err != nil {
							return err
						}
						if c.Bool("wait") {
							if err := cl.WaitStarted(ctx, c.Args().First()); err != nil {
								return err
							}
						}
						return json.NewEncoder(stdout).Encode(queued)
					})
				},
			},
		},
	}

	legacy := map[string]command{}
	maps.Copy(legacy, e2eCommands())
	maps.Copy(legacy, demoCommands())
	for _, name := range slices.Sorted(maps.Keys(legacy)) {
		run := legacy[name]
		root.Commands = append(root.Commands, &cli.Command{
			Name:            name,
			SkipFlagParsing: true,
			Action: func(ctx context.Context, c *cli.Command) error {
				env, err := server.EnvFrom(os.Getenv)
				if err != nil {
					return err
				}
				return run(ctx, logger, env, c.Args().Slice())
			},
		})
	}
	return root
}

func planVerbCommand(action, usage string, stdout, stderr io.Writer) *cli.Command {
	return &cli.Command{
		Name:      action,
		Usage:     usage,
		ArgsUsage: "<feature>",
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "note", Usage: "what to change (required for request-changes)"},
			&cli.BoolFlag{Name: "wait", Usage: "wait until the loop has acted"},
		},
		Action: func(ctx context.Context, c *cli.Command) error {
			return withClient(c, stdout, stderr, true, func(cl *client.Client) error {
				needsNote := action == "request-changes"
				if c.NArg() != 1 || (needsNote && strings.TrimSpace(c.String("note")) == "") {
					usage := "usage: ccx plan " + action + " <feature>"
					if needsNote {
						usage += " --note <text>"
					}
					return &client.Error{Code: client.ExitUsage, Message: usage}
				}
				queued, err := cl.PlanVerb(ctx, c.Args().First(), action, c.String("note"))
				if err != nil {
					return err
				}
				if !c.Bool("wait") {
					return json.NewEncoder(stdout).Encode(queued)
				}
				wait, err := cl.Wait(ctx, queued.Intent)
				if err != nil {
					return err
				}
				return json.NewEncoder(stdout).Encode(wait)
			})
		},
	}
}

func launchPauseCommand(name, usage string, paused bool, stdout, stderr io.Writer) *cli.Command {
	return &cli.Command{
		Name:  name,
		Usage: usage,
		Flags: []cli.Flag{&cli.BoolFlag{Name: "json", Usage: "print JSON"}},
		Action: func(ctx context.Context, c *cli.Command) error {
			return withClient(c, stdout, stderr, c.Bool("json"), func(cl *client.Client) error {
				out, err := cl.SetLaunchPause(ctx, paused)
				if err != nil {
					return err
				}
				if c.Bool("json") {
					return json.NewEncoder(stdout).Encode(out)
				}
				if _, err := fmt.Fprintf(stdout, "launching %sd\n", name); err != nil {
					return fmt.Errorf("print launch pause: %w", err)
				}
				return nil
			})
		},
	}
}

func serve(ctx context.Context, logger *slog.Logger) (err error) {
	env, err := server.EnvFrom(os.Getenv)
	if err != nil {
		return err
	}

	seams := appSeams()
	seams.Assets = assets()
	instance, err := server.New(logger, env, seams)
	if err != nil {
		return fmt.Errorf("start app: %w", err)
	}
	defer func() { err = errors.Join(err, instance.Close()) }()

	if err := instance.Run(ctx); err != nil {
		return fmt.Errorf("run app: %w", err)
	}
	return nil
}

func withClient(c *cli.Command, stdout, stderr io.Writer, asJSON bool, do func(*client.Client) error) error {
	cl, err := newClient(c, stderr)
	if err == nil {
		err = do(cl)
	}
	if err == nil {
		return nil
	}
	cerr := asClientError(err)
	if asJSON {
		if encErr := json.NewEncoder(stdout).Encode(cerr); encErr != nil {
			return errors.Join(cerr, encErr)
		}
	}
	return cerr
}

func asClientError(err error) *client.Error {
	var cerr *client.Error
	if errors.As(err, &cerr) {
		return cerr
	}
	return &client.Error{Code: client.ExitUsage, Message: err.Error()}
}

func newClient(c *cli.Command, warn io.Writer) (*client.Client, error) {
	if base := c.Root().String("url"); base != "" {
		return &client.Client{Base: strings.TrimRight(base, "/"), Build: server.Build(), Warn: warn}, nil
	}
	env, err := server.EnvFrom(os.Getenv)
	if err != nil {
		return nil, err
	}
	cfg, err := server.LoadConfig(env)
	if err != nil {
		return nil, err
	}
	return client.New(cfg, warn), nil
}

func openPage(ctx context.Context, cl *client.Client, stdout, stderr io.Writer) error {
	dir, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("get working directory: %w", err)
	}
	match, err := cl.Open(ctx, dir)
	if err != nil {
		if asClientError(err).Code == client.ExitDown {
			if _, perr := fmt.Fprintln(stdout, cl.Base+"/"); perr != nil {
				return errors.Join(err, perr)
			}
		}
		return err
	}
	if match.Repo == "" {
		const noMatch = "ccx open: no tracked repo matches this directory; opening the home page"
		if _, err := fmt.Fprintln(stderr, noMatch); err != nil {
			return fmt.Errorf("print warning: %w", err)
		}
	}
	opener := "xdg-open"
	if runtime.GOOS == "darwin" {
		opener = "open"
	}
	if err := exec.CommandContext(ctx, opener, match.URL).Run(); err != nil {
		return fmt.Errorf("run %s %s: %w", opener, match.URL, err)
	}
	return nil
}

func printBody(stdout io.Writer, body []byte, err error) error {
	if err != nil {
		return err
	}
	if _, err := stdout.Write(body); err != nil {
		return fmt.Errorf("print response: %w", err)
	}
	return nil
}
