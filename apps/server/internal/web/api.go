package web

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/handlers"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/web/view"
)

const apiPrefix = "/api"

func isAPI(r *http.Request) bool { return strings.HasPrefix(r.URL.Path, apiPrefix+"/") }

var (
	writeView = handlers.WriteView
	writeJSON = handlers.WriteJSON
)

func writeUnreachable(w http.ResponseWriter) error {
	body, err := handlers.EncodeJSON(view.UnreachableBanner())
	if err != nil {
		return fmt.Errorf("encode unreachable banner: %w", err)
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusServiceUnavailable)
	if _, err := w.Write(body); err != nil {
		return fmt.Errorf("write unreachable banner: %w", err)
	}
	return nil
}

func (s *Server) handleKeymap(w http.ResponseWriter, r *http.Request) error {
	return writeView(w, r, view.Keymap)
}
