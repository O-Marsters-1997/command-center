package web

import (
	"fmt"
	"io"
	"net/http"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/agentlog"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/handlers"
)

const maxStatuslineBytes = 1 << 20

func (s *Server) handleUsage(w http.ResponseWriter, r *http.Request) error {
	readings, err := agentlog.ParseStatusline(io.LimitReader(r.Body, maxStatuslineBytes), s.clock.Now())
	if err != nil {
		return handlers.Errorf(http.StatusBadRequest, "parse statusline: %v", err)
	}
	if len(readings) > 0 {
		if err := s.statusline.RecordStatusline(r.Context(), readings); err != nil {
			return fmt.Errorf("record usage readings: %w", err)
		}
		s.nudge()
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}
