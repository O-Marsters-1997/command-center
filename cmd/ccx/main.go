package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const requestTimeout = 40 * time.Second

func main() {
	if err := run(context.Background(), os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "ccx:", strings.ReplaceAll(err.Error(), "\n", " "))
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("ccx", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	base := fs.String("url", "http://127.0.0.1:7777", "cc base url")
	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("parse flags: %w", err)
	}
	if fs.Arg(0) != "inbox" {
		return errors.New("usage: ccx [-url <cc base url>] inbox --json [--after <seq>]")
	}
	inbox := flag.NewFlagSet("inbox", flag.ContinueOnError)
	inbox.SetOutput(io.Discard)
	asJSON := inbox.Bool("json", false, "print JSON")
	after := inbox.String("after", "", "wait until the frame seq exceeds this")
	if err := inbox.Parse(fs.Args()[1:]); err != nil {
		return fmt.Errorf("parse inbox flags: %w", err)
	}
	if !*asJSON {
		return errors.New("inbox needs --json")
	}
	return fetchInbox(ctx, *base, *after, stdout)
}

func fetchInbox(ctx context.Context, base, after string, stdout io.Writer) error {
	u, err := url.Parse(strings.TrimRight(base, "/") + "/api/inbox")
	if err != nil {
		return fmt.Errorf("parse url: %w", err)
	}
	if after != "" {
		u.RawQuery = url.Values{"after": {after}}.Encode()
	}
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("cc unreachable at %s: %w", base, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("cc answered %s: %s", resp.Status, strings.TrimSpace(string(msg)))
	}
	if _, err := io.Copy(stdout, resp.Body); err != nil {
		return fmt.Errorf("print inbox: %w", err)
	}
	return nil
}
