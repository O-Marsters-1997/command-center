// Package client is the HTTP client behind the ccx commands.
package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/web/view"
)

const (
	requestTimeout     = 40 * time.Second
	recordUsageTimeout = 3 * time.Second
)

// Client talks to a running cc daemon.
type Client struct {
	Base  string // http://127.0.0.1:<port>, from the shared config
	Build string // this binary's Build
	Warn  io.Writer

	warned bool
}

func New(cfg config.Config, warn io.Writer) *Client {
	return &Client{
		Base:  "http://" + net.JoinHostPort("127.0.0.1", strconv.Itoa(cfg.Port)),
		Build: server.Build(),
		Warn:  warn,
	}
}

type Verb = derive.Verb

func AfterFlag(s string) (option.Option[uint64], error) {
	if s == "" {
		return option.None[uint64](), nil
	}
	n, err := strconv.ParseUint(s, 10, 64)
	if err != nil {
		return option.None[uint64](), &Error{Code: ExitUsage, Message: fmt.Sprintf("--after %q is not a sequence number", s)}
	}
	return option.Some(n), nil
}

func StatusError(st view.Status) error {
	switch st.State {
	case view.DaemonDown:
		return &Error{Code: ExitDown, Message: "cc is down at " + st.URL}
	case view.DaemonWaiting:
		return &Error{Code: ExitWaiting, Message: "cc is starting"}
	case view.DaemonUp:
	}
	return nil
}

func (c *Client) Status(ctx context.Context) view.Status {
	st := view.Status{State: view.DaemonDown, ClientBuild: c.Build, URL: c.Base}
	body, err := c.get(ctx, "/api/status", nil)
	var cerr *Error
	switch {
	case errors.As(err, &cerr) && cerr.Code == ExitWaiting:
		st.State = view.DaemonWaiting
	case err != nil:
	case json.Unmarshal(body, &st) == nil:
		st.ClientBuild, st.URL = c.Build, c.Base
	}
	return st
}

func (c *Client) Inbox(ctx context.Context, after option.Option[uint64]) (json.RawMessage, error) {
	var query url.Values
	if n, ok := after.Get(); ok {
		query = url.Values{"after": {strconv.FormatUint(n, 10)}}
	}
	return c.get(ctx, "/api/inbox", query)
}

func (c *Client) Ticket(ctx context.Context, ref string, after option.Option[uint64]) (json.RawMessage, error) {
	query := url.Values{"ref": {ref}}
	if n, ok := after.Get(); ok {
		query.Set("after", strconv.FormatUint(n, 10))
	}
	return c.get(ctx, "/api/ticket", query)
}

func (c *Client) Trace(ctx context.Context, ref string) (json.RawMessage, error) {
	return c.get(ctx, "/api/trace", url.Values{"ref": {ref}})
}

func (c *Client) Open(ctx context.Context, dir string) (view.RepoMatch, error) {
	var match view.RepoMatch
	body, err := c.get(ctx, "/api/repos/match", url.Values{"dir": {dir}})
	if err != nil {
		return match, err
	}
	if err := json.Unmarshal(body, &match); err != nil {
		return match, &Error{Code: ExitRefused, Message: fmt.Sprintf("decode repo match: %v", err)}
	}
	return match, nil
}

func (c *Client) Transcript(ctx context.Context, ref string, after option.Option[uint64]) (json.RawMessage, error) {
	query := url.Values{"ref": {ref}}
	if n, ok := after.Get(); ok {
		query.Set("after", strconv.FormatUint(n, 10))
	}
	return c.get(ctx, "/api/transcript", query)
}

func (c *Client) Verb(ctx context.Context, ref string, verb derive.Verb, note string) (view.Queued, error) {
	return c.postQueued(ctx, "/api/verb", url.Values{"verb": {string(verb)}, "ticket": {ref}, "prompt": {note}})
}

func (c *Client) Track(ctx context.Context, repo string) (view.Queued, error) {
	return c.postQueued(ctx, "/api/repos/track", url.Values{"repo": {repo}})
}

func (c *Client) Import(ctx context.Context, feature, repo string) (view.Queued, error) {
	return c.postQueued(ctx, "/api/features/"+url.PathEscape(feature)+"/import", url.Values{"repo": {repo}})
}

func (c *Client) Launch(ctx context.Context, ref string) (view.Queued, error) {
	return c.postQueued(ctx, "/api/launch", url.Values{"ticket": {ref}})
}

func (c *Client) SetLaunchPause(ctx context.Context, paused bool) (LaunchPauseOutput, error) {
	path := "/api/launch/resume"
	if paused {
		path = "/api/launch/pause"
	}
	if _, err := c.postQueued(ctx, path, url.Values{}); err != nil {
		return LaunchPauseOutput{}, err
	}
	return LaunchPauseOutput{Paused: paused}, nil
}

func (c *Client) WaitStarted(ctx context.Context, ref string) error {
	var after option.Option[uint64]
	for {
		body, err := c.Ticket(ctx, ref, after)
		if err != nil {
			return err
		}
		var row struct {
			Seq   uint64 `json:"seq"`
			State string `json:"state"`
		}
		if err := json.Unmarshal(body, &row); err != nil {
			return &Error{Code: ExitRefused, Message: fmt.Sprintf("decode ticket: %v", err)}
		}
		switch row.State {
		case derive.Blocked.String(), derive.Ready.String(), derive.Queued.String(), derive.StateUnknown.String():
			after = option.Some(row.Seq)
		case derive.Failed.String(), derive.Withdrawn.String(), derive.Cancelled.String(), derive.IssueClosed.String():
			return &Error{Code: ExitRefused, Message: ref + " failed to start"}
		default:
			return nil
		}
	}
}

func (c *Client) postForm(ctx context.Context, path string, form url.Values) (json.RawMessage, error) {
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.Base+path, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, &Error{Code: ExitUsage, Message: fmt.Sprintf("build request: %v", err)}
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	status, body, err := c.send(http.DefaultClient, req)
	if err != nil {
		return nil, err
	}
	if status != http.StatusOK {
		return nil, refused(status, body)
	}
	return body, nil
}

func (c *Client) postQueued(ctx context.Context, path string, form url.Values) (view.Queued, error) {
	body, err := c.postForm(ctx, path, form)
	if err != nil {
		return view.Queued{}, err
	}
	var queued view.Queued
	if err := json.Unmarshal(body, &queued); err != nil {
		return view.Queued{}, &Error{Code: ExitRefused, Message: fmt.Sprintf("decode queued response: %v", err)}
	}
	return queued, nil
}

func (c *Client) Wait(ctx context.Context, intent int64) (view.IntentWait, error) {
	var after uint64
	for {
		path := "/api/intents/" + strconv.FormatInt(intent, 10)
		body, err := c.get(ctx, path, url.Values{"after": {strconv.FormatUint(after, 10)}})
		if err != nil {
			return view.IntentWait{}, err
		}
		var wait view.IntentWait
		if err := json.Unmarshal(body, &wait); err != nil {
			return view.IntentWait{}, &Error{Code: ExitRefused, Message: fmt.Sprintf("decode intent: %v", err)}
		}
		switch {
		case wait.Phase != derive.PhaseFinished:
		case wait.Outcome == derive.IntentFailed:
			return wait, &Error{Code: ExitRefused, Message: wait.Detail}
		default:
			return wait, nil
		}
		after = wait.Seq
	}
}

func (c *Client) RecordUsage(ctx context.Context, statusline io.Reader) {
	ctx, cancel := context.WithTimeout(ctx, recordUsageTimeout)
	defer cancel()
	if err := c.postUsage(ctx, statusline); err != nil {
		_, _ = fmt.Fprintf(c.Warn, "record usage: %v\n", err)
	}
}

func (c *Client) postUsage(ctx context.Context, statusline io.Reader) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.Base+"/api/usage", statusline)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	status, body, err := c.send(http.DefaultClient, req)
	if err != nil {
		return err
	}
	if status != http.StatusNoContent {
		return refused(status, body)
	}
	return nil
}

func (c *Client) get(ctx context.Context, path string, query url.Values) (json.RawMessage, error) {
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	u := c.Base + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, &Error{Code: ExitUsage, Message: fmt.Sprintf("build request: %v", err)}
	}
	status, body, err := c.send(http.DefaultClient, req)
	if err != nil {
		return nil, err
	}
	if status != http.StatusOK {
		return nil, refused(status, body)
	}
	return body, nil
}

func (c *Client) send(hc *http.Client, req *http.Request) (status int, body []byte, err error) {
	resp, err := hc.Do(req)
	if err != nil {
		return 0, nil, c.down(err)
	}
	defer func() { err = errors.Join(err, resp.Body.Close()) }()
	if daemon := resp.Header.Get("CC-Build"); daemon != "" && daemon != c.Build && !c.warned && c.Warn != nil {
		c.warned = true
		_, _ = fmt.Fprintf(c.Warn, "ccx: build mismatch: daemon %s, client %s\n", daemon, c.Build)
	}
	body, err = io.ReadAll(resp.Body)
	if err != nil {
		return 0, nil, &Error{Code: ExitDown, Message: fmt.Sprintf("read response: %v", err)}
	}
	return resp.StatusCode, body, nil
}

func (c *Client) down(err error) *Error {
	return &Error{Code: ExitDown, Message: fmt.Sprintf("cc unreachable at %s: %v", c.Base, err)}
}

func refused(status int, body []byte) *Error {
	text := strings.Join(strings.Fields(string(body[:min(len(body), 512)])), " ")
	if status == http.StatusServiceUnavailable {
		return &Error{Code: ExitWaiting, Message: "cc is starting: " + text}
	}
	return &Error{Code: ExitRefused, Message: fmt.Sprintf("cc answered %d %s: %s", status, http.StatusText(status), text)}
}
