package web

import (
	"context"
	"fmt"
	"net/http"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/web/view"
)

const launchPauseSubject = "launch"

func (s *Server) launchVerb(verb derive.Verb, toast string) func(context.Context, noQuery) (view.PauseResult, error) {
	return func(ctx context.Context, _ noQuery) (view.PauseResult, error) {
		if _, err := s.reconcile.Queue(ctx, reconcile.VerbRequest{
			Ticket: launchPauseSubject, Verb: verb, At: s.clock.Now(),
		}); err != nil {
			return view.PauseResult{}, fmt.Errorf("queue %s: %w", verb, err)
		}
		s.nudge()
		return view.PauseResult{Toast: toast}, nil
	}
}

func (s *Server) handleFactory(w http.ResponseWriter, r *http.Request) error {
	q := r.URL.Query()
	params := view.FactoryParams{
		Params:     view.ParseParams(q),
		BlockedAll: q.Get("blocked") == "all",
		Tab:        view.FactoryTab(q.Get("tab")),
		By:         view.LaneBy(q.Get("by")),
		Closed:     q["closed"],
	}
	page, err := s.view.Factory(r.Context(), s.now(), params)
	if err != nil {
		return fmt.Errorf("load factory: %w", err)
	}
	return writeView(w, r, page)
}
