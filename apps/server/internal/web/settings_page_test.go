package web_test

import (
	"encoding/json"
	"net/http"
	"net/url"
	"testing"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
)

func TestSaveSetting(t *testing.T) {
	t.Parallel()
	post := func(st *store.Store, form url.Values) resp {
		t.Helper()
		return do(t, newServer(st, testNow), http.MethodPost, "/api/settings", req{Form: form})
	}

	t.Run("a value is stored and its undo resets a first change", func(t *testing.T) {
		t.Parallel()
		st := seededStore(t, testNow)
		rec := post(st, url.Values{"key": {"max_agents"}, "value": {"4"}})
		if rec.Code != http.StatusOK {
			t.Fatalf("POST /api/settings = %d %s, want 200", rec.Code, rec.Body)
		}
		var saved struct {
			Row struct {
				Number   option.Option[int] `json:"number"`
				CanReset bool               `json:"can_reset"`
			} `json:"row"`
			Undo struct {
				Reset bool `json:"reset"`
			} `json:"undo"`
		}
		if err := json.Unmarshal([]byte(rec.Body), &saved); err != nil {
			t.Fatalf("decode saved: %v", err)
		}
		if saved.Row.Number.UnwrapOr(0) != 4 || !saved.Row.CanReset || !saved.Undo.Reset {
			t.Errorf("saved = %+v, want number 4, can_reset and a reset undo", saved)
		}
		owner, err := st.OwnerSettings(t.Context())
		if err != nil || owner.MaxAgents.UnwrapOr(0) != 4 {
			t.Fatalf("OwnerSettings() = %+v, %v, want max agents 4", owner, err)
		}

		post(st, url.Values{"key": {"max_agents"}, "reset": {"true"}})
		owner, err = st.OwnerSettings(t.Context())
		if err != nil || owner.MaxAgents.IsSome() {
			t.Errorf("OwnerSettings() after reset = %+v, %v, want no override", owner, err)
		}
	})

	t.Run("the pause limit is stored and 101 is refused", func(t *testing.T) {
		t.Parallel()
		st := seededStore(t, testNow)
		if rec := post(st, url.Values{"key": {"spend_limit_5h"}, "value": {"80"}}); rec.Code != http.StatusOK {
			t.Fatalf("POST 80 = %d %s, want 200", rec.Code, rec.Body)
		}
		owner, err := st.OwnerSettings(t.Context())
		if err != nil || owner.SpendLimit5h.UnwrapOr(-1) != 80 {
			t.Fatalf("OwnerSettings() = %+v, %v, want spend limit 80", owner, err)
		}
		if rec := post(st, url.Values{"key": {"spend_limit_5h"}, "value": {"101"}}); rec.Code != http.StatusBadRequest {
			t.Errorf("POST 101 = %d, want 400", rec.Code)
		}
	})

	t.Run("the subscription plan is stored, shown and can be cleared", func(t *testing.T) {
		t.Parallel()
		st := seededStore(t, testNow)
		rec := post(st, url.Values{"key": {"subscription_plan"}, "value": {"Max 5x"}})
		if rec.Code != http.StatusOK {
			t.Fatalf("POST /api/settings = %d %s, want 200", rec.Code, rec.Body)
		}
		var saved struct {
			Row struct {
				Text     string `json:"text"`
				CanReset bool   `json:"can_reset"`
			} `json:"row"`
		}
		if err := json.Unmarshal([]byte(rec.Body), &saved); err != nil {
			t.Fatalf("decode saved: %v", err)
		}
		if saved.Row.Text != "Max 5x" || !saved.Row.CanReset {
			t.Errorf("saved row = %+v, want text Max 5x and can_reset", saved.Row)
		}
		post(st, url.Values{"key": {"subscription_plan"}, "reset": {"true"}})
		owner, err := st.OwnerSettings(t.Context())
		if err != nil || owner.Plan.IsSome() {
			t.Errorf("OwnerSettings() after reset = %+v, %v, want no plan", owner, err)
		}
	})

	t.Run("a refused write stores nothing", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
			name string
			form url.Values
		}{
			{"read-only key", url.Values{"key": {"agent_command"}, "value": {"4"}}},
			{"above the range", url.Values{"key": {"max_agents"}, "value": {"13"}}},
			{"below the range", url.Values{"key": {"max_commands"}, "value": {"0"}}},
			{"not a number", url.Values{"key": {"max_agents"}, "value": {"many"}}},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()
				st := seededStore(t, testNow)
				if rec := post(st, tt.form); rec.Code != http.StatusBadRequest {
					t.Errorf("POST /api/settings %v = %d, want 400", tt.form, rec.Code)
				}
				owner, err := st.OwnerSettings(t.Context())
				if err != nil || owner.MaxAgents.IsSome() || owner.MaxCommands.IsSome() {
					t.Errorf("OwnerSettings() = %+v, %v, want no override", owner, err)
				}
			})
		}
	})
}
