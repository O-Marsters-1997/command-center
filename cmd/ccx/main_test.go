package main

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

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
		if err := run(context.Background(), []string{"-url", srv.URL, "inbox", "--json", "--after", "3"}, &out); err != nil {
			t.Fatalf("run: %v", err)
		}
		if out.String() != `{"seq":4}` || gotQuery != "after=3" {
			t.Errorf("run printed %q with query %q, want {\"seq\":4} with after=3", out.String(), gotQuery)
		}
	})

	t.Run("prints a ticket's transcript", func(t *testing.T) {
		t.Parallel()
		var gotPath string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			gotPath = r.URL.Path
			if _, err := w.Write([]byte(`{"runs":[]}`)); err != nil {
				t.Error(err)
			}
		}))
		defer srv.Close()

		var out bytes.Buffer
		if err := run(t.Context(), []string{"-url", srv.URL, "transcript", "o/r#76", "--json"}, &out); err != nil {
			t.Fatalf("run: %v", err)
		}
		if out.String() != `{"runs":[]}` || gotPath != "/api/s/o/r/76/transcript" {
			t.Errorf("run printed %q from %q, want the runs from /api/s/o/r/76/transcript", out.String(), gotPath)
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

		err := run(context.Background(), []string{"-url", url, "inbox", "--json"}, &bytes.Buffer{})
		if err == nil || strings.Contains(err.Error(), "\n") {
			t.Errorf("run error = %v, want a one-line error", err)
		}
	})

	t.Run("one-line error while cc is starting", func(t *testing.T) {
		t.Parallel()
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, "cc is starting", http.StatusServiceUnavailable)
		}))
		defer srv.Close()

		err := run(context.Background(), []string{"-url", srv.URL, "inbox", "--json"}, &bytes.Buffer{})
		if err == nil || !strings.Contains(err.Error(), "cc is starting") {
			t.Errorf("run error = %v, want it to say cc is starting", err)
		}
	})
}
