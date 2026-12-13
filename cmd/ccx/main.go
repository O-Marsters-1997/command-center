package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"
	"time"
)

const requestTimeout = 40 * time.Second

var errUnreachable = errors.New("cc unreachable")

func main() {
	if err := run(context.Background(), os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "ccx:", strings.ReplaceAll(err.Error(), "\n", " "))
		if errors.Is(err, errUnreachable) {
			os.Exit(2)
		}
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
	switch fs.Arg(0) {
	case "inbox":
		return runInbox(ctx, *base, fs.Args()[1:], stdout)
	case "transcript":
		return runTranscript(ctx, *base, fs.Args()[1:], stdout)
	case "verb":
		return runVerb(ctx, *base, fs.Args()[1:])
	default:
		return errors.New("usage: ccx [-url <cc base url>] inbox --json [--after <seq>] | transcript <owner/repo#n> --json | verb <owner/repo#n> <verb> [--note <text>]")
	}
}

func runInbox(ctx context.Context, base string, args []string, stdout io.Writer) error {
	inbox := flag.NewFlagSet("inbox", flag.ContinueOnError)
	inbox.SetOutput(io.Discard)
	asJSON := inbox.Bool("json", false, "print JSON")
	after := inbox.String("after", "", "wait until the frame seq exceeds this")
	if err := inbox.Parse(args); err != nil {
		return fmt.Errorf("parse inbox flags: %w", err)
	}
	if !*asJSON {
		return errors.New("inbox needs --json")
	}
	var query url.Values
	if *after != "" {
		query = url.Values{"after": {*after}}
	}
	return fetch(ctx, base, "/api/inbox", query, stdout)
}

func runTranscript(ctx context.Context, base string, args []string, stdout io.Writer) error {
	if len(args) == 0 {
		return errors.New("transcript needs <owner/repo#n>")
	}
	repo, n, ok := strings.Cut(args[0], "#")
	owner, name, slash := strings.Cut(repo, "/")
	if !ok || !slash || owner == "" || name == "" || n == "" {
		return fmt.Errorf("ticket %q is not owner/repo#n", args[0])
	}
	transcript := flag.NewFlagSet("transcript", flag.ContinueOnError)
	transcript.SetOutput(io.Discard)
	asJSON := transcript.Bool("json", false, "print JSON")
	if err := transcript.Parse(args[1:]); err != nil {
		return fmt.Errorf("parse transcript flags: %w", err)
	}
	if !*asJSON {
		return errors.New("transcript needs --json")
	}
	path := "/api/s/" + url.PathEscape(owner) + "/" + url.PathEscape(name) + "/" + url.PathEscape(n) + "/transcript"
	return fetch(ctx, base, path, nil, stdout)
}

func fetch(ctx context.Context, base, path string, query url.Values, stdout io.Writer) error {
	u, err := url.Parse(strings.TrimRight(base, "/") + path)
	if err != nil {
		return fmt.Errorf("parse url: %w", err)
	}
	u.RawQuery = query.Encode()
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("%w at %s: %w", errUnreachable, base, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("cc answered %s: %s", resp.Status, strings.TrimSpace(string(msg)))
	}
	if _, err := io.Copy(stdout, resp.Body); err != nil {
		return fmt.Errorf("print response: %w", err)
	}
	return nil
}

func runVerb(ctx context.Context, base string, args []string) error {
	fs := flag.NewFlagSet("verb", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	note := fs.String("note", "", "message for a note-taking verb")
	if len(args) < 2 {
		return errors.New("usage: ccx verb <owner/repo#n> <verb> [--note <text>]")
	}
	if err := fs.Parse(args[2:]); err != nil {
		return fmt.Errorf("parse verb flags: %w", err)
	}
	var inbox bytes.Buffer
	if err := fetch(ctx, base, "/api/inbox", nil, &inbox); err != nil {
		return err
	}
	var rows struct {
		Rows []struct{ Ticket, URL string } `json:"rows"`
	}
	if err := json.Unmarshal(inbox.Bytes(), &rows); err != nil {
		return fmt.Errorf("decode inbox: %w", err)
	}
	i := slices.IndexFunc(rows.Rows, func(r struct{ Ticket, URL string }) bool { return r.Ticket == args[0] })
	if i < 0 {
		return fmt.Errorf("%s is not in the inbox", args[0])
	}

	form := url.Values{"verb": {args[1]}, "ticket": {rows.Rows[i].URL}, "prompt": {*note}}
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(base, "/")+"/api/verb", strings.NewReader(form.Encode()))
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("%w at %s: %w", errUnreachable, base, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= http.StatusBadRequest {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("%s", strings.TrimSpace(string(msg)))
	}
	return nil
}
