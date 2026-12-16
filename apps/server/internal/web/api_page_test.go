package web_test

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/db/cctest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/published/publishedtest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/reconciletest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/usage"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/web"
)

func TestAPIPages(t *testing.T) {
	t.Parallel()

	st := seededStore(t, testNow)
	server := newServer(st, testNow)

	tests := []struct {
		path string
		keys []string
	}{
		{"/api/home", []string{"running", "nav"}},
		{"/api/tickets", []string{"groups", "nav"}},
		{"/api/factory", []string{"scope", "lanes"}},
		{"/api/activity", []string{"days", "total", "tabs", "features"}},
		{"/api/activity/tray", []string{"in_progress", "recent"}},
		{"/api/insights", []string{"params", "tiles"}},
		{"/api/repos", []string{"groups", "projects"}},
		{"/api/launch", []string{"features"}},
		{"/api/rail", []string{"groups", "limits"}},
		{"/api/rail?current=/tickets", []string{"groups", "limits"}},
		{"/api/launch/candidates?ticket=sandbox://CC-1", []string{"models"}},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			t.Parallel()

			first := do(t, server, http.MethodGet, tt.path, req{})
			if first.Code != http.StatusOK {
				t.Fatalf("GET %s: status = %d, want 200: %s", tt.path, first.Code, first.Body)
			}
			if got := first.Header.Get("Content-Type"); got != "application/json" {
				t.Errorf("GET %s: Content-Type = %q, want application/json", tt.path, got)
			}
			var decoded map[string]json.RawMessage
			if err := json.Unmarshal([]byte(first.Body), &decoded); err != nil {
				t.Fatalf("GET %s: body is not a JSON object: %v", tt.path, err)
			}
			for _, key := range tt.keys {
				if _, ok := decoded[key]; !ok {
					t.Errorf("GET %s: no %q key in %s", tt.path, key, first.Body)
				}
			}
			if strings.Contains(first.Body, `"age":"`) {
				t.Errorf("GET %s carries a server-formatted age: %s", tt.path, first.Body)
			}

			etag := first.Header.Get("ETag")
			if etag == "" {
				t.Fatalf("GET %s: no ETag", tt.path)
			}
			repeat := do(t, server, http.MethodGet, tt.path, req{Header: http.Header{"If-None-Match": {etag}}})
			if repeat.Code != http.StatusNotModified {
				t.Errorf("GET %s with If-None-Match = %d, want 304", tt.path, repeat.Code)
			}
			if repeat.Body != "" {
				t.Errorf("GET %s 304 carries a body: %q", tt.path, repeat.Body)
			}
		})
	}
}

func TestAPIPages_keymap(t *testing.T) {
	t.Parallel()

	rec := do(t, newServer(openStore(t), testNow), http.MethodGet, "/api/keymap", req{})
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/keymap: status = %d, want 200", rec.Code)
	}
	var groups []struct {
		Title string `json:"title"`
		Rows  []struct {
			Keys string `json:"keys"`
			Does string `json:"does"`
		} `json:"rows"`
	}
	if err := json.Unmarshal([]byte(rec.Body), &groups); err != nil {
		t.Fatalf("GET /api/keymap: decode: %v", err)
	}
	if len(groups) == 0 || groups[0].Title == "" || len(groups[0].Rows) == 0 || groups[0].Rows[0].Keys == "" {
		t.Errorf("GET /api/keymap = %s, want titled groups of keyed rows", rec.Body)
	}
}

func TestAPIPages_unreachable(t *testing.T) {
	t.Parallel()

	dsn, drop, err := cctest.Create(t.Context())
	if err != nil {
		t.Fatalf("cctest.Create: %v", err)
	}
	st, err := store.OpenStore(dsn, store.SkipMigrate())
	if err != nil {
		t.Fatalf("OpenStore: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	pool, err := pgxpool.New(t.Context(), dsn)
	if err != nil {
		t.Fatalf("pgxpool.New: %v", err)
	}
	t.Cleanup(pool.Close)
	framing, err := store.OpenStore(dsn, store.SkipMigrate())
	if err != nil {
		t.Fatalf("OpenStore(framing): %v", err)
	}
	framed := reconcile.New(framing, usage.New(pool, nil), config.Config{}, reconciletest.BuiltinSource())
	board := publishedtest.Board(t, framed, testNow)
	if err := framing.Close(); err != nil {
		t.Fatalf("Close(framing): %v", err)
	}
	server := web.NewServer(web.Deps{
		Logger: slog.New(slog.DiscardHandler), Clock: fixedClock(testNow),
		Reconcile: reconcile.New(st, nil, config.Config{}, reconciletest.BuiltinSource()),
		Board:     board,
	})
	if err := drop(); err != nil {
		t.Fatalf("drop database: %v", err)
	}

	rec := do(t, server, http.MethodGet, "/api/tickets", req{})
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("GET /api/tickets with the database closed: status = %d, want 503: %s", rec.Code, rec.Body)
	}
	var banner struct {
		Glyph string `json:"glyph"`
		Text  string `json:"text"`
	}
	if err := json.Unmarshal([]byte(rec.Body), &banner); err != nil {
		t.Fatalf("GET /api/tickets 503 body is not the banner: %v", err)
	}
	if banner.Glyph != "failed" || banner.Text == "" {
		t.Errorf("503 banner = %+v, want a failed glyph and text", banner)
	}
}
