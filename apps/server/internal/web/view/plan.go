package view

import (
	"context"
	"fmt"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
)

type PlanPage struct {
	Feature  string           `json:"feature"`
	Version  int              `json:"version"`
	State    string           `json:"state"`
	SpecRef  string           `json:"spec_ref"`
	Planner  WorkflowRef      `json:"planner"`
	Graph    FeatureGraph     `json:"graph"`
	Tickets  []PlanTicketView `json:"tickets"`
	Refusal  string           `json:"refusal"`
	Versions []PlanVersionRef `json:"versions"`
	Timeline []TimelineEntry  `json:"timeline"`
	Verbs    []string         `json:"verbs"`
}

type PlanTicketView struct {
	Key       string   `json:"key"`
	Repo      string   `json:"repo"`
	Title     string   `json:"title"`
	Body      string   `json:"body"`
	BlockedBy []string `json:"blocked_by"`
}

type PlanVersionRef struct {
	Version int    `json:"version"`
	State   string `json:"state"`
}

type FeatureGraph struct {
	Nodes []string    `json:"nodes"`
	Edges [][2]string `json:"edges"`
}

func (r *Reader) PlanPage(ctx context.Context, feature string) (PlanPage, error) {
	plan, err := r.reconcile.LatestPlan(ctx, feature)
	if err != nil {
		return PlanPage{}, fmt.Errorf("load plan of %s: %w", feature, err)
	}
	versions, err := r.reconcile.PlanVersions(ctx, feature)
	if err != nil {
		return PlanPage{}, fmt.Errorf("load plan versions of %s: %w", feature, err)
	}
	runs, err := r.reconcile.PlanRunsOf(ctx, plan.ID)
	if err != nil {
		return PlanPage{}, fmt.Errorf("load plan runs of %s: %w", feature, err)
	}
	page := PlanPage{
		Feature: feature, Version: plan.Version, State: string(plan.State), SpecRef: plan.SpecRef,
		Planner: WorkflowRef{Name: plan.Workflow, Revision: plan.WorkflowRevision},
		Graph:   FeatureGraph{Nodes: []string{}, Edges: [][2]string{}}, Tickets: []PlanTicketView{},
		Refusal: plan.Refusal, Versions: make([]PlanVersionRef, len(versions)), Timeline: []TimelineEntry{},
		Verbs: []string{},
	}
	for i, v := range versions {
		page.Versions[i] = PlanVersionRef{Version: v.Version, State: string(v.State)}
	}
	for _, run := range runs {
		entry := TimelineEntry{RunID: run.ID, Step: string(run.Step), Verdict: run.Outcome}
		if !run.Started.IsZero() {
			entry.At = run.Started.UTC().Format(time.RFC3339)
		}
		page.Timeline = append(page.Timeline, entry)
	}
	if plan.File != nil {
		for _, t := range plan.File.Tickets {
			page.Graph.Nodes = append(page.Graph.Nodes, t.Key)
			for _, b := range t.BlockedBy {
				page.Graph.Edges = append(page.Graph.Edges, [2]string{b, t.Key})
			}
			page.Tickets = append(page.Tickets, PlanTicketView{
				Key: t.Key, Repo: t.Repo, Title: t.Title, Body: t.Body, BlockedBy: append([]string{}, t.BlockedBy...),
			})
		}
	}
	if plan.State == reconcile.PlanProposed {
		page.Verbs = []string{
			string(derive.VerbApprovePlan),
			string(derive.VerbRequestPlanChanges),
			string(derive.VerbDiscardPlan),
		}
	}
	return page, nil
}
