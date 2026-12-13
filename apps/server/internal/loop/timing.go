package loop

import (
	"context"
	"log/slog"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
)

type tickTiming struct {
	Validate, Observe, Absorb, Refresh, Push, Cut, Removal time.Duration
	Repos                                                  int
	LiveCommandRuns                                        int
}

func observedRepos(obs derive.Observation) int {
	names := map[string]bool{}
	for _, m := range []map[string]string{obs.SettingsErrors, obs.RepoErrors} {
		for name := range m {
			names[name] = true
		}
	}
	for name := range obs.Settings {
		names[name] = true
	}
	return len(names)
}

func (tt tickTiming) log(ctx context.Context, logger *slog.Logger) {
	logger.InfoContext(ctx, "tick timing",
		"validate", tt.Validate, "observe", tt.Observe, "absorb", tt.Absorb,
		"refresh", tt.Refresh, "push", tt.Push, "cut", tt.Cut, "removal", tt.Removal,
		"repos", tt.Repos, "live_command_runs", tt.LiveCommandRuns)
}

type observeTiming struct {
	Fetch, Settings, PullRequests, Tips, Worktrees time.Duration
}

func (observeTiming) measure(d *time.Duration, f func() error) error {
	start := time.Now()
	defer func() { *d = time.Since(start) }()
	return f()
}

func (ot observeTiming) log(ctx context.Context, logger *slog.Logger, repo string) {
	logger.InfoContext(ctx, "observe timing", "repo", repo,
		"fetch", ot.Fetch, "settings", ot.Settings, "pull_requests", ot.PullRequests,
		"tips", ot.Tips, "worktrees", ot.Worktrees)
}

func (l *Loop) timed(d *time.Duration, f func() error) error {
	start := l.clock.Now()
	defer func() { *d = l.clock.Now().Sub(start) }()
	return f()
}
