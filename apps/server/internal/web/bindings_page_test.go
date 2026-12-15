package web_test

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/url"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/db/cctest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/factory"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/reconciletest"
	storepkg "github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/repos"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/usage"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/stream"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/web"
)

func TestLaunchModal_bindings(t *testing.T) {
	t.Parallel()
	st := openStore(t)
	reconciletest.Tickets(t, st,
		storepkg.Ticket{URL: "sandbox://CC-1", Repo: "cc-sandbox", Branch: "cc-1", Feature: "project:x"},
		storepkg.Ticket{URL: "sandbox://CC-2", Repo: "cc-sandbox", Branch: "cc-2", Feature: "project:y"},
	)
	pool := cctest.Pool(st)
	fac := factory.New(pool)
	if err := fac.ApplyBuiltins(t.Context()); err != nil {
		t.Fatalf("ApplyBuiltins: %v", err)
	}
	if err := fac.Bind(t.Context(), factory.Binding{Level: factory.LevelFeature, Target: "project:y", Workflow: "v1"}); err != nil {
		t.Fatalf("Bind: %v", err)
	}
	hub := stream.NewHub()
	module := usage.New(pool, nil)
	server := serve(web.Deps{
		Logger: slog.New(slog.DiscardHandler), Clock: fixedClock(testNow), Hub: hub, Factory: fac,
		Reconcile: reconcile.New(st, module, config.Config{}, fac), Usage: module,
		Repos: repos.New(pool, nil, fixedClock(testNow), hub, nil),
	})

	response := do(t, server, http.MethodGet, "/api/launch/candidates?"+url.Values{
		"ticket": {"sandbox://CC-1", "sandbox://CC-2"},
	}.Encode(), req{})
	if response.Code != http.StatusOK {
		t.Fatalf("GET /api/launch/candidates status = %d, want 200", response.Code)
	}
	var modal struct {
		Launches []struct {
			Name    string `json:"name"`
			BoundBy string `json:"bound_by"`
		} `json:"launches"`
	}
	if err := json.Unmarshal([]byte(response.Body), &modal); err != nil {
		t.Fatalf("decode modal: %v", err)
	}
	got := make([]string, len(modal.Launches))
	for i, l := range modal.Launches {
		got[i] = l.Name + " by " + l.BoundBy
	}
	if diff := cmp.Diff([]string{"v0 by default", "v1 by feature"}, got); diff != "" {
		t.Errorf("modal launches mismatch (-want +got):\n%s", diff)
	}
}
