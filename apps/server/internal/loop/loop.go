package loop

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/git"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/harness"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/runner"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/published"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/repos"
)

type Loop struct {
	logger    *slog.Logger
	usage     Usage
	memory    MemorySink
	reconcile reconciler
	insights  ticketReporter
	observe   ObserveFunc
	clock     Clock
	forge     forge
	worktrees worktrees
	notifier  notifier
	validate  ValidateFunc
	remoteOf  RemoteFunc
	runner    runner.Runner
	harness   harness.Harness
	logs      harness.Logs
	cfg       config.Config
	ws        config.Workspace
	repos     *repos.Module
	nudgeCh   chan struct{}
	board     *published.Board

	lastObserved time.Time
	nextDeadline time.Time
}

func (l *Loop) checkout(repo string) string { return config.CheckoutPath(l.cfg.DataDir, repo) }

func (l *Loop) baseline(ctx context.Context, ticket reconcile.Ticket) (string, error) {
	sha, err := git.BranchTip(ctx, l.checkout(ticket.Repo), ticket.Branch)
	if err != nil {
		return "", fmt.Errorf("read baseline for %s: %w", ticket.URL, err)
	}
	return sha, nil
}

func (l *Loop) event(ctx context.Context, ticketURL string, kind reconcile.EventKind, detail string) error {
	ev := reconcile.Event{At: l.clock.Now(), TicketURL: ticketURL, Kind: kind, Detail: detail}
	if err := l.reconcile.AppendEvent(ctx, ev); err != nil {
		return fmt.Errorf("append %s event for %s: %w", kind, ticketURL, err)
	}
	return nil
}

var errIntentPending = errors.New("intent stays pending")

func (l *Loop) eachIntent(
	ctx context.Context, snap derive.Snapshot, verb derive.Verb, fn func(derive.Intent) (handled, error),
) error {
	return l.consumeEach(withSnapshot(ctx, snap), snap.Intents(verb), fn)
}

func (l *Loop) eachIntentEntry(
	ctx context.Context, snap derive.Snapshot, verb derive.Verb, fn func(derive.Intent, derive.Entry) (handled, error),
) error {
	return l.eachIntent(ctx, snap, verb, func(intent derive.Intent) (handled, error) {
		e, ok := snap.Entry(intent.Ticket)
		if !ok {
			return failedWith(untrackedTicket), nil
		}
		result, err := fn(intent, e)
		if err != nil {
			return handled{}, fmt.Errorf("%s/%s: %w", e.Ticket.Repo, e.Ticket.Branch, err)
		}
		return result, nil
	})
}

func (l *Loop) eachPendingIntent(
	ctx context.Context, in derive.Input, verb derive.Verb, fn func(derive.Intent) (handled, error),
) error {
	return l.consumeEach(ctx, pendingIntents(in, verb), fn)
}

func (l *Loop) consumeEach(
	ctx context.Context, intents []derive.Intent, fn func(derive.Intent) (handled, error),
) error {
	now := l.clock.Now()
	for _, intent := range intents {
		if intent.HeldAt(now) {
			continue
		}
		state := ticketState(ctx, intent.Ticket)
		result, err := fn(intent)
		switch {
		case errors.Is(err, errIntentPending):
			continue
		case err != nil:
			return fmt.Errorf("intent %d for %s: %w", intent.ID, intent.Ticket, err)
		}
		consumption := reconcile.Consumption{
			At: l.clock.Now(), Outcome: result.outcome, Detail: result.detail, Run: result.run, TicketState: state,
		}
		if err := l.reconcile.Consume(ctx, intent.ID, consumption); err != nil {
			return fmt.Errorf("consume intent %d for %s: %w", intent.ID, intent.Ticket, err)
		}
	}
	return nil
}

func (l *Loop) RunOnce(ctx context.Context) error {
	var timing tickTiming
	defer func() { timing.log(ctx, l.logger) }()
	if err := l.reconcile.PruneHistory(ctx, l.clock.Now()); err != nil {
		l.logger.Warn("prune history", "err", err)
	}
	if ids, err := l.reconcile.ClaimExpiredRunLogs(ctx, l.clock.Now()); err != nil {
		l.logger.Warn("claim expired run logs", "err", err)
	} else {
		l.pruneRunLogs(ids)
	}
	if err := l.usage.Prune(ctx, l.clock.Now()); err != nil {
		l.logger.Warn("prune usage", "err", err)
	}
	if err := l.memory.Prune(ctx, l.clock.Now()); err != nil {
		l.logger.Warn("prune memory", "err", err)
	}
	in, err := l.reconcile.Load(ctx)
	if err != nil {
		return l.failTick(ctx, fmt.Errorf("load before intake: %w", err))
	}
	if err := l.intake(ctx, in, &timing); err != nil {
		return l.failTick(ctx, err)
	}

	in, err = l.reconcile.Load(ctx)
	if err != nil {
		return l.failTick(ctx, fmt.Errorf("load before observe: %w", err))
	}
	var obs derive.Observation
	err = l.timed(&timing.Observe, func() error {
		var err error
		if obs, err = l.observe(ctx, in); err != nil {
			return err
		}
		return l.observeRuns(in, &obs)
	})
	if err != nil {
		return l.failTick(ctx, fmt.Errorf("observe: %w", err))
	}

	timing.Repos = observedRepos(obs)
	for _, run := range obs.Runs {
		if run.Alive {
			timing.LiveCommandRuns++
		}
	}

	now := l.clock.Now()
	t := &tick{obs: obs, prev: in.Obs, cancelled: map[int]bool{}, timing: &timing}
	t.obs.ObservedAt = now
	if !l.lastObserved.IsZero() {
		t.obs.TickInterval = now.Sub(l.lastObserved)
	}
	l.lastObserved = now
	if err := l.timed(&timing.Absorb, func() error { return l.absorb(ctx, in, t) }); err != nil {
		return l.failTick(ctx, err)
	}

	f1, err := l.frame(ctx, t)
	if err != nil {
		return l.failTick(ctx, err)
	}
	if err := l.board.Publish(ctx, f1); err != nil {
		return l.failTick(ctx, err)
	}
	t.prev = t.obs
	defer l.publishFinal(ctx, t)
	if err := l.recordRepoProblems(ctx, f1.Snapshot); err != nil {
		return l.failTick(ctx, fmt.Errorf("record repo problems: %w", err))
	}
	if err := l.verbs(ctx, f1, t); err != nil {
		return l.failTick(ctx, err)
	}

	t.obs = l.observeLocal(ctx, t.obs, t.spawned)
	f2, err := l.frame(ctx, t)
	if err != nil {
		return l.failTick(ctx, fmt.Errorf("derive for push: %w", err))
	}
	if err := l.board.Publish(ctx, f2); err != nil {
		return l.failTick(ctx, err)
	}
	return l.failTick(ctx, l.automatic(ctx, f2, t))
}

func (l *Loop) intake(ctx context.Context, in derive.Input, timing *tickTiming) error {
	if err := l.applyTrackIntents(ctx, in); err != nil {
		return fmt.Errorf("track: %w", err)
	}
	if err := l.applyRepoRefreshIntents(ctx, in); err != nil {
		return fmt.Errorf("refresh repos: %w", err)
	}
	if err := l.timed(&timing.Validate, func() error { return l.validateCloningRepos(ctx) }); err != nil {
		return fmt.Errorf("validate repos: %w", err)
	}
	if err := l.applyImportIntents(ctx, in); err != nil {
		return fmt.Errorf("import: %w", err)
	}
	if err := l.applyEditTicketIntents(ctx, in); err != nil {
		return fmt.Errorf("edit ticket: %w", err)
	}
	if err := l.applyLaunchPauseIntents(ctx, in); err != nil {
		return fmt.Errorf("launch pause: %w", err)
	}
	if err := l.applyPlanIntents(ctx, in); err != nil {
		return fmt.Errorf("plan: %w", err)
	}
	if err := l.advancePlans(ctx); err != nil {
		return fmt.Errorf("plans: %w", err)
	}
	return nil
}

func (l *Loop) failTick(ctx context.Context, err error) error {
	if err == nil || ctx.Err() != nil {
		return err
	}
	if recordErr := l.recordTickError(ctx, err.Error()); recordErr != nil {
		return fmt.Errorf("record tick error: %w", errors.Join(err, recordErr))
	}
	return err
}

func (l *Loop) absorb(ctx context.Context, in derive.Input, t *tick) error {
	byURL := ticketsByURL(in.Tickets)
	if err := l.recordRepoStates(ctx, t.obs); err != nil {
		return fmt.Errorf("record repo states: %w", err)
	}
	if err := l.tickCheckingWaits(ctx, in.Tickets); err != nil {
		return fmt.Errorf("tick checking waits: %w", err)
	}
	if err := l.restartWaitsOnNewHeads(ctx, in.Tickets, t); err != nil {
		return fmt.Errorf("restart checking waits: %w", err)
	}
	if err := l.reconcile.ApplyLaunches(ctx, l.clock.Now()); err != nil {
		return fmt.Errorf("apply launch intents: %w", err)
	}
	if err := l.applyCancelIntents(ctx, in); err != nil {
		return fmt.Errorf("cancel: %w", err)
	}
	if err := l.applyKillIntents(ctx, in, t); err != nil {
		return fmt.Errorf("kill: %w", err)
	}
	if err := l.applyTakeOverIntents(ctx, in, t); err != nil {
		return fmt.Errorf("take over: %w", err)
	}
	if err := l.applyHandBackIntents(ctx, in); err != nil {
		return fmt.Errorf("hand back: %w", err)
	}
	if err := l.interruptForFollowUps(in, t); err != nil {
		return fmt.Errorf("interrupt for follow-ups: %w", err)
	}
	if err := l.reconcileRuns(ctx, in, t, byURL); err != nil {
		return fmt.Errorf("reconcile runs: %w", err)
	}
	if err := l.reconcile.Absorb(ctx, reconcile.Absorption{Observation: option.Some(t.obs)}); err != nil {
		return fmt.Errorf("absorb observation: %w", err)
	}
	return nil
}

func (l *Loop) verbs(ctx context.Context, f reconcile.Frame, t *tick) error {
	t.input = f.Input
	snap := f.Snapshot.Skipping()
	byURL := ticketsByURL(f.Input.Tickets)
	if err := l.applyReRunIntents(ctx, snap, t, byURL); err != nil {
		return fmt.Errorf("re-run: %w", err)
	}
	if err := l.applyFollowUpIntents(ctx, snap, t, byURL); err != nil {
		return fmt.Errorf("follow-up: %w", err)
	}
	if err := l.feedRedCI(ctx, snap, t, byURL); err != nil {
		return fmt.Errorf("red CI: %w", err)
	}
	if err := l.applyConflicts(ctx, snap, t, byURL); err != nil {
		return fmt.Errorf("conflict: %w", err)
	}
	if err := l.applyAbortIntents(ctx, snap, t.obs); err != nil {
		return fmt.Errorf("abort: %w", err)
	}
	t.obs = withLive(t.obs, t.spawned)
	if err := l.retargetMerged(ctx, snap, t.obs); err != nil {
		return fmt.Errorf("retarget: %w", err)
	}
	if err := l.timed(&t.timing.Refresh, func() error { return l.applyRefreshIntents(ctx, snap, t.obs) }); err != nil {
		return fmt.Errorf("refresh: %w", err)
	}
	if err := l.applyAdoptHeadIntents(ctx, snap, t.obs); err != nil {
		return fmt.Errorf("adopt head: %w", err)
	}
	if err := l.applyRetryPushIntents(ctx, snap, t); err != nil {
		return fmt.Errorf("retry push: %w", err)
	}
	if err := l.applyRaiseIntents(ctx, snap, t); err != nil {
		return fmt.Errorf("raise: %w", err)
	}
	removeWorktrees := func() error { return l.applyRemoveWorktreeIntents(ctx, snap, t.obs) }
	if err := l.timed(&t.timing.Removal, removeWorktrees); err != nil {
		return fmt.Errorf("remove worktree: %w", err)
	}
	if err := l.queueAutoRemovals(ctx, snap); err != nil {
		return fmt.Errorf("auto removal: %w", err)
	}
	return nil
}

func (l *Loop) automatic(ctx context.Context, f reconcile.Frame, t *tick) error {
	t.input = f.Input
	byURL := ticketsByURL(f.Input.Tickets)
	snap := f.Snapshot
	pushable := snap.Skipping()
	if err := l.killOverdue(ctx, f, t); err != nil {
		return fmt.Errorf("kill overdue: %w", err)
	}
	if err := l.timed(&t.timing.Push, func() error { return l.pushPushable(ctx, pushable, t) }); err != nil {
		return fmt.Errorf("push: %w", err)
	}
	if err := l.applyDraftGate(ctx, pushable); err != nil {
		return fmt.Errorf("draft gate: %w", err)
	}
	if err := l.timed(&t.timing.Cut, func() error { return l.launchEligible(ctx, snap, t, byURL) }); err != nil {
		return fmt.Errorf("launch: %w", err)
	}
	if err := l.spawnVerifies(ctx, pushable, t, byURL); err != nil {
		return fmt.Errorf("verify: %w", err)
	}
	return nil
}

func (l *Loop) observeLocal(
	ctx context.Context, obs derive.Observation, spawned []derive.TicketURL,
) derive.Observation {
	local := make(map[derive.BranchRef]derive.SHA, len(obs.LocalTips))
	maps.Copy(local, obs.LocalTips)
	obs.LocalTips = local
	for key := range obs.Worktrees {
		tip, err := git.BranchTip(ctx, l.checkout(key.Repo), key.Branch)
		if err != nil {
			l.logger.Warn("reread local tip", "repo", key.Repo, "branch", key.Branch, "err", err)
			continue
		}
		obs.LocalTips[key] = derive.SHA(tip)
	}
	return withLive(obs, spawned)
}

func withLive(obs derive.Observation, urls []derive.TicketURL) derive.Observation {
	runs := make(map[derive.TicketURL]derive.RunObservation, len(obs.Runs))
	maps.Copy(runs, obs.Runs)
	obs.Runs = runs
	for _, url := range urls {
		obs.MarkAlive(url)
	}
	return obs
}

func (l *Loop) frame(ctx context.Context, t *tick) (reconcile.Frame, error) {
	f, err := l.reconcile.Frame(ctx, l.clock.Now(), t.obs, t.prev)
	if err != nil {
		return reconcile.Frame{}, fmt.Errorf("derive frame: %w", err)
	}
	return f, nil
}

func (l *Loop) publishFinal(ctx context.Context, t *tick) {
	f, err := l.frame(ctx, t)
	if err != nil {
		l.logger.Warn("publish final frame", "err", err)
		return
	}
	if err := l.board.Publish(ctx, f); err != nil {
		l.logger.Warn("publish final frame", "err", err)
	}
	l.nextDeadline = f.Snapshot.NextDeadline()
}

func (l *Loop) recordRepoStates(ctx context.Context, obs derive.Observation) error {
	tracked, err := l.repos.Repos(ctx)
	if err != nil {
		return fmt.Errorf("list repos: %w", err)
	}
	for _, repo := range tracked {
		current := derive.RepoStatus{
			Name: repo.Name, Phase: repo.Phase, RefusalKind: repo.RefusalKind, Refusal: repo.Refusal,
		}
		next := derive.NextRepoStatus(current, obs)
		source, read := obs.SettingsSources[repo.Name]
		if next == current && (!read || source == repo.SettingsSource) {
			continue
		}
		repo.Phase, repo.RefusalKind, repo.Refusal = next.Phase, next.RefusalKind, next.Refusal
		if read {
			repo.SettingsSource, repo.SettingsReadAt = source, l.clock.Now()
		}
		if err := l.repos.SetRepoState(ctx, repo); err != nil {
			return fmt.Errorf("set state of %s: %w", repo.Name, err)
		}
	}
	return nil
}

func (l *Loop) recordRepoProblems(ctx context.Context, snap derive.Snapshot) error {
	parts := snap.RepoProblems()
	if len(parts) == 0 {
		return nil
	}
	return l.recordTickError(ctx, strings.Join(parts, "; "))
}

func (l *Loop) Run(ctx context.Context) error {
	for {
		l.nextDeadline = time.Time{}
		if err := l.RunOnce(ctx); err != nil {
			l.logger.Error("tick", "err", err)
		}
		var wakeup <-chan time.Time
		if now := l.clock.Now(); l.nextDeadline.After(now) {
			wakeup = l.clock.After(l.nextDeadline.Sub(now))
		}
		select {
		case <-ctx.Done():
			return nil
		case <-l.clock.After(reconcile.TickPeriod):
		case <-l.nudgeCh:
		case <-wakeup:
		}
	}
}

func (l *Loop) Nudge() { l.Nudger().Nudge() }

func (l *Loop) restartWaitsOnNewHeads(ctx context.Context, tickets []derive.Ticket, t *tick) error {
	for _, tk := range tickets {
		ref := tk.Ref()
		if !t.obs.HeadDescends[ref] || t.obs.PRs[ref].HeadOid == t.prev.PRs[ref].HeadOid {
			continue
		}
		reset := reconcile.Absorption{ResetChecking: []derive.TicketURL{tk.URL}}
		if err := l.reconcile.Absorb(ctx, reset); err != nil {
			return fmt.Errorf("absorb checking reset: %w", err)
		}
	}
	return nil
}

func (l *Loop) tickCheckingWaits(ctx context.Context, tickets []derive.Ticket) error {
	urls := make([]derive.TicketURL, len(tickets))
	for i, t := range tickets {
		urls[i] = t.URL
	}
	if err := l.reconcile.Absorb(ctx, reconcile.Absorption{Checking: urls}); err != nil {
		return fmt.Errorf("absorb checking ticks: %w", err)
	}
	return nil
}

func ticketsByURL(tickets []derive.Ticket) map[derive.TicketURL]reconcile.Ticket {
	byURL := make(map[derive.TicketURL]reconcile.Ticket, len(tickets))
	for _, t := range tickets {
		blockedBy := make([]string, len(t.BlockedBy))
		for i, url := range t.BlockedBy {
			blockedBy[i] = string(url)
		}
		byURL[t.URL] = reconcile.Ticket{
			URL: string(t.URL), Repo: t.Repo, Branch: t.Branch, BlockedBy: blockedBy, Title: t.Title, Body: t.Body,
		}
	}
	return byURL
}

func pendingIntents(in derive.Input, verb derive.Verb) []derive.Intent {
	var out []derive.Intent
	for _, byTicket := range []map[derive.TicketURL][]derive.Intent{in.Intents, in.Held} {
		for _, intents := range byTicket {
			for _, i := range intents {
				if _, taken := in.Taken[i.Ticket]; i.Verb == verb && (!taken || verb == derive.VerbHandBack) {
					out = append(out, i)
				}
			}
		}
	}
	slices.SortFunc(out, func(a, b derive.Intent) int { return cmp.Compare(a.ID, b.ID) })
	return out
}

func eachEntry(snap derive.Snapshot, keep func(derive.Entry) bool, fn func(derive.Entry) error) error {
	for _, entry := range snap.Entries {
		if !keep(entry) {
			continue
		}
		if err := fn(entry); err != nil {
			return fmt.Errorf("%s/%s: %w", entry.Ticket.Repo, entry.Ticket.Branch, err)
		}
	}
	return nil
}
