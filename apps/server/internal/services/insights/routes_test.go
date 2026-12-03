package insights_test

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/handlers/handlerstest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/insights"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/insights/derive"
)

type cannedScoper struct {
	mu    sync.Mutex
	asked []string
}

func (s *cannedScoper) Scope(_ context.Context, _ time.Time, repo, feature string) (insights.Scope, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.asked = append(s.asked, repo+"/"+feature)
	return cannedScope(), nil
}

func routedModule(st *cannedStore) (*http.ServeMux, *cannedScoper) {
	scoper := &cannedScoper{}
	mux := http.NewServeMux()
	insights.Build(insights.Deps{
		Store: st, Scoper: scoper, Clock: fixedClock{now}, Logger: slog.New(slog.DiscardHandler),
	}).Routes(mux)
	return mux, scoper
}

func get(t *testing.T, h http.Handler, target string, into any) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, target, http.NoBody))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET %s = %d %q, want 200", target, rec.Code, rec.Body.String())
	}
	if err := json.Unmarshal(rec.Body.Bytes(), into); err != nil {
		t.Fatalf("GET %s: decode: %v", target, err)
	}
	return rec
}

func TestModule_Routes(t *testing.T) {
	t.Parallel()
	st := &cannedStore{
		merged: []derive.TicketFact{mergedFact()},
		ticket: derive.TicketFacts{Runs: []derive.RunFact{{
			ID: 1, Kind: "agent", Tokens: 1500, StartedAt: now.Add(-3 * time.Hour), EndedAt: now.Add(-2 * time.Hour),
		}}},
	}
	mux, _ := routedModule(st)

	t.Run("the page route answers the page for the scope the query names", func(t *testing.T) {
		t.Parallel()
		var page insights.Page
		get(t, mux, "/api/insights?repo=alpha&metric=wall", &page)
		if page.Params.Metric != derive.MetricWall || page.Scope == "" || len(page.Tiles) == 0 {
			t.Errorf("GET /api/insights = %+v, want the wall metric with a scope line and tiles", page.Params)
		}
	})

	t.Run("the page route serves an ETag and answers 304 to it", func(t *testing.T) {
		t.Parallel()
		handlerstest.ServesETag(t, mux, "GET /api/insights")
	})

	t.Run("the cost chart route answers dots and buckets", func(t *testing.T) {
		t.Parallel()
		var chart insights.ChartWire
		get(t, mux, "/api/insights/chart?metric=tools", &chart)
		if chart.Unit != "calls" || len(chart.Dots) != 1 || chart.Dots[0].Value != 7 {
			t.Errorf("GET /api/insights/chart = %+v, want one calls dot of value 7", chart)
		}
	})

	t.Run("the rework route answers weeks and a histogram", func(t *testing.T) {
		t.Parallel()
		var chart insights.ReworkWire
		get(t, mux, "/api/insights/rework?rework=conflicted", &chart)
		if chart.Metric != derive.ReworkConflicted || len(chart.Weeks) == 0 {
			t.Errorf("GET /api/insights/rework = %+v, want the conflicted metric with weeks", chart)
		}
	})

	t.Run("the ticket chart route answers the ticket's cumulative spend", func(t *testing.T) {
		t.Parallel()
		var chart insights.TicketChartWire
		get(t, mux, "/api/s/acme/alpha/7/insights/chart", &chart)
		if len(chart.Steps) != 1 || chart.Steps[0].Tokens != 1500 {
			t.Errorf("GET ticket chart steps = %+v, want one step of 1500 tokens", chart.Steps)
		}
	})

}

func TestModule_Routes_scope(t *testing.T) {
	t.Parallel()
	mux, scoper := routedModule(&cannedStore{})

	var chart insights.ChartWire
	get(t, mux, "/api/insights/chart?repo=zed&feature=f", &chart)
	if diff := cmp.Diff([]string{"zed/f"}, scoper.asked); diff != "" {
		t.Errorf("scoper asked mismatch (-want +got):\n%s", diff)
	}
}
