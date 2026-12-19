package view

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/repos"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/usage"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/spend"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/viewkit"
)

type frame struct {
	now      time.Time
	params   Params
	tickets  []reconcile.Ticket
	in       derive.Input
	snap     derive.Snapshot
	settled  []reconcile.SettledTicket
	repos    []repos.Repo
	projects map[string]viewkit.ProjectMark
	rows     []Row
	lastErr  option.Option[reconcile.TickError]
	spent    usage.Spend
	week     spend.Factor

	spendLimit5h int
	chrome       Chrome
	scopes       []ScopeChoice
	history      []derive.IntentRecord

	project     repos.Project
	projectList []repos.Project
}

func (r *Reader) loadFrame(ctx context.Context, now time.Time, p Params) (frame, error) {
	f := frame{now: now}
	latest, err := r.published()
	if err != nil {
		return frame{}, err
	}
	f.in, f.snap, f.settled = latest.Input, latest.Snapshot, latest.Settled
	if f.tickets, err = r.reconcile.Tickets(ctx); err != nil {
		return frame{}, fmt.Errorf("load tickets: %w", err)
	}
	if f.repos, err = r.repos.Repos(ctx); err != nil {
		return frame{}, fmt.Errorf("load repos: %w", err)
	}
	projects, err := r.repos.Projects(ctx)
	if err != nil {
		return frame{}, fmt.Errorf("load projects: %w", err)
	}
	f.projectList = projects
	if f.lastErr, err = r.reconcile.LastError(ctx); err != nil {
		return frame{}, fmt.Errorf("load last error: %w", err)
	}
	if f.spent, err = r.usage.Spend(ctx, now); err != nil {
		return frame{}, fmt.Errorf("load usage spend: %w", err)
	}
	owner, err := r.reconcile.OwnerSettings(ctx)
	if err != nil {
		return frame{}, fmt.Errorf("load owner settings: %w", err)
	}
	f.spendLimit5h = owner.SpendLimit5h.UnwrapOr(r.spendLimit5h)
	f.week = spend.FactorFor(spend.SevenDay, f.spent.Fits[spend.SevenDay], owner.Plan)
	p, f.project = p.Scoped(f.repos, projects, f.tickets)
	f.params = p
	f.projects = projectMarks(f.repos)
	f.rows = deriveRows(f.tickets, f.in, f.snap, f.projects)
	activities, err := r.reconcile.Activities(ctx)
	if err != nil {
		return frame{}, fmt.Errorf("load activities: %w", err)
	}
	applyActivities(f.rows, activities, now)
	history, err := r.reconcile.IntentHistory(ctx, now.Add(-trayHistory))
	if err != nil {
		return frame{}, fmt.Errorf("load intent history: %w", err)
	}
	f.history = history
	f.chrome = r.buildChrome(f)
	f.chrome.Tray = buildTray(history, f.in.Runs, now)
	f.chrome.ProjectScope = f.project.Name
	f.scopes = scopeChoices(ScopeList(projects, f.repos), f.project.Name, p.Repo, f.rows)
	f.chrome.RefusedRepos = refusedRepos(f.repos)
	counts := railCounts(scopeRailRows(f.rows, RailParams{
		Project: f.project.Name, Repo: p.Repo, ProjectRepos: f.project.Repos,
	}))
	f.chrome.Running = counts[RailRunning]
	f.chrome.OpenTickets = openCount(rowsIn(scopeGroups(f.rows, p, f.project)))
	f.chrome.badge(keyHome, strconv.Itoa(counts[RailNeedsYou]), false)
	f.chrome.badge(keyFactory, fmt.Sprintf("%d queued", counts[RailQueued]), false)
	f.chrome.badge(keyTickets, strconv.Itoa(f.chrome.OpenTickets), false)
	if n := len(f.chrome.RefusedRepos); n > 0 {
		f.chrome.badge(keyRepos, fmt.Sprintf("%d refused", n), true)
	}
	return f, nil
}
