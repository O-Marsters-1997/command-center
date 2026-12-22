package view

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/workflow"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/factory"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/viewkit"
)

type Candidate struct {
	URL             string      `json:"url"`
	Ref             string      `json:"ref"`
	Title           string      `json:"title"`
	Repo            string      `json:"repo"`
	Feature         string      `json:"feature"`
	Label           string      `json:"label"`
	Launchable      bool        `json:"launchable"`
	Reason          string      `json:"reason"`
	Base            string      `json:"base"`
	BaseVerdict     string      `json:"base_verdict"`
	PromptHash      string      `json:"prompt_hash"`
	Meta            string      `json:"meta"`
	BlockedBy       []string    `json:"blocked_by"`
	InitiallyTicked bool        `json:"initially_ticked"`
	LaunchBlockers  []string    `json:"launch_blockers"`
	Dependents      []string    `json:"dependents"`
	Prompt          string      `json:"-"`
	Workflow        WorkflowRef `json:"workflow"`
}

type LaunchSection struct {
	Label string `json:"label"`
	Title string `json:"title"`
	Hint  string `json:"hint"`
}

type LaunchModal struct {
	Feature      string              `json:"feature"`
	Title        string              `json:"title"`
	Sections     []LaunchSection     `json:"sections"`
	FlightTitle  string              `json:"flight_title"`
	Project      viewkit.ProjectMark `json:"project"`
	FeatureQuery string              `json:"feature_query"`
	TicketQuery  string              `json:"ticket_query"`
	Pending      bool                `json:"pending"`
	Refused      string              `json:"refused"`
	Launchable   bool                `json:"launchable"`
	Empty        bool                `json:"empty"`
	Models       []Choice            `json:"models"`
	DefaultModel string              `json:"default_model"`
	Efforts      []Choice            `json:"efforts"`
	Workflows    []string            `json:"workflows"`
	Workflow     string              `json:"workflow"`
	Launches     []LaunchWorkflow    `json:"launches"`
	Candidates   []Candidate         `json:"candidates"`
}

type WorkflowRef struct {
	Name     string `json:"name"`
	Revision int    `json:"revision"`
	BoundBy  string `json:"bound_by"`
}

type LaunchStep struct {
	Step        string `json:"step"`
	Model       string `json:"model"`
	Effort      string `json:"effort"`
	ModelFixed  bool   `json:"model_fixed"`
	EffortFixed bool   `json:"effort_fixed"`
}

type LaunchWorkflow struct {
	WorkflowRef `tstype:",extends"`
	Steps       []LaunchStep `json:"steps"`
}

func (r *Reader) launchWorkflows(ctx context.Context, refs []WorkflowRef) ([]LaunchWorkflow, error) {
	keys := make([]workflow.Ref, len(refs))
	for i, ref := range refs {
		keys[i] = workflow.Ref{Name: ref.Name, Revision: ref.Revision}
	}
	byRef, err := r.reconcile.WorkflowRevisions(ctx, keys)
	if err != nil {
		return nil, fmt.Errorf("load launch workflows: %w", err)
	}
	out := make([]LaunchWorkflow, len(refs))
	for i, ref := range refs {
		out[i] = LaunchWorkflow{WorkflowRef: ref, Steps: launchSteps(byRef[keys[i]])}
	}
	return out, nil
}

func (r *Reader) NamedLaunchWorkflows(ctx context.Context, name string) ([]LaunchWorkflow, error) {
	heads, err := r.reconcile.CurrentWorkflows(ctx)
	if err != nil {
		return nil, fmt.Errorf("list workflows: %w", err)
	}
	i := slices.IndexFunc(heads, func(h reconcile.WorkflowRef) bool { return h.Name == name })
	if i < 0 {
		return nil, fmt.Errorf("%w: unknown workflow %q", ErrInvalidInput, name)
	}
	return r.launchWorkflows(ctx, []WorkflowRef{{Name: name, Revision: heads[i].Revision}})
}

func launchSteps(w workflow.Workflow) []LaunchStep {
	out := []LaunchStep{}
	for _, s := range w.Steps {
		if s.Command != workflow.CommandNone {
			continue
		}
		out = append(out, LaunchStep{
			Step:        string(s.Name),
			Model:       cmp.Or(s.Model, config.AgentModel),
			Effort:      string(s.Effort.UnwrapOr(workflow.EffortMedium)),
			ModelFixed:  s.Model != "",
			EffortFixed: s.Effort.IsSome(),
		})
	}
	return out
}

func (r *Reader) newModal(ctx context.Context) (LaunchModal, WorkflowRef, error) {
	heads, err := r.reconcile.CurrentWorkflows(ctx)
	if err != nil {
		return LaunchModal{}, WorkflowRef{}, fmt.Errorf("list workflows: %w", err)
	}
	var def WorkflowRef
	for _, h := range heads {
		if h.Name == config.DefaultWorkflow {
			def = WorkflowRef{Name: h.Name, Revision: h.Revision, BoundBy: string(factory.LevelDefault)}
		}
	}
	return newLaunchModal(heads), def, nil
}

func (r *Reader) ResolveTickets(ctx context.Context, urls []string) (map[string]factory.Resolution, error) {
	tickets, err := r.reconcile.Tickets(ctx)
	if err != nil {
		return nil, fmt.Errorf("load tickets: %w", err)
	}
	tracked, err := r.repos.Repos(ctx)
	if err != nil {
		return nil, fmt.Errorf("load repos: %w", err)
	}
	marks := projectMarks(tracked)
	byURL := make(map[string]reconcile.Ticket, len(tickets))
	for _, t := range tickets {
		byURL[t.URL] = t
	}
	subjects := make([]factory.Subject, len(urls))
	for i, u := range urls {
		t, ok := byURL[u]
		if !ok {
			return nil, fmt.Errorf("%w %q", derive.ErrUnknownTicket, u)
		}
		subjects[i] = subjectOf(t.Feature, t.Repo, marks)
	}
	resolved, err := r.factory.Resolve(ctx, subjects)
	if err != nil {
		return nil, fmt.Errorf("resolve workflows: %w", err)
	}
	out := make(map[string]factory.Resolution, len(urls))
	for i, u := range urls {
		out[u] = resolved[i]
	}
	return out, nil
}

func subjectOf(feature, repo string, marks map[string]viewkit.ProjectMark) factory.Subject {
	return factory.Subject{Feature: feature, Project: marks[repo].Name, Repo: repo}
}

func launchesOf(candidates []Candidate) []WorkflowRef {
	out := []WorkflowRef{}
	for _, c := range candidates {
		if c.Label != derive.Now.String() && c.Label != derive.OnUnlock.String() {
			continue
		}
		if !slices.Contains(out, c.Workflow) {
			out = append(out, c.Workflow)
		}
	}
	return out
}

func (r *Reader) pinned(
	ctx context.Context,
	candidates []Candidate,
	marks map[string]viewkit.ProjectMark,
	def WorkflowRef,
) ([]Candidate, error) {
	for i := range candidates {
		candidates[i].Workflow = def
	}
	if len(candidates) == 0 {
		return candidates, nil
	}
	subjects := make([]factory.Subject, len(candidates))
	for i, c := range candidates {
		subjects[i] = subjectOf(c.Feature, c.Repo, marks)
	}
	resolved, err := r.factory.Resolve(ctx, subjects)
	if err != nil {
		return nil, fmt.Errorf("resolve workflows: %w", err)
	}
	for i, res := range resolved {
		candidates[i].Workflow = WorkflowRef{
			Name:     res.Workflow.Name,
			Revision: res.Workflow.Revision,
			BoundBy:  string(res.Level),
		}
	}
	return candidates, nil
}

func newLaunchModal(heads []reconcile.WorkflowRef) LaunchModal {
	names := make([]string, len(heads))
	for i, h := range heads {
		names[i] = h.Name
	}
	return LaunchModal{
		Sections: []LaunchSection{
			{Label: derive.Now.String(), Title: "Launch now", Hint: "No blockers. Each starts in a fresh worktree."},
			{Label: derive.OnUnlock.String(), Title: "Arm for later", Hint: "Each launches the moment its blockers merge."},
		},
		FlightTitle:  "Already in flight or armed",
		Models:       modelChoices(config.AgentModels()),
		DefaultModel: config.AgentModel,
		Efforts:      effortChoices()[1:],
		Workflows:    names,
		Launches:     []LaunchWorkflow{},
		Workflow:     config.DefaultWorkflow,
	}
}

type LaunchPicker struct {
	Features []viewkit.LaunchFeature `json:"features"`
}

func (r *Reader) LaunchPicker(ctx context.Context, now time.Time) (LaunchPicker, error) {
	f, err := r.loadFrame(ctx, now, Params{})
	if err != nil {
		return LaunchPicker{}, fmt.Errorf("load frame: %w", err)
	}
	features, err := launchFeatures(f)
	if err != nil {
		return LaunchPicker{}, err
	}
	return LaunchPicker{Features: features}, nil
}

func launchFeatures(f frame) ([]viewkit.LaunchFeature, error) {
	in := candidateInputs{tickets: f.tickets, snap: f.snap, marks: f.projects}
	byFeature := map[string][]string{}
	for _, t := range in.tickets {
		if t.Feature != "" {
			byFeature[t.Feature] = append(byFeature[t.Feature], t.URL)
		}
	}
	features := []viewkit.LaunchFeature{}
	for feature, urls := range byFeature {
		candidates, err := previewCandidates(urls, in, unbound)
		if err != nil {
			return nil, fmt.Errorf("preview launch of feature %s: %w", feature, err)
		}
		row := viewkit.LaunchFeature{
			Name: feature, Title: strings.TrimPrefix(feature, "project:"), Project: in.featureMark(feature),
			Path: FeatureLaunchPath(feature), Tickets: len(candidates), Waves: len(derive.Waves(feature, f.snap)),
		}
		for _, c := range candidates {
			switch c.Label {
			case derive.Now.String():
				row.Now++
			case derive.OnUnlock.String():
				row.OnUnlock++
			}
		}
		row.Meta = fmt.Sprintf("%d tickets · %d ready now · %d waves", row.Tickets, row.Now, row.Waves)
		if row.Now+row.OnUnlock > 0 {
			features = append(features, row)
		}
	}
	slices.SortFunc(features, func(a, b viewkit.LaunchFeature) int { return cmp.Compare(a.Name, b.Name) })
	return features, nil
}

func (m LaunchModal) Path() string {
	if m.Feature != "" {
		return FeatureLaunchPath(m.Feature)
	}
	return "/launch?" + m.TicketQuery
}

type candidateInputs struct {
	tickets []reconcile.Ticket
	snap    derive.Snapshot
	marks   map[string]viewkit.ProjectMark
}

func (in candidateInputs) featureMark(feature string) viewkit.ProjectMark {
	for _, t := range in.tickets {
		if mark, ok := in.marks[t.Repo]; ok && t.Feature == feature {
			return mark
		}
	}
	return viewkit.ProjectMark{}
}

func (r *Reader) loadCandidateInputs(ctx context.Context, now time.Time) (candidateInputs, error) {
	tickets, err := r.reconcile.Tickets(ctx)
	if err != nil {
		return candidateInputs{}, fmt.Errorf("load tickets: %w", err)
	}
	snap, err := r.Snapshot()
	if err != nil {
		return candidateInputs{}, fmt.Errorf("load snapshot: %w", err)
	}
	tracked, err := r.repos.Repos(ctx)
	if err != nil {
		return candidateInputs{}, fmt.Errorf("load repos: %w", err)
	}
	return candidateInputs{tickets: tickets, snap: snap, marks: projectMarks(tracked)}, nil
}

func (r *Reader) Candidates(ctx context.Context, now time.Time, q url.Values) ([]Candidate, error) {
	in, err := r.loadCandidateInputs(ctx, now)
	if err != nil {
		return nil, fmt.Errorf("load candidate inputs: %w", err)
	}
	requested, err := candidateSelection(q, in.tickets)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidInput, err)
	}
	bind, err := r.binder(ctx, requested)
	if err != nil {
		return nil, fmt.Errorf("bind candidates: %w", err)
	}
	candidates, err := previewCandidates(requested, in, bind)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidInput, err)
	}
	return candidates, nil
}

type rowBinder func(derive.PreviewRow) (derive.PreviewRow, error)

func unbound(row derive.PreviewRow) (derive.PreviewRow, error) { return row, nil }

func (r *Reader) binder(ctx context.Context, urls []string) (rowBinder, error) {
	resolved, err := r.ResolveTickets(ctx, urls)
	if err != nil {
		return nil, fmt.Errorf("resolve workflows: %w", err)
	}
	refs := make([]workflow.Ref, 0, len(resolved))
	for _, res := range resolved {
		refs = append(refs, res.Workflow)
	}
	byRef, err := r.reconcile.WorkflowRevisions(ctx, refs)
	if err != nil {
		return nil, fmt.Errorf("load workflows: %w", err)
	}
	return func(row derive.PreviewRow) (derive.PreviewRow, error) {
		return row.Bind(byRef[resolved[string(row.Ticket.URL)].Workflow], "")
	}, nil
}

func previewCandidates(requested []string, in candidateInputs, bind rowBinder) ([]Candidate, error) {
	rows, err := in.snap.Preview(derive.TicketURLs(requested))
	if err != nil {
		return nil, fmt.Errorf("preview: %w", err)
	}
	for i := range rows {
		if rows[i], err = bind(rows[i]); err != nil {
			return nil, fmt.Errorf("bind %s: %w", rows[i].Ticket.URL, err)
		}
	}
	stored := make(map[string]reconcile.Ticket, len(in.tickets))
	for _, t := range in.tickets {
		stored[t.URL] = t
	}
	candidates := make([]Candidate, 0, len(rows))
	picks := make([]derive.LaunchPick, len(rows))
	for i, row := range rows {
		picks[i] = derive.LaunchPick{
			URL:       row.Ticket.URL,
			BlockedBy: derive.TicketURLs(stored[string(row.Ticket.URL)].BlockedBy),
			Refused:   row.Label.Refused(),
		}
	}
	selection := derive.LaunchSelection(picks)
	for _, row := range rows {
		sel := selection[row.Ticket.URL]
		t := stored[string(row.Ticket.URL)]
		candidates = append(candidates, Candidate{
			URL: t.URL, Ref: ticketRef(t.URL), Title: t.Title, Repo: t.Repo, Feature: t.Feature,
			Label: row.Label.String(), Launchable: !row.Label.Refused(), Reason: string(row.Reason),
			Base:        "origin/" + row.Base,
			BaseVerdict: runVerdictLabel(row.BaseRun),
			PromptHash:  row.PromptHash, BlockedBy: t.BlockedBy, Prompt: row.Prompt,
			Meta:            candidateMeta(row.Label, t),
			InitiallyTicked: sel.InitiallyTicked,
			LaunchBlockers:  urlStrings(sel.Blockers),
			Dependents:      urlStrings(sel.Dependents),
		})
	}
	return candidates, nil
}

func candidateMeta(label derive.PreviewLabel, t reconcile.Ticket) string {
	if label != derive.OnUnlock || len(t.BlockedBy) == 0 {
		return t.Repo
	}
	refs := make([]string, len(t.BlockedBy))
	for i, url := range t.BlockedBy {
		refs[i] = ticketRef(url)
	}
	return "Waits on " + strings.Join(refs, ", ")
}

func candidateSelection(q url.Values, tickets []reconcile.Ticket) ([]string, error) {
	if feature := q.Get("feature"); feature != "" {
		var selected []string
		for _, t := range tickets {
			if t.Feature == feature {
				selected = append(selected, t.URL)
			}
		}
		return selected, nil
	}
	requested := q["ticket"]
	if len(requested) == 0 {
		return nil, errors.New("either ?feature= or at least one ?ticket= is required")
	}
	return requested, nil
}

func (r *Reader) FeatureModal(ctx context.Context, now time.Time, feature string) (LaunchModal, error) {
	modal, ref, err := r.newModal(ctx)
	if err != nil {
		return LaunchModal{}, err
	}
	modal.Feature, modal.FeatureQuery = feature, url.QueryEscape(feature)

	intents, err := r.reconcile.PendingIntents(ctx, derive.VerbImport)
	if err != nil {
		return LaunchModal{}, fmt.Errorf("load pending verb intents: %w", err)
	}
	for _, intent := range intents {
		if string(intent.Ticket) == feature {
			modal.Pending = true
			return modal, nil
		}
	}

	in, err := r.loadCandidateInputs(ctx, now)
	if err != nil {
		return LaunchModal{}, fmt.Errorf("load candidate inputs: %w", err)
	}
	modal.Project = in.featureMark(feature)
	modal.Title = strings.TrimPrefix(feature, "project:")
	requested, err := candidateSelection(url.Values{"feature": {feature}}, in.tickets)
	if err != nil {
		return LaunchModal{}, fmt.Errorf("load candidate selection: %w", err)
	}
	bind, err := r.binder(ctx, requested)
	if err != nil {
		return LaunchModal{}, err
	}
	candidates, err := previewCandidates(requested, in, bind)
	if err != nil {
		return LaunchModal{}, fmt.Errorf("preview candidates: %w", err)
	}
	if modal.Candidates, err = r.pinned(ctx, candidates, in.marks, ref); err != nil {
		return LaunchModal{}, err
	}
	if modal.Launches, err = r.launchWorkflows(ctx, launchesOf(modal.Candidates)); err != nil {
		return LaunchModal{}, err
	}

	if len(candidates) == 0 {
		lastErr, failed, err := r.reconcile.LastImportError(ctx)
		if err != nil {
			return LaunchModal{}, fmt.Errorf("load last import error: %w", err)
		}
		if failed && lastErr.Feature == feature {
			modal.Refused = lastErr.Message
		} else {
			modal.Empty = true
		}
	}
	modal.Launchable = canLaunch(modal)
	return modal, nil
}

func canLaunch(m LaunchModal) bool {
	launchable := func(c Candidate) bool { return c.Launchable }
	return !m.Pending && m.Refused == "" && slices.ContainsFunc(m.Candidates, launchable)
}

func (r *Reader) TicketModal(ctx context.Context, now time.Time, requested []string) (LaunchModal, error) {
	in, err := r.loadCandidateInputs(ctx, now)
	if err != nil {
		return LaunchModal{}, fmt.Errorf("load candidate inputs: %w", err)
	}
	bind, err := r.binder(ctx, requested)
	if err != nil {
		return LaunchModal{}, err
	}
	candidates, err := previewCandidates(requested, in, bind)
	if err != nil {
		return LaunchModal{}, fmt.Errorf("preview candidates: %w", err)
	}
	modal, ref, err := r.newModal(ctx)
	if err != nil {
		return LaunchModal{}, err
	}
	if modal.Candidates, err = r.pinned(ctx, candidates, in.marks, ref); err != nil {
		return LaunchModal{}, err
	}
	if modal.Launches, err = r.launchWorkflows(ctx, launchesOf(modal.Candidates)); err != nil {
		return LaunchModal{}, err
	}
	modal.TicketQuery = candidateQuery(requested)
	modal.Launchable = canLaunch(modal)
	return modal, nil
}

func candidateQuery(requested []string) string {
	q := make(url.Values, len(requested))
	for _, ticketURL := range requested {
		q.Add("ticket", ticketURL)
	}
	return q.Encode()
}
