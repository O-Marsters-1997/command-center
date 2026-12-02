package view

import (
	"context"
	"fmt"
	"time"

	"github.com/O-Marsters-1997/command-center/internal/config"
	"github.com/O-Marsters-1997/command-center/internal/plan"
	"github.com/O-Marsters-1997/command-center/internal/plan/agentlog"
	"github.com/O-Marsters-1997/command-center/internal/plan/option"
	"github.com/O-Marsters-1997/command-center/internal/store"
	"github.com/O-Marsters-1997/command-center/internal/viewkit"
)

type frame struct {
	now      time.Time
	params   Params
	tickets  []store.Ticket
	in       plan.Input
	snap     plan.Snapshot
	repos    []store.Repo
	projects map[string]viewkit.ProjectMark
	rows     []Row
	lastErr  option.Option[store.TickError]
	gauges   map[agentlog.Window]store.Gauge
	chrome   Chrome

	project     store.Project
	projectList []store.Project
	split       map[agentlog.Window]windowSplit
}

func (r *Reader) loadFrame(ctx context.Context, now time.Time, p Params) (frame, error) {
	f := frame{now: now}
	var err error
	if f.tickets, err = r.store.Tickets(ctx); err != nil {
		return frame{}, fmt.Errorf("load tickets: %w", err)
	}
	if f.in, err = r.store.PlanInput(ctx); err != nil {
		return frame{}, fmt.Errorf("load plan input: %w", err)
	}
	if f.repos, err = r.store.Repos(ctx); err != nil {
		return frame{}, fmt.Errorf("load repos: %w", err)
	}
	projects, err := r.store.Projects(ctx)
	if err != nil {
		return frame{}, fmt.Errorf("load projects: %w", err)
	}
	f.projectList = projects
	if f.lastErr, err = r.store.LastError(ctx); err != nil {
		return frame{}, fmt.Errorf("load last error: %w", err)
	}
	if f.gauges, err = r.store.LatestReadings(ctx); err != nil {
		return frame{}, fmt.Errorf("load latest readings: %w", err)
	}
	if f.split, err = r.gaugeSplit(ctx, now); err != nil {
		return frame{}, fmt.Errorf("gauge split: %w", err)
	}
	p, f.project = p.Scoped(f.repos, projects, f.tickets)
	f.params = p
	f.in.Now = now
	f.snap = plan.Daemon{Workflows: config.Workflows()}.Derive(f.in)
	f.projects = projectMarks(f.repos)
	f.rows = deriveRows(f.tickets, f.in, f.snap, f.projects)
	activities, err := r.store.Activities(ctx)
	if err != nil {
		return frame{}, fmt.Errorf("load activities: %w", err)
	}
	applyActivities(f.rows, activities, now)
	history, err := r.store.IntentHistory(ctx, now.Add(-trayHistory))
	if err != nil {
		return frame{}, fmt.Errorf("load intent history: %w", err)
	}
	f.chrome = r.buildChrome(f)
	f.chrome.Tray = buildTray(history, f.in.Runs, now)
	f.chrome.scopeToProject(f.project)
	f.chrome.ScopeMenu = scopeChoices(ScopeList(projects, f.repos), f.project.Name, p.Repo)
	f.chrome.RefusedRepos = refusedRepos(f.repos)
	rows := scopeRailRows(f.rows, RailParams{
		Project: f.project.Name, Repo: p.Repo, ProjectRepos: f.project.Repos,
	})
	for _, row := range rows {
		if row.Glyph == plan.GlyphRunning {
			f.chrome.Running++
		}
	}
	f.chrome.OpenTickets = openCount(rowsIn(scopeGroups(f.rows, p, f.project)))
	f.chrome.badge(keyTickets, fmt.Sprint(f.chrome.OpenTickets), false)
	if n := len(f.chrome.RefusedRepos); n > 0 {
		f.chrome.badge(keyRepos, fmt.Sprintf("%d refused", n), true)
	}
	return f, nil
}
