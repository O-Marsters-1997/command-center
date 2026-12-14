// Package client is the HTTP client behind the ccx commands.
package client

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"runtime/debug"
	"strconv"
	"strings"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
)

const requestTimeout = 40 * time.Second

// Client talks to a running cc daemon.
type Client struct {
	Base  string // http://127.0.0.1:<port>, from the shared config
	Build string // this binary's Build
	Warn  io.Writer
}

func New(cfg config.Config, warn io.Writer) *Client {
	return &Client{
		Base:  "http://" + net.JoinHostPort("127.0.0.1", strconv.Itoa(cfg.Port)),
		Build: build(),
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

func build() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "unknown"
	}
	for _, s := range info.Settings {
		if s.Key == "vcs.revision" {
			return s.Value
		}
	}
	return "unknown"
}

func (c *Client) Inbox(ctx context.Context, after option.Option[uint64]) (json.RawMessage, error) {
	var query url.Values
	if n, ok := after.Get(); ok {
		query = url.Values{"after": {strconv.FormatUint(n, 10)}}
	}
	return c.get(ctx, "/api/inbox", query)
}

func (c *Client) Transcript(ctx context.Context, ticket string) (json.RawMessage, error) {
	repo, n, ok := strings.Cut(ticket, "#")
	owner, name, slash := strings.Cut(repo, "/")
	if !ok || !slash || owner == "" || name == "" || n == "" {
		return nil, &Error{Code: ExitUsage, Message: fmt.Sprintf("ticket %q is not owner/repo#n", ticket)}
	}
	path := "/api/s/" + url.PathEscape(owner) + "/" + url.PathEscape(name) + "/" + url.PathEscape(n) + "/transcript"
	return c.get(ctx, path, nil)
}

func (c *Client) Verb(ctx context.Context, ticket string, verb derive.Verb, note string) error {
	raw, err := c.get(ctx, "/api/inbox", nil)
	if err != nil {
		return err
	}
	var inbox struct {
		Rows []struct{ Ticket, URL string } `json:"rows"`
	}
	if err := json.Unmarshal(raw, &inbox); err != nil {
		return &Error{Code: ExitUsage, Message: fmt.Sprintf("decode inbox: %v", err)}
	}
	var ticketURL string
	for _, r := range inbox.Rows {
		if r.Ticket == ticket {
			ticketURL = r.URL
		}
	}
	if ticketURL == "" {
		return &Error{Code: ExitUsage, Message: ticket + " is not in the inbox"}
	}

	form := url.Values{"verb": {string(verb)}, "ticket": {ticketURL}, "prompt": {note}}
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.Base+"/api/verb", strings.NewReader(form.Encode()))
	if err != nil {
		return &Error{Code: ExitUsage, Message: fmt.Sprintf("build request: %v", err)}
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	noRedirect := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := noRedirect.Do(req)
	if err != nil {
		return c.down(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= http.StatusBadRequest {
		return refused(resp)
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
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, c.down(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, refused(resp)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, &Error{Code: ExitDown, Message: fmt.Sprintf("read response: %v", err)}
	}
	return body, nil
}

func (c *Client) down(err error) *Error {
	return &Error{Code: ExitDown, Message: fmt.Sprintf("cc unreachable at %s: %v", c.Base, err)}
}

func refused(resp *http.Response) *Error {
	msg, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
	text := strings.Join(strings.Fields(string(msg)), " ")
	if resp.StatusCode == http.StatusServiceUnavailable {
		return &Error{Code: ExitWaiting, Message: "cc is starting: " + text}
	}
	return &Error{Code: ExitRefused, Message: fmt.Sprintf("cc answered %s: %s", resp.Status, text)}
}
