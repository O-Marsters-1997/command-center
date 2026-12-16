package web_test

import (
	"encoding/json"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/web/view"
)

func homeJSON(t *testing.T, server http.Handler) view.Home {
	t.Helper()
	rec := do(t, server, http.MethodGet, "/api/home", req{})
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/home = %d, want 200: %s", rec.Code, rec.Body)
	}
	var home view.Home
	if err := json.Unmarshal([]byte(rec.Body), &home); err != nil {
		t.Fatalf("decode home: %v", err)
	}
	return home
}

func TestHome(t *testing.T) {
	t.Parallel()

	home := homeJSON(t, newServer(railStore(t, true), testNow))

	t.Run("lists the running ticket", func(t *testing.T) {
		t.Parallel()
		if len(home.Running) != 1 || home.Running[0].Ref != "#CC-3" {
			t.Errorf("running = %+v, want #CC-3 only", home.Running)
		}
	})

	t.Run("shows usage dollars beside the limits", func(t *testing.T) {
		t.Parallel()
		if home.Usage.Spent.Label != "Spent this window" || home.Usage.Spent.Sub != "0 merged" {
			t.Errorf("spent = %+v, want the window spend with 0 merged", home.Usage.Spent)
		}
		if len(home.Usage.Limits) != 2 {
			t.Errorf("limits = %d, want 2", len(home.Usage.Limits))
		}
	})

	t.Run("an empty inbox carries its message", func(t *testing.T) {
		t.Parallel()
		if len(home.Needs) != 0 || home.Empty.Needs == "" {
			t.Errorf("needs = %+v, empty = %q, want no items and a message", home.Needs, home.Empty.Needs)
		}
	})
}

func TestMarkVisit(t *testing.T) {
	t.Parallel()

	st := railStore(t, true)
	rec := do(t, newServer(st, testNow), http.MethodPost, "/api/visit", req{Form: url.Values{}})
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/visit = %d %s, want 200", rec.Code, rec.Body)
	}
	got, err := st.LastVisit(t.Context())
	if err != nil || !got.UnwrapOr(time.Time{}).Equal(testNow) {
		t.Errorf("LastVisit() = %v, %v, want %v", got, err, testNow)
	}
}

func TestHome_PrimaryAction(t *testing.T) {
	t.Parallel()

	st, _ := sessionStoreEnding(t, sessionRunOpts{Kind: "agent", Prompt: "p", Outcome: derive.OutcomeFailed})
	home := homeJSON(t, newServer(st, testNow))
	if len(home.Needs) == 0 {
		t.Fatal("needs = 0 items, want at least one")
	}
	for i, item := range home.Needs {
		for j, a := range item.Actions {
			if want := i == 0 && j == 0; a.Primary != want {
				t.Errorf("needs[%d].actions[%d].primary = %t, want %t", i, j, a.Primary, want)
			}
		}
	}
}
