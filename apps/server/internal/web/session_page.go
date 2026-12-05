package web

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/handlers"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/transcripts"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/web/view"
)

func (s *Server) handleSession(w http.ResponseWriter, r *http.Request) error {
	ref := sessionRef(r)
	query := r.URL.Query()
	raw := option.None[transcripts.RawFilter]()
	if query.Get("log") == "raw" {
		raw = option.Some(transcripts.RawFilter{Type: query.Get("kind"), Query: query.Get("q")})
	}
	page, err := s.view.Session(r.Context(), s.clock.Now(), ref, raw)
	if err != nil {
		return fmt.Errorf("load session: %w", err)
	}
	page.Review = query.Get("review") == "1"
	if query.Get("log") == "insights" {
		page.InsightsOn = true
		if page.Insights, err = s.view.SessionInsights(r.Context(), s.clock.Now(), ref); err != nil {
			return fmt.Errorf("load session insights: %w", err)
		}
	}
	return writeView(w, r, page)
}

func sessionRef(r *http.Request) view.SessionRef {
	run, _ := strconv.ParseInt(r.URL.Query().Get("run"), 10, 64)
	return view.SessionRef{
		Owner: r.PathValue("owner"), Name: r.PathValue("name"), N: r.PathValue("n"), Run: derive.RunID(run),
	}
}

type verbResult struct {
	UndoID int64 `json:"undo_id"`
}

func writeVerbResult(w http.ResponseWriter, undoID int64) error {
	body, err := handlers.EncodeJSON(verbResult{UndoID: undoID})
	if err != nil {
		return fmt.Errorf("encode verb result: %w", err)
	}
	w.Header().Set("Content-Type", "application/json")
	if _, err := w.Write(body); err != nil {
		return fmt.Errorf("write verb result: %w", err)
	}
	return nil
}
