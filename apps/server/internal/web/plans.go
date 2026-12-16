package web

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/handlers"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
)

type planRequest struct {
	Feature  string `json:"feature"`
	SpecRef  string `json:"spec_ref"`
	Spec     string `json:"spec"`
	Workflow string `json:"workflow,omitempty"`
}

type planStarted struct {
	ID      int64  `json:"id"`
	Feature string `json:"feature"`
	Version int    `json:"version"`
}

func (s *Server) handlePlanStart(w http.ResponseWriter, r *http.Request) error {
	var in planRequest
	if err := json.NewDecoder(io.LimitReader(r.Body, maxWorkflowBytes)).Decode(&in); err != nil {
		return handlers.Errorf(http.StatusBadRequest, "decode plan request: %v", err)
	}
	if strings.TrimSpace(in.Feature) == "" || strings.TrimSpace(in.Spec) == "" || in.SpecRef == "" {
		return handlers.Errorf(http.StatusBadRequest, "a plan needs a feature, a spec and its reference")
	}
	id, version, err := s.reconcile.StartPlan(r.Context(), in.Feature, in.SpecRef, in.Spec, in.Workflow, s.clock.Now())
	switch {
	case errors.Is(err, reconcile.ErrNoPlanner):
		return handlers.Errorf(http.StatusUnprocessableEntity, "%v", err)
	case errors.Is(err, reconcile.ErrUnknownWorkflow):
		return handlers.Errorf(http.StatusBadRequest, "%v", err)
	case err != nil:
		return fmt.Errorf("start plan for %s: %w", in.Feature, err)
	}
	return writeJSON(w, planStarted{ID: id, Feature: in.Feature, Version: version})
}

func (s *Server) handlePlanPage(w http.ResponseWriter, r *http.Request) error {
	page, err := s.view.PlanPage(r.Context(), r.PathValue("feature"))
	switch {
	case errors.Is(err, reconcile.ErrNoPlan):
		return handlers.Errorf(http.StatusNotFound, "no plan for feature %q", r.PathValue("feature"))
	case err != nil:
		return fmt.Errorf("load plan page: %w", err)
	}
	return writeView(w, r, page)
}

func (s *Server) planVerb(verb derive.Verb) func(http.ResponseWriter, *http.Request) error {
	return func(w http.ResponseWriter, r *http.Request) error {
		feature := r.PathValue("feature")
		note := strings.TrimSpace(r.PostForm.Get("note"))
		if verb == derive.VerbRequestPlanChanges && note == "" {
			return handlers.Errorf(http.StatusBadRequest, "a note is required to request changes")
		}
		if _, err := s.reconcile.LatestPlan(r.Context(), feature); errors.Is(err, reconcile.ErrNoPlan) {
			return handlers.Errorf(http.StatusNotFound, "no plan for feature %q", feature)
		} else if err != nil {
			return fmt.Errorf("load plan of %s: %w", feature, err)
		}
		id, err := s.reconcile.Queue(r.Context(), reconcile.VerbRequest{
			Ticket: feature, Verb: verb, Payload: note, At: s.clock.Now(),
		})
		if err != nil {
			return fmt.Errorf("queue %s intent: %w", verb, err)
		}
		s.nudge()
		if wantsJSON(r) {
			return s.writeQueued(w, id)
		}
		seeOther(w, r, returnPath(r.FormValue("return"), "/", "/"))
		return nil
	}
}
