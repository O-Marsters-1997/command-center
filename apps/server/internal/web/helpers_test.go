package web_test

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/harness/claude"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/tracker"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/tracker/trackertest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/db/cctest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/published"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/published/publishedtest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/factory"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/insights"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/memory"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/reconciletest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/repos"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/review"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/usage"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/stream"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/web"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/web/view"
)

func openStore(t *testing.T) *store.Store {
	t.Helper()
	return cctest.Store(t)
}

type frozenClock struct{ at time.Time }

func (c frozenClock) Now() time.Time { return c.at }

func fixedClock(at time.Time) web.Clock { return frozenClock{at} }

func dispositionAsPushed(t *testing.T, st *store.Store, ticketURL string, at time.Time) {
	t.Helper()
	reconciletest.Run(t, st, reconciletest.RunOpts{
		TicketURL: ticketURL, Kind: "agent", PromptHash: "hash-1",
		Pgid: 111, StartedAt: at, LogPath: "/state/runs/1.jsonl",
		Outcome: option.Some(derive.OutcomePush), ExitCode: option.Some(0), EndedAt: at,
	})
}

var testNow = time.Date(2026, 8, 20, 12, 0, 0, 0, time.UTC)

func openServer(st *store.Store, clock web.Clock, dataDir string, opts ...web.Option) *web.Server {
	return openTrackedServer(st, clock, dataDir, nil, opts...)
}

func openTrackedServer(
	st *store.Store, clock web.Clock, dataDir string, resolve tracker.Resolver, opts ...web.Option,
) *web.Server {
	logger := slog.New(slog.DiscardHandler)
	deps := web.Deps{
		Logger: logger, Clock: clock, DataDir: dataDir, Hub: stream.NewHub(),
		Reconcile: reconcile.New(st, nil, config.Config{}, reconciletest.BuiltinSource()),
	}
	board := published.New(deps.Hub)
	deps.Board = board
	if pool := cctest.Pool(st); pool != nil {
		if resolve == nil {
			resolve = func(tracker.Kind, string) (tracker.Source, error) { return &trackertest.Source{}, nil }
		}
		deps.Repos = repos.New(pool, resolve, clock, deps.Hub, logger)
		module := usage.New(pool, logger)
		deps.Usage = module
		fac := factory.New(pool, clock.Now)
		if err := fac.ApplyBuiltins(context.Background()); err != nil {
			panic(fmt.Sprintf("apply builtin workflows: %v", err))
		}
		deps.Factory = fac
		deps.Reconcile = reconcile.New(st, module, config.Config{}, fac)
		deps.Review = review.New(pool, logger)
		deps.Memory = memory.New(pool, logger)
		reader := view.NewReader(
			deps.Reconcile, claude.Logs{}, board, deps.Usage, deps.Memory, deps.Repos, dataDir, view.ReaderSettings{},
		)
		deps.Insights = insights.New(pool, reader, clock, logger)
	}
	return serve(deps, opts...)
}

var republishers sync.Map

func serve(deps web.Deps, opts ...web.Option) *web.Server {
	if deps.Board == nil {
		deps.Board = published.New(stream.Discard{})
	}
	server := web.NewServer(deps, opts...)
	if deps.Usage == nil {
		return server
	}
	publish := func(ctx context.Context) error {
		return publishedtest.Publish(ctx, deps.Reconcile, deps.Board, deps.Clock.Now())
	}
	republishers.Store(server, publish)
	if err := publish(context.Background()); err != nil {
		return server
	}
	return server
}

func republish(t *testing.T, h http.Handler) {
	t.Helper()
	fn, ok := republishers.Load(h)
	if !ok {
		return
	}
	if err := fn.(func(context.Context) error)(t.Context()); err != nil {
		t.Logf("republish: %v", err)
	}
}

type nudgeFunc func()

func (f nudgeFunc) Nudge() { f() }

func openNudgingServer(st *store.Store, nudge func(), opts ...web.Option) *web.Server {
	spender := usage.New(cctest.Pool(st), nil)
	fac := factory.New(cctest.Pool(st), time.Now)
	if err := fac.ApplyBuiltins(context.Background()); err != nil {
		panic(fmt.Sprintf("apply builtin workflows: %v", err))
	}
	return serve(web.Deps{
		Logger: slog.New(slog.DiscardHandler), Usage: spender, Factory: fac,
		Reconcile: reconcile.New(st, spender, config.Config{}, fac),
		Repos:     repos.New(cctest.Pool(st), nil, nil, nil, nil), Clock: fixedClock(testNow), Nudger: nudgeFunc(nudge),
	}, opts...)
}

func newServer(st *store.Store, now time.Time, opts ...web.Option) *web.Server {
	return openServer(st, fixedClock(now), "", opts...)
}

type req struct {
	Form   url.Values
	Header http.Header
	Origin string
}

type resp struct {
	Code     int
	Header   http.Header
	Body     string
	Location string
}

func do(t *testing.T, h http.Handler, method, target string, r req) resp {
	t.Helper()
	republish(t, h)
	body := ""
	if r.Form != nil {
		body = r.Form.Encode()
	}
	request := httptest.NewRequest(method, target, strings.NewReader(body))
	if r.Form != nil {
		request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	for key, values := range r.Header {
		request.Header[key] = slices.Clone(values)
	}
	if r.Origin != "-" {
		origin := r.Origin
		if origin == "" {
			origin = "http://" + request.Host
		}
		request.Header.Set("Origin", origin)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, request)
	return resp{
		Code: rec.Code, Header: rec.Header().Clone(), Body: rec.Body.String(),
		Location: rec.Header().Get("Location"),
	}
}

func renderPath(t *testing.T, server *web.Server, path string) string {
	t.Helper()
	rec := do(t, server, http.MethodGet, path, req{})
	if rec.Code != http.StatusOK {
		t.Fatalf("GET %s: status = %d, want 200", path, rec.Code)
	}
	return rec.Body
}

func observedTickets(t *testing.T, tickets ...store.Ticket) *store.Store {
	t.Helper()
	st := openStore(t)
	reconciletest.Tickets(t, st, tickets...)
	if err := st.SaveObservation(t.Context(), derive.Observation{ObservedAt: testNow}); err != nil {
		t.Fatalf("SaveObservation: %v", err)
	}
	return st
}

func track(t *testing.T, st *store.Store, tracked ...repos.Repo) *store.Store {
	t.Helper()
	module := repos.New(cctest.Pool(st), nil, nil, nil, nil)
	for _, repo := range tracked {
		repo.Phase, repo.TrackedAt = derive.RepoReady, testNow
		if err := module.UpsertRepo(t.Context(), repo); err != nil {
			t.Fatalf("UpsertRepo(%s): %v", repo.Name, err)
		}
	}
	return st
}

func named(names ...string) []repos.Repo {
	out := make([]repos.Repo, 0, len(names))
	for _, name := range names {
		out = append(out, repos.Repo{Name: name})
	}
	return out
}
