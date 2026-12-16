package server

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"maps"
	"net"
	"net/http"
	"slices"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/sync/errgroup"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/gh"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/git"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/harness"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/harness/claude"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/meter"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/notify"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/runner"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/tracker"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/loop"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/published"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/factory"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/insights"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/memory"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/repos"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/review"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/transcripts"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/usage"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/stream"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/web"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/web/view"
)

// App is one Command Centre instance: the flock, the store, the loop and the page.
type App struct {
	cfg       config.Config
	logger    *slog.Logger
	lock      *Flock
	seams     Seams
	ws        config.Workspace
	starting  http.Handler
	mu        sync.Mutex
	pool      *pgxpool.Pool
	reconcile *reconcile.Module
	board     *published.Board
	repos     *repos.Module
	loop      *loop.Loop
	sampler   *loop.Sampler
	disk      *loop.DiskSampler
	server    atomic.Pointer[web.Server]
	usage     *usage.Module
	review    *review.Module
}

type Seams struct {
	Resolve     tracker.Resolver
	Clock       loop.Clock
	Observe     loop.ObserveFunc
	Validate    loop.ValidateFunc
	RemoteOf    loop.RemoteFunc
	Forge       gh.Forge
	Runner      runner.Runner
	Harness     harness.Harness
	WrapHarness func(harness.Harness) harness.Harness
	Logs        harness.Logs
	Meter       meter.Meter
	Assets      fs.FS
}

func New(logger *slog.Logger, env config.Env, seams Seams) (*App, error) {
	return open(logger, env, seams, true)
}

func Attach(logger *slog.Logger, env config.Env, seams Seams) (*App, error) {
	return open(logger, env, seams, false)
}

func open(logger *slog.Logger, env config.Env, seams Seams, locked bool) (app *App, err error) {
	if seams.Clock == nil {
		seams.Clock = loop.RealClock{}
	}
	if seams.Forge == nil {
		seams.Forge = gh.CLI{}
	}
	if seams.Runner == nil {
		seams.Runner = runner.ProcessRunner{Argv: claude.Argv, Environ: claude.Environ}
	}
	if seams.Logs == nil {
		seams.Logs = claude.Logs{}
	}
	if seams.Meter == nil {
		seams.Meter = meter.PS{}
	}
	if seams.RemoteOf == nil {
		seams.RemoteOf = gh.CLI{}.RepoRemote
	}

	cfg, err := config.Load(env)
	if err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}
	if seams.Harness == nil {
		seams.Harness = claude.Harness{
			Runner: seams.Runner, Command: cfg.AgentCommand, ProjectsDir: cfg.ClaudeProjectsDir, Now: seams.Clock.Now,
		}
	}
	if seams.WrapHarness != nil {
		seams.Harness = seams.WrapHarness(seams.Harness)
	}
	ws, err := config.ResolveWorkspace(cfg.DataDir)
	if err != nil {
		return nil, fmt.Errorf("resolve workspace: %w", err)
	}
	var lock *Flock
	if locked {
		if lock, err = Lock(ws.LockPath); err != nil {
			return nil, fmt.Errorf("lock workspace: %w", err)
		}
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, lock.Close())
		}
	}()

	if err := loop.WriteAgentFiles(ws); err != nil {
		return nil, fmt.Errorf("write agent files: %w", err)
	}

	if seams.Validate == nil {
		seams.Validate = repos.Validate
	}
	if seams.Resolve == nil {
		seams.Resolve = tracker.Resolve(gh.CLI{})
	}

	a := &App{cfg: cfg, logger: logger, lock: lock, seams: seams, ws: ws}
	a.starting = web.NewStarting(Build(), seams.Assets, a.State)
	return a, nil
}

func (a *App) State() view.DaemonState {
	if a.server.Load() == nil {
		return view.DaemonWaiting
	}
	return view.DaemonUp
}

func (a *App) Connect(ctx context.Context) (err error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.server.Load() != nil {
		return nil
	}
	cfg, logger, seams, ws := a.cfg, a.logger, a.seams, a.ws
	hub := stream.NewHub()
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("open insights pool: %w", err)
	}
	defer func() {
		if err != nil {
			pool.Close()
		}
	}()
	usageModule := usage.New(pool, logger)
	memoryModule := memory.New(pool, logger)
	reviewModule := review.New(pool, logger)
	reposModule := repos.New(pool, seams.Resolve, seams.Clock, hub, logger)
	reconcileStore, err := reconcile.OpenStore(cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("open reconcile store: %w", err)
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, reconcileStore.Close())
		}
	}()
	factoryModule := factory.New(pool, seams.Clock.Now)
	if err = factoryModule.ApplyBuiltins(ctx); err != nil {
		return fmt.Errorf("apply builtin workflows: %w", err)
	}
	reconcileModule := reconcile.New(reconcileStore, usageModule, cfg, factoryModule)
	notifier := notify.Log{Logger: logger}
	board := published.New(hub)
	if a.lock != nil {
		board.Record(reconcileModule, notifier, logger)
	}
	if seams.Observe == nil {
		seams.Observe = loop.NewObserver(reposModule, seams.Forge, cfg, logger)
	}
	readerSettings := view.ReaderSettings{BoardPollSeconds: cfg.BoardPollSeconds, SpendLimit5h: cfg.SpendLimit5h}
	reader := view.NewReader(
		reconcileModule, seams.Logs, board, usageModule, memoryModule, reposModule, ws.DataDir, readerSettings,
	)
	insightsModule := insights.New(pool, reader, seams.Clock, logger)
	lp := loop.New(loop.Deps{
		Logger: logger, Usage: usageModule, Memory: memoryModule, Repos: reposModule, Reconcile: reconcileModule,
		Insights: insightsModule, Clock: seams.Clock, Runner: seams.Runner, Harness: seams.Harness, Logs: seams.Logs,
		Observe: seams.Observe, Forge: seams.Forge, Worktrees: git.Library{}, Notifier: notifier,
		Validate: seams.Validate, RemoteOf: seams.RemoteOf, Board: board,
		Config: cfg, Workspace: ws,
	})
	diskReadings := published.NewDiskReadings()
	server := web.NewServer(web.Deps{
		Logger: logger, Clock: seams.Clock, DataDir: ws.DataDir, Build: Build(), Nudger: lp.Nudger(), Disk: diskReadings,
		SpendLimit5h: cfg.SpendLimit5h, BoardPollSeconds: cfg.BoardPollSeconds,
		AgentCommand: cfg.AgentCommand, Hub: hub, Board: board, Assets: seams.Assets,
		Insights: insightsModule, Usage: usageModule, Statusline: usageModule, Harness: seams.Harness, Logs: seams.Logs,
		Reconcile: reconcileModule, Factory: factoryModule, Review: reviewModule, Memory: memoryModule, Repos: reposModule,
		Transcripts: transcripts.New(reconcileModule, seams.Logs, logger),
	})

	a.pool = pool
	a.reconcile = reconcileModule
	a.board = board
	a.repos = reposModule
	a.loop = lp
	a.sampler = &loop.Sampler{
		Logger: logger, Memory: memoryModule, Reconcile: reconcileModule, Meter: seams.Meter,
		Clock: seams.Clock, Publisher: hub,
	}
	a.disk = &loop.DiskSampler{
		Logger: logger, Disk: git.Du{}, Readings: diskReadings, Clock: seams.Clock, Publisher: hub,
		Paths: func() []string { return worktreePaths(board) },
	}
	a.usage = usageModule
	a.review = reviewModule
	a.server.Store(server)
	return nil
}

func worktreePaths(board *published.Board) []string {
	latest, ok := board.Latest()
	if !ok {
		return nil
	}
	return slices.Sorted(maps.Values(latest.Frame.Input.Obs.Worktrees))
}

func (a *App) RunOnce(ctx context.Context) error {
	if err := a.Connect(ctx); err != nil {
		return err
	}
	if err := a.loop.RunOnce(ctx); err != nil {
		return fmt.Errorf("run loop once: %w", err)
	}
	return nil
}

func (a *App) SampleOnce(ctx context.Context) error {
	if err := a.Connect(ctx); err != nil {
		return err
	}
	if err := a.sampler.SampleOnce(ctx); err != nil {
		return fmt.Errorf("sample once: %w", err)
	}
	return nil
}

func (a *App) Reconcile() *reconcile.Module { return a.reconcile }

func (a *App) Board() *published.Board { return a.board }

func (a *App) Repos() *repos.Module { return a.repos }

func (a *App) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s := a.server.Load(); s != nil {
			s.ServeHTTP(w, r)
			return
		}
		a.starting.ServeHTTP(w, r)
	})
}

func (a *App) connectWithBackoff(ctx context.Context) bool {
	delay := 500 * time.Millisecond
	for {
		err := a.Connect(ctx)
		if err == nil {
			return true
		}
		a.logger.WarnContext(ctx, "store unreachable, retrying", "err", err, "retry_in", delay)
		select {
		case <-ctx.Done():
			return false
		case <-a.seams.Clock.After(delay):
		}
		delay = min(delay*2, 10*time.Second)
	}
}

func (a *App) Run(ctx context.Context) error {
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	g, ctx := errgroup.WithContext(ctx)

	srv := &http.Server{
		Addr:              net.JoinHostPort("127.0.0.1", strconv.Itoa(a.cfg.Port)),
		Handler:           web.AllowHosts(a.cfg.Domain, a.Handler()),
		ReadHeaderTimeout: 5 * time.Second,
		// net/http Shutdown waits for active streams; cancel their request contexts first.
		BaseContext: func(net.Listener) context.Context { return ctx },
	}

	a.logger.Info("serving", "addr", "http://"+srv.Addr)

	ready := make(chan struct{})
	g.Go(func() error {
		if a.connectWithBackoff(ctx) {
			close(ready)
		}
		return nil
	})
	g.Go(func() error {
		defer stop()
		select {
		case <-ready:
		case <-ctx.Done():
			return nil
		}
		if err := a.loop.Run(ctx); err != nil {
			return fmt.Errorf("run loop: %w", err)
		}
		return nil
	})
	g.Go(func() error {
		defer stop()
		select {
		case <-ready:
		case <-ctx.Done():
			return nil
		}
		if err := a.sampler.Run(ctx); err != nil {
			return fmt.Errorf("run sampler: %w", err)
		}
		return nil
	})
	g.Go(func() error {
		defer stop()
		select {
		case <-ready:
		case <-ctx.Done():
			return nil
		}
		if err := a.disk.Run(ctx); err != nil {
			return fmt.Errorf("run disk sampler: %w", err)
		}
		return nil
	})
	g.Go(func() error {
		defer stop()
		err := srv.ListenAndServe()
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return fmt.Errorf("serve %s: %w", srv.Addr, err)
	})
	g.Go(func() error {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdown); err != nil {
			return fmt.Errorf("shut down server: %w", err)
		}
		return nil
	})

	if err := g.Wait(); err != nil {
		return fmt.Errorf("run services: %w", err)
	}
	return nil
}

func (a *App) Close() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.pool == nil {
		return a.lock.Close()
	}
	a.pool.Close()
	return errors.Join(a.reconcile.Close(), a.lock.Close())
}
