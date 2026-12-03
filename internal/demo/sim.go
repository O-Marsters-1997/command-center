package demo

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/O-Marsters-1997/command-center/internal/adapter/gh"
	ccgit "github.com/O-Marsters-1997/command-center/internal/adapter/git"
	"github.com/O-Marsters-1997/command-center/internal/adapter/notify"
	"github.com/O-Marsters-1997/command-center/internal/adapter/tracker"
	"github.com/O-Marsters-1997/command-center/internal/config"
	"github.com/O-Marsters-1997/command-center/internal/loop"
	"github.com/O-Marsters-1997/command-center/internal/services/insights"
	"github.com/O-Marsters-1997/command-center/internal/services/memory"
	"github.com/O-Marsters-1997/command-center/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/internal/services/reconcile/store"
	"github.com/O-Marsters-1997/command-center/internal/services/repos"
	"github.com/O-Marsters-1997/command-center/internal/services/review"
	"github.com/O-Marsters-1997/command-center/internal/services/usage"
	"github.com/O-Marsters-1997/command-center/internal/stream"
	"github.com/O-Marsters-1997/command-center/internal/web"
	"github.com/O-Marsters-1997/command-center/internal/web/view"
)

const maxAgents = 4

var simStart = time.Date(2026, 10, 5, 12, 0, 0, 0, time.UTC)

type issue struct {
	Ticket
	repo   *sandboxRepo
	number int
	url    string
	branch string
}

func (i issue) tracker(urlByID map[string]string) tracker.Ticket {
	blockedBy := make([]string, 0, len(i.BlockedBy))
	for _, id := range i.BlockedBy {
		blockedBy = append(blockedBy, urlByID[id])
	}
	return tracker.Ticket{URL: i.url, Number: i.number, Title: i.Title, BlockedBy: blockedBy}
}

func buildIssues(sc Scenario, sb *Sandbox) ([]issue, error) {
	repos := map[string]*sandboxRepo{}
	for _, r := range sb.repos {
		repos[r.scenarioName] = r
	}
	issues := make([]issue, 0, len(sc.Tickets))
	for n, t := range sc.Tickets {
		repo, ok := repos[t.Repo]
		if !ok {
			return nil, fmt.Errorf("ticket %q: no sandbox repo %q", t.ID, t.Repo)
		}
		number := n + 1
		issues = append(issues, issue{
			Ticket: t,
			repo:   repo,
			number: number,
			url:    fmt.Sprintf("https://github.com/%s/issues/%d", t.Repo, number),
			branch: tracker.BranchSlug(number, t.Title),
		})
	}
	return issues, nil
}

// SimClock advances only when Advance is called.
type SimClock struct {
	mu      sync.Mutex
	now     time.Time
	waiters []waiter
}

type waiter struct {
	at time.Time
	ch chan time.Time
}

func NewSimClock(start time.Time) *SimClock { return &SimClock{now: start} }

func (c *SimClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *SimClock) After(d time.Duration) <-chan time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	ch := make(chan time.Time, 1)
	if d <= 0 {
		ch <- c.now
		return ch
	}
	c.waiters = append(c.waiters, waiter{at: c.now.Add(d), ch: ch})
	return ch
}

func (c *SimClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
	pending := c.waiters[:0]
	for _, w := range c.waiters {
		if w.at.After(c.now) {
			pending = append(pending, w)
			continue
		}
		w.ch <- c.now
	}
	c.waiters = pending
}

// Sim plays a scenario through the real loop and board against fake external services.
type Sim struct {
	scenario  Scenario
	clock     *SimClock
	sandbox   *Sandbox
	forge     *Forge
	agent     *Agent
	store     *store.Store
	reconcile *reconcile.Module
	pool      *pgxpool.Pool
	loop      *loop.Loop
	sampler   *loop.Sampler
	server    *web.Server
	issues    []issue

	authorised map[string]bool
	landed     int
}

func NewSim(ctx context.Context, logger *slog.Logger, sc Scenario) (_ *Sim, err error) {
	sb, err := NewSandbox(ctx, sc.Repos)
	if err != nil {
		return nil, fmt.Errorf("create sandbox: %w", err)
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, sb.Close())
		}
	}()

	issues, err := buildIssues(sc, sb)
	if err != nil {
		return nil, fmt.Errorf("build issues: %w", err)
	}
	clock := NewSimClock(simStart)
	forge := newForge(clock, sb, issues)
	agent := newAgent(clock, issues, sc.Seed)
	resolve := trackerSource(issues)

	ws, err := workspaceIn(sb)
	if err != nil {
		return nil, fmt.Errorf("create workspace: %w", err)
	}
	st, err := store.OpenStore(sb.DSN)
	if err != nil {
		return nil, fmt.Errorf("open store: %w", err)
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, st.Close())
		}
	}()

	hub := stream.NewHub()
	pool, err := pgxpool.New(ctx, sb.DSN)
	if err != nil {
		return nil, fmt.Errorf("open pool: %w", err)
	}
	defer func() {
		if err != nil {
			pool.Close()
		}
	}()
	reposModule := repos.New(pool, resolve, clock, hub, logger)

	cfg := config.Config{DataDir: ws.DataDir, MaxAgents: maxAgents, MaxVerifies: 1, AgentCommand: []string{"demo-agent"}}
	for _, repo := range sb.Repos(clock.Now()) {
		checkout := config.CheckoutPath(cfg.DataDir, repo.Name)
		if err := ccgit.EnsureCheckout(ctx, repo.Name, repo.Remote, "", checkout); err != nil {
			return nil, fmt.Errorf("ensure checkout of %s: %w", repo.Name, err)
		}
		for _, kv := range [][2]string{{"user.name", authorName}, {"user.email", authorEmail}} {
			if _, err := git(ctx, checkout, "config", kv[0], kv[1]); err != nil {
				return nil, fmt.Errorf("set %s in %s: %w", kv[0], repo.Name, err)
			}
		}
		if err := reposModule.UpsertRepo(ctx, repo); err != nil {
			return nil, fmt.Errorf("track repo %s: %w", repo.Name, err)
		}
	}

	usageModule := usage.New(pool, logger)
	memoryModule := memory.New(pool, logger)
	reconcileModule := reconcile.New(st, usageModule, reconcile.Workflows(config.Workflows()))
	lp := loop.New(
		loop.Deps{
			Logger: logger, Usage: usageModule, Memory: memoryModule, Repos: reposModule,
			Reconcile: reconcileModule, Clock: clock, Runner: agent,
			Observe: loop.NewObserver(reconcileModule, reposModule, forge, cfg),
			Forge:   forge, Worktrees: ccgit.Library{}, Notifier: notify.Log{Logger: logger},
			Validate: repos.Validate, RemoteOf: gh.CLI{}.RepoRemote, Publisher: hub,
			Workflows: reconcile.Workflows(config.Workflows()), Config: cfg, Workspace: ws,
		},
	)
	reader := view.NewReader(
		st, reconcileModule, usageModule, memoryModule, reposModule, ws.DataDir, view.ReaderSettings{BoardPollSeconds: 1},
	)
	server := web.NewServer(
		web.Deps{
			Logger: logger, Store: st, Clock: clock, DataDir: ws.DataDir, BoardPollSeconds: 1, Hub: hub,
			Insights: insights.New(pool, reader, clock, logger), Usage: usageModule,
			Reconcile: reconcileModule, Review: review.New(pool, logger), Memory: memoryModule, Repos: reposModule,
		},
	)

	s := &Sim{
		scenario: sc, clock: clock, sandbox: sb, forge: forge, agent: agent, store: st, pool: pool,
		reconcile: reconcileModule, loop: lp, server: server,
		issues: issues,
		sampler: &loop.Sampler{
			Logger: logger, Memory: memoryModule, Reconcile: reconcileModule, Meter: NewMeter(agent),
			Clock: clock, Publisher: hub,
		},
		authorised: map[string]bool{},
	}
	for _, feature := range features(issues) {
		if _, err := st.QueueVerbIntent(ctx, store.VerbRequest{
			Ticket: feature, Verb: derive.VerbImport, At: clock.Now(),
		}); err != nil {
			return nil, fmt.Errorf("queue import of %s: %w", feature, err)
		}
	}
	return s, nil
}

func features(issues []issue) []string {
	var out []string
	for _, i := range issues {
		if !slices.Contains(out, i.Feature) {
			out = append(out, i.Feature)
		}
	}
	return out
}

func workspaceIn(sb *Sandbox) (config.Workspace, error) {
	state := filepath.Join(sb.root, "state")
	ws := config.Workspace{
		DataDir:          sb.root,
		StateDir:         state,
		RunsDir:          sb.RunsDir(),
		SettingsPath:     filepath.Join(state, "agent.json"),
		SystemPromptPath: filepath.Join(state, "system-prompt.md"),
	}
	if err := os.MkdirAll(ws.RunsDir, 0o750); err != nil {
		return ws, fmt.Errorf("create runs dir: %w", err)
	}
	if err := os.MkdirAll(state, 0o750); err != nil {
		return ws, fmt.Errorf("create state dir: %w", err)
	}
	if err := loop.WriteAgentFiles(ws); err != nil {
		return ws, fmt.Errorf("write agent files: %w", err)
	}
	return ws, nil
}

func (s *Sim) Tick(ctx context.Context) error {
	if err := s.landMain(ctx); err != nil {
		return fmt.Errorf("land main: %w", err)
	}
	if err := s.forge.Advance(ctx); err != nil {
		return fmt.Errorf("advance forge: %w", err)
	}
	if err := s.agent.Step(ctx); err != nil {
		return fmt.Errorf("step agent: %w", err)
	}
	if err := s.loop.RunOnce(ctx); err != nil {
		return fmt.Errorf("run loop once: %w", err)
	}
	if err := s.sampler.SampleOnce(ctx); err != nil {
		return fmt.Errorf("sample memory: %w", err)
	}
	states, err := s.states(ctx)
	if err != nil {
		return fmt.Errorf("read ticket states: %w", err)
	}
	if err := s.resolveConflicts(ctx, states); err != nil {
		return fmt.Errorf("resolve conflicts: %w", err)
	}
	if err := s.launchReady(states); err != nil {
		return fmt.Errorf("launch ready tickets: %w", err)
	}
	s.clock.Advance(store.TickPeriod)
	return nil
}

func Serve(ctx context.Context, logger *slog.Logger, sc Scenario, speed float64, addr string) error {
	sim, err := NewSim(ctx, logger, sc)
	if err != nil {
		return fmt.Errorf("create sim: %w", err)
	}
	defer func() {
		if err := sim.Close(); err != nil {
			logger.Error("close demo", "err", err)
		}
	}()

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	srv := &http.Server{
		Addr:              addr,
		Handler:           sim.server,
		ReadHeaderTimeout: 5 * time.Second,
		BaseContext:       func(net.Listener) context.Context { return ctx },
	}
	errs := make(chan error, 2)
	go func() { errs <- sim.run(ctx, speed) }()
	go func() {
		err := srv.ListenAndServe()
		if errors.Is(err, http.ErrServerClosed) {
			err = nil
		}
		errs <- err
	}()

	first := <-errs
	cancel()
	shutdown, stop := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer stop()
	return errors.Join(first, srv.Shutdown(shutdown), <-errs)
}

func (s *Sim) run(ctx context.Context, speed float64) error {
	wait := time.Duration(float64(store.TickPeriod) / speed)
	for ctx.Err() == nil {
		if err := s.Tick(ctx); err != nil && ctx.Err() == nil {
			return fmt.Errorf("tick: %w", err)
		}
		select {
		case <-ctx.Done():
		case <-time.After(wait):
		}
	}
	return nil
}

func (s *Sim) Close() error {
	s.pool.Close()
	return errors.Join(s.store.Close(), s.sandbox.Close())
}

func (s *Sim) states(ctx context.Context) (map[derive.TicketURL]derive.State, error) {
	in, err := s.reconcile.Load(ctx)
	if err != nil {
		return nil, fmt.Errorf("load plan input: %w", err)
	}
	in.Now = s.clock.Now()
	snap := derive.Daemon{Workflows: reconcile.Workflows(config.Workflows())}.Derive(in)
	states := make(map[derive.TicketURL]derive.State, len(s.issues))
	for _, i := range s.issues {
		ref := derive.TicketURL(i.url)
		if e, ok := snap.Entry(ref); ok {
			states[ref] = e.State
		}
	}
	return states, nil
}

func (s *Sim) resolveConflicts(ctx context.Context, states map[derive.TicketURL]derive.State) error {
	for _, i := range s.issues {
		if states[derive.TicketURL(i.url)] != derive.RefreshConflicted {
			continue
		}
		checkout := config.CheckoutPath(s.sandbox.root, i.Repo)
		worktrees, err := ccgit.WorktreePaths(ctx, checkout)
		if err != nil {
			return fmt.Errorf("list worktrees of %s: %w", i.Repo, err)
		}
		dir, ok := worktrees[i.branch]
		if !ok {
			return fmt.Errorf("no worktree for conflicted branch %s", i.branch)
		}
		if _, err := git(ctx, dir, "checkout", "--ours", "--", "."); err != nil {
			return fmt.Errorf("take ours for %s: %w", i.branch, err)
		}
		if _, err := git(ctx, dir, "add", "-A"); err != nil {
			return fmt.Errorf("stage resolution for %s: %w", i.branch, err)
		}
		if _, err := git(ctx, dir, "commit", "-q", "--no-edit"); err != nil {
			return fmt.Errorf("commit resolution for %s: %w", i.branch, err)
		}
	}
	return nil
}

func (s *Sim) launchReady(states map[derive.TicketURL]derive.State) error {
	form := url.Values{}
	for _, i := range s.issues {
		if s.authorised[i.ID] || states[derive.TicketURL(i.url)] != derive.Ready {
			continue
		}
		s.authorised[i.ID] = true
		form.Add("ticket", i.url)
	}
	if len(form) == 0 {
		return nil
	}
	req := httptest.NewRequest(http.MethodPost, "/launch", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	s.server.ServeHTTP(rec, req)
	if rec.Code != http.StatusSeeOther {
		return fmt.Errorf("POST /launch: %d: %s", rec.Code, rec.Body)
	}
	return nil
}

func (s *Sim) landMain(ctx context.Context) error {
	elapsed := s.clock.Now().Sub(simStart)
	for ; s.landed < len(s.scenario.Main); s.landed++ {
		m := s.scenario.Main[s.landed]
		if m.At > elapsed {
			return nil
		}
		if err := s.sandbox.LandOnMain(ctx, m.Repo, m.Files); err != nil {
			return fmt.Errorf("land on main of %s: %w", m.Repo, err)
		}
	}
	return nil
}
