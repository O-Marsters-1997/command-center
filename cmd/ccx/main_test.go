package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/O-Marsters-1997/command-center/apps/server"
	"github.com/O-Marsters-1997/command-center/apps/server/client"
)

func run(ctx context.Context, args []string, stdout io.Writer) error {
	app := newApp(slog.New(slog.DiscardHandler), stdout, io.Discard)
	return app.Run(ctx, append([]string{"ccx"}, args...))
}

func failure(err error) client.Error {
	var cerr *client.Error
	if errors.As(err, &cerr) {
		return *cerr
	}
	return client.Error{Code: client.ExitUsage}
}

func exitCode(err error) client.ExitCode { return failure(err).Code }

func TestRun_Status(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("CC-Build", "other")
		if _, err := w.Write([]byte(`{"state":"up","build":"other","seq":3}`)); err != nil {
			t.Error(err)
		}
	}))
	defer srv.Close()

	var out, warn bytes.Buffer
	app := newApp(slog.New(slog.DiscardHandler), &out, &warn)
	if err := app.Run(t.Context(), []string{"ccx", "-url", srv.URL, "status", "--json"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), `"state":"up"`) {
		t.Errorf("stdout = %q, want state up", out.String())
	}
	if !strings.Contains(warn.String(), "build mismatch") {
		t.Errorf("stderr = %q, want a build mismatch warning", warn.String())
	}
	if strings.Contains(out.String(), "mismatch") {
		t.Errorf("stdout carries the warning: %q", out.String())
	}

	srv.Close()
	out.Reset()
	err := run(t.Context(), []string{"-url", srv.URL, "status", "--json"}, &out)
	if exitCode(err) != client.ExitDown || !strings.Contains(out.String(), `"state":"down"`) {
		t.Errorf("down: code %d stdout %q", exitCode(err), out.String())
	}
}

func TestRun_Schema(t *testing.T) {
	t.Parallel()
	var list bytes.Buffer
	if err := run(t.Context(), []string{"schema"}, &list); err != nil {
		t.Fatal(err)
	}
	if got, want := strings.Fields(list.String()), client.Commands(); !slices.Equal(got, want) {
		t.Errorf("ccx schema = %v, want %v", got, want)
	}

	var out bytes.Buffer
	if err := run(t.Context(), []string{"schema", "transcript"}, &out); err != nil {
		t.Fatal(err)
	}
	if !json.Valid(out.Bytes()) {
		t.Errorf("ccx schema transcript = %q, want JSON", out.String())
	}

	err := run(t.Context(), []string{"schema", "nope"}, io.Discard)
	if got := exitCode(err); got != client.ExitUsage {
		t.Errorf("ccx schema nope exit = %v, want %v", got, client.ExitUsage)
	}
}

func TestRun_StatusEqualBuilds(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("CC-Build", server.Build())
		if _, err := w.Write([]byte(`{"state":"up","build":"` + server.Build() + `","seq":3}`)); err != nil {
			t.Error(err)
		}
	}))
	defer srv.Close()

	var out, warn bytes.Buffer
	app := newApp(slog.New(slog.DiscardHandler), &out, &warn)
	if err := app.Run(t.Context(), []string{"ccx", "-url", srv.URL, "status", "--json"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), `"state":"up"`) || warn.Len() != 0 {
		t.Errorf("stdout = %q, stderr = %q, want state up and no warning", out.String(), warn.String())
	}
}

func TestRun_JSONFailure(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.NotFoundHandler())
	base := srv.URL
	srv.Close()

	var out bytes.Buffer
	err := run(t.Context(), []string{"-url", base, "inbox", "--json"}, &out)
	var got client.Error
	if jsonErr := json.Unmarshal(out.Bytes(), &got); jsonErr != nil || got.Code != client.ExitDown || got.Message == "" {
		t.Errorf("stdout = %q (%v), want {error, code:2}", out.String(), jsonErr)
	}
	if exitCode(err) != client.ExitDown {
		t.Errorf("exit code = %d, want %d", exitCode(err), client.ExitDown)
	}
}

func TestRun_Verb(t *testing.T) {
	t.Parallel()

	serve := func(t *testing.T, status int, reason string, got *url.Values) string {
		t.Helper()
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/api/intents/7" {
				if _, err := w.Write([]byte(`{"seq":9,"phase":"finished","outcome":"done","detail":""}`)); err != nil {
					t.Error(err)
				}
				return
			}
			if err := r.ParseForm(); err != nil {
				t.Error(err)
			}
			*got = r.PostForm
			if status == http.StatusOK {
				if _, err := w.Write([]byte(`{"intent":7,"seq":8}`)); err != nil {
					t.Error(err)
				}
				return
			}
			http.Error(w, reason, status)
		}))
		t.Cleanup(srv.Close)
		return srv.URL
	}

	t.Run("accepted posts the ticket url, verb and note", func(t *testing.T) {
		t.Parallel()
		var got url.Values
		base := serve(t, http.StatusOK, "", &got)
		args := []string{"-url", base, "verb", "o/r#1", "follow-up", "--note", "go on"}
		var out bytes.Buffer
		err := run(t.Context(), args, &out)
		if err != nil {
			t.Fatalf("run: %v", err)
		}
		if got.Get("ticket") != "o/r#1" || got.Get("verb") != "follow-up" || got.Get("prompt") != "go on" {
			t.Errorf("posted %v, want ticket o/r#1, verb follow-up, prompt go on", got)
		}
		if !strings.Contains(out.String(), `"intent":7`) {
			t.Errorf("stdout = %q, want the queued intent", out.String())
		}
	})

	t.Run("wait prints the finished intent", func(t *testing.T) {
		t.Parallel()
		var got url.Values
		base := serve(t, http.StatusOK, "", &got)
		var out bytes.Buffer
		err := run(t.Context(), []string{"-url", base, "verb", "o/r#1", "kill", "--wait"}, &out)
		if err != nil {
			t.Fatalf("run: %v", err)
		}
		if !strings.Contains(out.String(), `"phase":"finished"`) {
			t.Errorf("stdout = %q, want the finished intent", out.String())
		}
	})

	t.Run("refused carries cc's reason and is not unreachable", func(t *testing.T) {
		t.Parallel()
		var got url.Values
		base := serve(t, http.StatusConflict, "not offered while Running", &got)
		err := run(t.Context(), []string{"-url", base, "verb", "o/r#1", "raise"}, &bytes.Buffer{})
		if !strings.Contains(failure(err).Message, "not offered while Running") || exitCode(err) != client.ExitRefused {
			t.Errorf("run error = %v, want cc's reason and exit code %d", err, client.ExitRefused)
		}
	})

	t.Run("unreachable when cc is down", func(t *testing.T) {
		t.Parallel()
		srv := httptest.NewServer(http.NotFoundHandler())
		base := srv.URL
		srv.Close()
		err := run(t.Context(), []string{"-url", base, "verb", "o/r#1", "raise"}, &bytes.Buffer{})
		if exitCode(err) != client.ExitDown {
			t.Errorf("run error = %v, want exit code %d", err, client.ExitDown)
		}
	})
}

func TestRun_QueueCommands(t *testing.T) {
	t.Parallel()

	var launches atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api/intents/5":
			_, _ = w.Write([]byte(`{"seq":9,"phase":"finished","outcome":"failed","detail":"closure refused"}`))
		case r.URL.Path == "/api/ticket":
			state := "queued"
			if launches.Add(1) > 1 {
				state = "running"
			}
			_, _ = fmt.Fprintf(w, `{"seq":%d,"state":%q}`, launches.Load(), state)
		case r.URL.Path == "/api/features/project:x/import":
			_, _ = w.Write([]byte(`{"intent":5,"seq":1}`))
		default:
			_, _ = w.Write([]byte(`{"intent":0,"seq":1}`))
		}
	}))
	t.Cleanup(srv.Close)

	t.Run("track prints the queued answer", func(t *testing.T) {
		t.Parallel()
		var out bytes.Buffer
		if err := run(t.Context(), []string{"-url", srv.URL, "repo", "track", "o/r"}, &out); err != nil {
			t.Fatalf("run: %v", err)
		}
		if !strings.Contains(out.String(), `"seq":1`) {
			t.Errorf("stdout = %q, want the queued answer", out.String())
		}
	})

	t.Run("a refused import exits 4 with the reason", func(t *testing.T) {
		t.Parallel()
		err := run(t.Context(), []string{"-url", srv.URL, "feature", "import", "project:x", "--repo", "o/r", "--wait"}, &bytes.Buffer{})
		if exitCode(err) != client.ExitRefused || !strings.Contains(failure(err).Message, "closure refused") {
			t.Errorf("run error = %v, want exit %d with the reason", err, client.ExitRefused)
		}
	})

	t.Run("launch pause and resume print the requested state", func(t *testing.T) {
		t.Parallel()
		for sub, want := range map[string]string{"pause": `{"paused":true}`, "resume": `{"paused":false}`} {
			var out bytes.Buffer
			if err := run(t.Context(), []string{"-url", srv.URL, "launch", sub, "--json"}, &out); err != nil {
				t.Fatalf("run launch %s: %v", sub, err)
			}
			if got := strings.TrimSpace(out.String()); got != want {
				t.Errorf("launch %s --json = %q, want %q", sub, got, want)
			}
		}
	})

	t.Run("launch wait returns once the ticket is running", func(t *testing.T) {
		t.Parallel()
		if err := run(t.Context(), []string{"-url", srv.URL, "launch", "o/r#1", "--wait"}, &bytes.Buffer{}); err != nil {
			t.Fatalf("run: %v", err)
		}
		if launches.Load() < 2 {
			t.Errorf("ticket polls = %d, want at least 2", launches.Load())
		}
	})
}

func TestRun(t *testing.T) {
	t.Parallel()

	t.Run("prints the inbox and passes --after", func(t *testing.T) {
		t.Parallel()
		var gotQuery string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			gotQuery = r.URL.RawQuery
			if _, err := w.Write([]byte(`{"seq":4}`)); err != nil {
				t.Error(err)
			}
		}))
		defer srv.Close()

		var out bytes.Buffer
		if err := run(t.Context(), []string{"-url", srv.URL, "inbox", "--json", "--after", "3"}, &out); err != nil {
			t.Fatalf("run: %v", err)
		}
		if out.String() != `{"seq":4}` || gotQuery != "after=3" {
			t.Errorf("run printed %q with query %q, want {\"seq\":4} with after=3", out.String(), gotQuery)
		}
	})

	t.Run("prints a ticket's transcript", func(t *testing.T) {
		t.Parallel()
		var gotURL string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			gotURL = r.URL.RequestURI()
			if _, err := w.Write([]byte(`{"runs":[]}`)); err != nil {
				t.Error(err)
			}
		}))
		defer srv.Close()

		var out bytes.Buffer
		if err := run(t.Context(), []string{"-url", srv.URL, "transcript", "o/r#76", "--json", "--after", "4"}, &out); err != nil {
			t.Fatalf("run: %v", err)
		}
		if out.String() != `{"runs":[]}` || gotURL != "/api/transcript?after=4&ref=o%2Fr%2376" {
			t.Errorf("run printed %q from %q, want the runs from /api/transcript?after=4&ref=o%%2Fr%%2376", out.String(), gotURL)
		}
	})

	t.Run("one-line error for an unknown ticket", func(t *testing.T) {
		t.Parallel()
		srv := httptest.NewServer(http.NotFoundHandler())
		defer srv.Close()

		err := run(t.Context(), []string{"-url", srv.URL, "transcript", "o/r#9", "--json"}, &bytes.Buffer{})
		if err == nil {
			t.Error("run error = nil, want an error for cc's 404")
		}
	})

	t.Run("one-line error when cc is down", func(t *testing.T) {
		t.Parallel()
		srv := httptest.NewServer(http.NotFoundHandler())
		url := srv.URL
		srv.Close()

		err := run(t.Context(), []string{"-url", url, "inbox", "--json"}, &bytes.Buffer{})
		if msg := failure(err).Message; msg == "" || strings.Contains(msg, "\n") {
			t.Errorf("run error = %v, want a one-line error", err)
		}
	})

	t.Run("one-line error while cc is starting", func(t *testing.T) {
		t.Parallel()
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, "cc is starting", http.StatusServiceUnavailable)
		}))
		defer srv.Close()

		err := run(t.Context(), []string{"-url", srv.URL, "inbox", "--json"}, &bytes.Buffer{})
		if exitCode(err) != client.ExitWaiting || !strings.Contains(failure(err).Message, "cc is starting") {
			t.Errorf("run error = %v, want exit code %d saying cc is starting", err, client.ExitWaiting)
		}
	})
}
