package web

import (
	"cmp"
	"context"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/handlers"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
)

func previewedFactories(fields []string) (map[string]reconcile.WorkflowRef, error) {
	out := make(map[string]reconcile.WorkflowRef, len(fields))
	for _, field := range fields {
		parts := strings.Fields(field)
		if len(parts) != 3 {
			return nil, handlers.Errorf(http.StatusBadRequest,
				"malformed factory field %q, want \"<ticket> <workflow> <revision>\"", field)
		}
		revision, err := strconv.Atoi(parts[2])
		if err != nil {
			return nil, handlers.Errorf(http.StatusBadRequest, "malformed factory revision in %q", field)
		}
		out[parts[0]] = reconcile.WorkflowRef{Name: parts[1], Revision: revision}
	}
	return out, nil
}

func stepChoices(
	fields []string, revisions map[reconcile.WorkflowRef]reconcile.Workflow,
) (map[reconcile.WorkflowRef][]reconcile.StepChoice, error) {
	type key struct{ workflow, step string }
	submitted := make(map[key][2]string, len(fields))
	for _, field := range fields {
		parts := strings.SplitN(field, " ", 4)
		if len(parts) != 4 {
			return nil, handlers.Errorf(http.StatusBadRequest,
				"malformed choice field %q, want \"<workflow> <model> <effort> <step>\"", field)
		}
		submitted[key{parts[0], parts[3]}] = [2]string{parts[1], parts[2]}
	}
	out := make(map[reconcile.WorkflowRef][]reconcile.StepChoice, len(revisions))
	for ref, w := range revisions {
		for _, step := range w.Steps {
			raw, ok := submitted[key{ref.Name, string(step.Name)}]
			if !ok || step.Command != reconcile.CommandNone {
				continue
			}
			model, effort := cmp.Or(step.Model, raw[0]), string(step.Effort.UnwrapOr(reconcile.Effort(raw[1])))
			if step.Model == "" && !slices.Contains(config.AgentModels(), model) {
				return nil, handlers.Errorf(http.StatusBadRequest, "unknown model %q", model)
			}
			parsed, err := reconcile.ParseEffort(effort)
			if err != nil {
				return nil, handlers.Errorf(http.StatusBadRequest, "%w", err)
			}
			out[ref] = append(out[ref], reconcile.StepChoice{
				Step:   step.Name,
				Choice: reconcile.AgentChoice{Model: model, Effort: option.Some(parsed)},
			})
		}
	}
	return out, nil
}

func (s *Server) confirmedWorkflows(
	ctx context.Context, r *http.Request, requested []string,
) (map[string]reconcile.WorkflowRef, error) {
	previewed, err := previewedFactories(r.Form["factory"])
	if err != nil {
		return nil, err
	}
	heads, err := s.reconcile.CurrentWorkflows(ctx)
	if err != nil {
		return nil, fmt.Errorf("list workflows: %w", err)
	}
	refs := make(map[string]reconcile.WorkflowRef, len(requested))
	if override := r.FormValue("workflow"); override != "" {
		i := slices.IndexFunc(heads, func(ref reconcile.WorkflowRef) bool { return ref.Name == override })
		if i < 0 {
			return nil, handlers.Errorf(http.StatusBadRequest, "unknown workflow %q", override)
		}
		for _, u := range requested {
			refs[u] = heads[i]
		}
	} else {
		resolved, err := s.view.ResolveTickets(ctx, requested)
		if err != nil {
			return nil, fmt.Errorf("resolve workflows: %w", err)
		}
		for u, res := range resolved {
			if want, ok := previewed[u]; ok && want != res.Workflow {
				return nil, handlers.Errorf(http.StatusConflict,
					"ticket %s was previewed on %s r%d and now resolves to %s r%d",
					u, want.Name, want.Revision, res.Workflow.Name, res.Workflow.Revision)
			}
			refs[u] = res.Workflow
		}
	}
	for _, ref := range refs {
		if ref.Name != config.DefaultWorkflow && len(s.agentCmd) > 0 && !slices.Contains(s.agentCmd, "{tools}") {
			return nil, handlers.Errorf(http.StatusBadRequest, "workflow %q needs an agent_command with {tools}", ref.Name)
		}
	}
	return refs, nil
}
