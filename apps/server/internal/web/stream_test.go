package web_test

import (
	"bufio"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/db/cctest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/reconciletest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/repos"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/usage"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/stream"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/web"
)

type sseClient struct {
	lines chan string
}

func connectStream(t *testing.T, base string) *sseClient {
	t.Helper()
	ctx := t.Context()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/stream", nil)
	if err != nil {
		t.Fatalf("NewRequest(/stream): %v", err)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("GET /stream: %v", err)
	}
	t.Cleanup(func() { _ = response.Body.Close() })
	if got := response.Header.Get("Content-Type"); got != "text/event-stream" {
		t.Fatalf("GET /stream Content-Type = %q, want text/event-stream", got)
	}
	c := &sseClient{lines: make(chan string, 64)}
	go func() {
		scanner := bufio.NewScanner(response.Body)
		for scanner.Scan() {
			if line := scanner.Text(); line != "" {
				c.lines <- line
			}
		}
		close(c.lines)
	}()
	if got := c.next(t); got != ": connected" {
		t.Fatalf("first line of /stream = %q, want the connected comment", got)
	}
	return c
}

func (c *sseClient) next(t *testing.T) string {
	t.Helper()
	select {
	case line, ok := <-c.lines:
		if !ok {
			t.Fatal("/stream closed, want another line")
		}
		return line
	case <-time.After(5 * time.Second):
		t.Fatal("no line from /stream within 5s")
		return ""
	}
}

func (c *sseClient) nextData(t *testing.T) string {
	t.Helper()
	for {
		if line := c.next(t); strings.HasPrefix(line, "data: ") {
			return strings.TrimPrefix(line, "data: ")
		}
	}
}

func TestServer_Stream(t *testing.T) {
	hub := stream.NewHub()
	st := track(t, openStore(t), alphaRepo)
	spender := usage.New(cctest.Pool(st), nil)
	server := web.NewServer(web.Deps{
		Logger: slog.New(slog.DiscardHandler), Usage: spender,
		Reconcile: reconcile.New(st, spender, config.Config{}, reconciletest.BuiltinSource()),
		Repos:     repos.New(cctest.Pool(st), nil, nil, nil, nil),
		Clock:     fixedClock(testNow), Hub: hub,
	}, web.WithStreamHeartbeat(10*time.Millisecond))
	ts := httptest.NewServer(server)
	t.Cleanup(ts.Close)

	t.Run("a publish reaches a connected client and a reconnect works", func(t *testing.T) {
		first := connectStream(t, ts.URL)
		hub.Publish(stream.Tick)
		if got := first.nextData(t); !strings.Contains(got, `"topic":"tick"`) {
			t.Errorf("event after a publish = %s, want topic tick", got)
		}

		second := connectStream(t, ts.URL)
		hub.Publish(stream.Memory)
		if got := second.nextData(t); !strings.Contains(got, `"topic":"memory"`) {
			t.Errorf("event on the reconnected stream = %s, want topic memory", got)
		}
	})

	t.Run("an idle stream sends a comment heartbeat", func(t *testing.T) {
		client := connectStream(t, ts.URL)
		if got := client.next(t); got != ": heartbeat" {
			t.Errorf("idle line = %q, want the heartbeat comment", got)
		}
	})
}
