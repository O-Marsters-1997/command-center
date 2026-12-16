package web_test

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/reconciletest"
	storepkg "github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/web"
)

type featureRow struct {
	URL         string   `json:"url"`
	Ref         string   `json:"ref"`
	Selectable  bool     `json:"selectable"`
	WillArm     bool     `json:"armed"`
	SessionPath string   `json:"session_path"`
	Blocking    []string `json:"blocking"`
}

type featureJSON struct {
	FeatureScope string `json:"feature_scope"`
	TicketCount  int    `json:"ticket_count"`
	WaveCount    int    `json:"wave_count"`
	LaunchCount  int    `json:"launch_count"`
	Waves        []struct {
		Name    string       `json:"name"`
		Word    string       `json:"word"`
		Note    string       `json:"note"`
		Tickets []featureRow `json:"tickets"`
	} `json:"waves"`
	Launched *struct {
		Stamp string `json:"stamp"`
	} `json:"launched"`
	Sections []struct {
		Key  string       `json:"key"`
		Rows []featureRow `json:"rows"`
	} `json:"sections"`
	Groups []struct {
		Root     *featureRow  `json:"root"`
		Children []featureRow `json:"children"`
	} `json:"groups"`
}

func getFeature(t *testing.T, server *web.Server, path string) featureJSON {
	t.Helper()
	rec := do(t, server, http.MethodGet, path, req{})
	if rec.Code != http.StatusOK {
		t.Fatalf("GET %s: status = %d, want 200: %s", path, rec.Code, rec.Body)
	}
	var got featureJSON
	if err := json.Unmarshal([]byte(rec.Body), &got); err != nil {
		t.Fatalf("GET %s: decode: %v", path, err)
	}
	return got
}

func threeFeatureServer(t *testing.T) *web.Server {
	t.Helper()
	return newServer(threeFeatureStore(t), testNow)
}

func threeFeatureStore(t *testing.T) *storepkg.Store {
	t.Helper()
	store := openStore(t)
	reconciletest.Tickets(t, store,
		storepkg.Ticket{URL: "sandbox://ROOT", Feature: "board-scope", Branch: "root"},
		storepkg.Ticket{
			URL: "sandbox://CHILD", Feature: "board-scope", Branch: "child", BlockedBy: []string{"sandbox://ROOT"},
		},
		storepkg.Ticket{URL: "sandbox://LONE", Feature: "sqlc-migration", Branch: "lone"},
	)
	if err := store.SaveObservation(t.Context(), derive.Observation{ObservedAt: testNow}); err != nil {
		t.Fatalf("SaveObservation: %v", err)
	}
	return store
}

func TestFeaturePage(t *testing.T) {
	t.Parallel()

	t.Run("sections the board and marks launchable rows", func(t *testing.T) {
		t.Parallel()
		got := getFeature(t, threeFeatureServer(t), "/api/f/board-scope")

		var keys []string
		var armed []string
		for _, section := range got.Sections {
			keys = append(keys, section.Key)
			for _, row := range section.Rows {
				if !row.Selectable {
					t.Errorf("GET /api/f/board-scope row %s selectable = false, want true", row.Ref)
				}
				if row.WillArm {
					armed = append(armed, row.Ref)
				}
			}
		}
		if diff := cmp.Diff([]string{"ready", "blocked"}, keys); diff != "" {
			t.Errorf("GET /api/f/board-scope sections mismatch (-want +got):\n%s", diff)
		}
		if diff := cmp.Diff([]string{"#CHILD"}, armed); diff != "" {
			t.Errorf("GET /api/f/board-scope armed rows mismatch (-want +got):\n%s", diff)
		}
		if got.LaunchCount != 2 {
			t.Errorf("GET /api/f/board-scope launch_count = %d, want 2", got.LaunchCount)
		}
	})

	t.Run("the groups carry the dependency edges the graph draws", func(t *testing.T) {
		t.Parallel()
		got := getFeature(t, threeFeatureServer(t), "/api/f/board-scope")

		if len(got.Groups) != 1 || got.Groups[0].Root == nil || len(got.Groups[0].Children) != 1 {
			t.Fatalf("GET /api/f/board-scope groups = %+v, want one root with one child", got.Groups)
		}
		child := got.Groups[0].Children[0]
		if diff := cmp.Diff([]string{"sandbox://ROOT"}, child.Blocking); diff != "" {
			t.Errorf("GET /api/f/board-scope child blocking mismatch (-want +got):\n%s", diff)
		}
		if child.SessionPath == "" {
			t.Errorf("GET /api/f/board-scope child session_path is empty")
		}
	})

	t.Run("a feature whose tickets all settled still draws its whole graph", func(t *testing.T) {
		t.Parallel()
		st := threeFeatureStore(t)
		merged := storepkg.Settlement{Outcome: storepkg.SettledMerged}
		for _, url := range []string{"sandbox://ROOT", "sandbox://CHILD"} {
			if err := st.Withdraw(t.Context(), derive.TicketURL(url), testNow, merged); err != nil {
				t.Fatalf("Withdraw %s: %v", url, err)
			}
		}
		got := getFeature(t, newServer(st, testNow), "/api/f/board-scope")

		if got.TicketCount != 2 || len(got.Groups) != 2 {
			t.Errorf("GET /api/f/board-scope = %d tickets in %d groups, want 2 in 2", got.TicketCount, len(got.Groups))
		}
	})

	t.Run("an unknown feature is 404", func(t *testing.T) {
		t.Parallel()
		if rec := do(t, threeFeatureServer(t), http.MethodGet, "/api/f/bogus", req{}); rec.Code != http.StatusNotFound {
			t.Errorf("GET /api/f/bogus status = %d, want 404", rec.Code)
		}
	})

	t.Run("names the launch, tickets and waves", func(t *testing.T) {
		t.Parallel()
		ctx := t.Context()
		store := threeFeatureStore(t)
		launchedAt := testNow.Add(-2 * time.Hour)
		if err := store.QueueLaunch(ctx, storepkg.LaunchRequest{
			Ticket: "sandbox://ROOT", PromptHash: "hash-1", Group: "group-a", Workflow: reconciletest.DefaultRef, At: launchedAt,
		}); err != nil {
			t.Fatalf("QueueLaunchIntent(sandbox://ROOT): %v", err)
		}
		if err := store.ApplyLaunches(ctx, launchedAt); err != nil {
			t.Fatalf("ApplyLaunchIntents: %v", err)
		}
		server := newServer(store, testNow)

		launched := getFeature(t, server, "/api/f/board-scope")
		wantStamp := launchedAt.UTC().Format(time.RFC3339)
		if launched.Launched == nil || launched.Launched.Stamp != wantStamp {
			t.Errorf("GET /api/f/board-scope launched = %+v, want stamp %s", launched.Launched, wantStamp)
		}
		if launched.TicketCount != 2 || launched.WaveCount != 2 {
			t.Errorf("GET /api/f/board-scope tickets, waves = %d, %d, want 2, 2", launched.TicketCount, launched.WaveCount)
		}

		if len(launched.Waves) != 2 || len(launched.Waves[1].Tickets) != 1 ||
			launched.Waves[1].Word != "blocked" || launched.Waves[1].Note != "Unlocks when #ROOT merges" {
			t.Errorf("GET /api/f/board-scope waves = %+v, want a second blocked wave unlocked by #ROOT", launched.Waves)
		}

		unlaunched := getFeature(t, server, "/api/f/sqlc-migration")
		if unlaunched.Launched != nil {
			t.Errorf("GET /api/f/sqlc-migration launched = %+v, want null", unlaunched.Launched)
		}
		if unlaunched.TicketCount != 1 || unlaunched.WaveCount != 1 {
			t.Errorf("GET /api/f/sqlc-migration tickets, waves = %d, %d, want 1, 1",
				unlaunched.TicketCount, unlaunched.WaveCount)
		}
	})
}
