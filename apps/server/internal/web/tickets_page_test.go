package web_test

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/reconciletest"
	storepkg "github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/web"
)

type ticketsBoard struct {
	Sections []struct {
		Key  string `json:"key"`
		Rows []struct {
			URL          string `json:"url"`
			Label        string `json:"label"`
			FeatureTitle string `json:"feature_title"`
			Selectable   bool   `json:"selectable"`
			WillArm      bool   `json:"armed"`
		} `json:"rows"`
	} `json:"sections"`
	Tabs []struct {
		Key     string `json:"key"`
		Current bool   `json:"current"`
	} `json:"tabs"`
	OpenCount    int `json:"open_count"`
	FeatureCount int `json:"feature_count"`
	ProjectCount int `json:"project_count"`
}

func getTickets(t *testing.T, server *web.Server, query string) ticketsBoard {
	t.Helper()
	rec := do(t, server, http.MethodGet, "/api/tickets"+query, req{})
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/tickets%s: status = %d, want 200: %s", query, rec.Code, rec.Body)
	}
	var board ticketsBoard
	if err := json.NewDecoder(strings.NewReader(rec.Body)).Decode(&board); err != nil {
		t.Fatalf("GET /api/tickets%s: decode: %v", query, err)
	}
	return board
}

func sectionKeys(board ticketsBoard) []string {
	var keys []string
	for _, s := range board.Sections {
		keys = append(keys, s.Key)
	}
	return keys
}

func TestTicketsPage(t *testing.T) {
	t.Parallel()

	t.Run("serves the app shell at the page path", func(t *testing.T) {
		t.Parallel()
		rec := do(t, threeFeatureServer(t), http.MethodGet, "/tickets", req{})
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body, `<div id="app">`) {
			t.Errorf("GET /tickets = %d %q, want the app shell", rec.Code, rec.Body)
		}
	})

	t.Run("answers that cc is starting until the loop has published a frame", func(t *testing.T) {
		t.Parallel()
		server := web.NewServer(web.Deps{
			Logger: slog.New(slog.DiscardHandler), Clock: fixedClock(testNow),
			Reconcile: reconcile.New(openStore(t), nil, config.Config{}, reconciletest.BuiltinSource()),
		})
		rec := do(t, server, http.MethodGet, "/api/tickets", req{})
		if rec.Code != http.StatusServiceUnavailable || !strings.Contains(rec.Body, "starting") {
			t.Errorf("GET /api/tickets before the first frame = %d %q, want 503 cc is starting", rec.Code, rec.Body)
		}
	})

	t.Run("shows every feature's tickets in sections with their derived states", func(t *testing.T) {
		t.Parallel()
		board := getTickets(t, threeFeatureServer(t), "")

		got := map[string]string{}
		for _, s := range board.Sections {
			for _, row := range s.Rows {
				got[row.URL] = row.Label
			}
		}
		want := map[string]string{
			"sandbox://ROOT":  "Ready to launch",
			"sandbox://CHILD": "Blocked",
			"sandbox://LONE":  "Ready to launch",
		}
		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("GET /api/tickets row labels mismatch (-want +got):\n%s", diff)
		}
		if diff := cmp.Diff([]string{"ready", "blocked"}, sectionKeys(board)); diff != "" {
			t.Errorf("GET /api/tickets sections mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("counts what the purpose line reports", func(t *testing.T) {
		t.Parallel()
		board := getTickets(t, threeFeatureServer(t), "")

		got := [3]int{board.OpenCount, board.FeatureCount, board.ProjectCount}
		if want := [3]int{3, 2, 0}; got != want {
			t.Errorf("GET /api/tickets open, feature, project counts = %v, want %v", got, want)
		}
	})

	t.Run("titles a labelled feature without its tracker prefix and marks what can be selected", func(t *testing.T) {
		t.Parallel()
		server := newServer(observedTickets(t,
			storepkg.Ticket{URL: "sandbox://ONE", Feature: "project:go-backend", Branch: "one"},
		), testNow)
		board := getTickets(t, server, "")

		row := board.Sections[0].Rows[0]
		if row.FeatureTitle != "go-backend" {
			t.Errorf("GET /api/tickets feature_title = %q, want go-backend", row.FeatureTitle)
		}
		if !row.Selectable || row.WillArm {
			t.Errorf("GET /api/tickets row selectable = %v, will_arm = %v, want true, false", row.Selectable, row.WillArm)
		}
	})

	tabs := []struct {
		name, query, current string
		sections             []string
	}{
		{name: "all", query: "", current: "", sections: []string{"ready", "blocked"}},
		{name: "a filter keeps one section", query: "?filter=blocked", current: "blocked", sections: []string{"blocked"}},
		{name: "an unknown filter shows all", query: "?filter=bogus", current: "", sections: []string{"ready", "blocked"}},
	}
	for _, tt := range tabs {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			board := getTickets(t, threeFeatureServer(t), tt.query)

			if diff := cmp.Diff(tt.sections, sectionKeys(board)); diff != "" {
				t.Errorf("GET /api/tickets%s sections mismatch (-want +got):\n%s", tt.query, diff)
			}
			var current string
			for _, tab := range board.Tabs {
				if tab.Current {
					current = tab.Key
				}
			}
			if current != tt.current {
				t.Errorf("GET /api/tickets%s current tab = %q, want %q", tt.query, current, tt.current)
			}
		})
	}
}
