package main

import (
	"context"
	"encoding/json"
	"io"
	"strconv"

	"github.com/urfave/cli/v3"

	"github.com/O-Marsters-1997/command-center/apps/server/client"
)

const commentsAddUsage = "usage: ccx comments add <owner/repo#n> --path <p> --line <n> --side <old|new> --body <text>"

type commentByID func(context.Context, *client.Client, int64, *cli.Command) (client.CommentOutput, error)

func commentsCommand(stdout, stderr io.Writer) *cli.Command {
	byID := func(name, usage string, flags []cli.Flag, do commentByID) *cli.Command {
		return &cli.Command{
			Name:      name,
			Usage:     usage,
			ArgsUsage: "<comment-id>",
			Flags:     flags,
			Action: func(ctx context.Context, c *cli.Command) error {
				return withClient(c, stdout, stderr, true, func(cl *client.Client) error {
					id, err := strconv.ParseInt(c.Args().First(), 10, 64)
					if c.NArg() != 1 || err != nil {
						return &client.Error{Code: client.ExitUsage, Message: "usage: ccx comments " + name + " <comment-id>"}
					}
					out, err := do(ctx, cl, id, c)
					if err != nil {
						return err
					}
					return json.NewEncoder(stdout).Encode(out)
				})
			},
		}
	}
	bodyFlag := &cli.StringFlag{Name: "body", Usage: "comment text", Required: true}
	return &cli.Command{
		Name:  "comments",
		Usage: "manage a ticket's pending review comments",
		Commands: []*cli.Command{
			{
				Name:      "add",
				Usage:     "comment on a line of a ticket's diff",
				ArgsUsage: "<owner/repo#n>",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "path", Usage: "file path in the diff", Required: true},
					&cli.IntFlag{Name: "line", Usage: "line number", Required: true},
					&cli.StringFlag{Name: "side", Usage: "old or new", Required: true},
					bodyFlag,
				},
				Action: func(ctx context.Context, c *cli.Command) error {
					return withClient(c, stdout, stderr, true, func(cl *client.Client) error {
						if c.NArg() != 1 {
							return &client.Error{Code: client.ExitUsage, Message: commentsAddUsage}
						}
						out, err := cl.AddComment(
							ctx,
							c.Args().First(),
							c.String("path"),
							int(c.Int("line")),
							c.String("side"),
							c.String("body"),
						)
						if err != nil {
							return err
						}
						return json.NewEncoder(stdout).Encode(out)
					})
				},
			},
			byID("edit", "change a comment's text", []cli.Flag{bodyFlag},
				func(ctx context.Context, cl *client.Client, id int64, c *cli.Command) (client.CommentOutput, error) {
					return cl.EditComment(ctx, id, c.String("body"))
				}),
			byID("delete", "delete a comment", nil,
				func(ctx context.Context, cl *client.Client, id int64, _ *cli.Command) (client.CommentOutput, error) {
					return cl.DeleteComment(ctx, id)
				}),
			byID("restore", "restore a deleted comment", nil,
				func(ctx context.Context, cl *client.Client, id int64, _ *cli.Command) (client.CommentOutput, error) {
					return cl.RestoreComment(ctx, id)
				}),
		},
	}
}
