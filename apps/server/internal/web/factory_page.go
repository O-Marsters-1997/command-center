package web

import (
	"context"
	"fmt"
	"net/http"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/web/view"
)

func (s *Server) pauseLaunch(ctx context.Context, _ noQuery) (view.PauseResult, error) {
	if err := s.reconcile.SetLaunchPause(ctx, true, s.clock.Now()); err != nil {
		return view.PauseResult{}, fmt.Errorf("pause launching: %w", err)
	}
	s.nudge()
	return view.PauseResult{Toast: "Launching paused. No ticket launches until you resume."}, nil
}

func (s *Server) resumeLaunch(ctx context.Context, _ noQuery) (view.PauseResult, error) {
	if err := s.reconcile.SetLaunchPause(ctx, false, s.clock.Now()); err != nil {
		return view.PauseResult{}, fmt.Errorf("resume launching: %w", err)
	}
	s.nudge()
	return view.PauseResult{Toast: "Launching resumed. The next ready ticket can launch."}, nil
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
