package web

import (
	"fmt"
	"net/http"
)

func (s *Server) handleMemory(w http.ResponseWriter, r *http.Request) error {
	chart, err := s.view.MemoryChart(r.Context(), s.now(), r.URL.Query())
	if err != nil {
		return fmt.Errorf("load memory chart: %w", err)
	}
	return writeView(w, r, chart)
}
