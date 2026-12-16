package web

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/handlers"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/review"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/web/view"
)

func (s *Server) clientComment(r *http.Request) (string, reconcile.ReviewComment, bool, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return "", reconcile.ReviewComment{}, false, handlers.Errorf(http.StatusBadRequest,
			"comment id %q is not a number", r.PathValue("id"))
	}
	ticket, c, deleted, err := s.review.Get(r.Context(), id)
	if errors.Is(err, review.ErrNotFound) {
		return "", reconcile.ReviewComment{}, false, handlers.Errorf(http.StatusNotFound, "no comment %d", id)
	}
	if err != nil {
		return "", reconcile.ReviewComment{}, false, fmt.Errorf("read comment %d: %w", id, err)
	}
	return ticket, c, deleted, nil
}

func writeClientComment(w http.ResponseWriter, ticket string, c reconcile.ReviewComment, deleted bool) error {
	return writeJSON(w, view.ClientComment{
		ID: c.ID, Ticket: ticket, Tip: c.Tip, Path: c.Path, Line: c.Line, Side: c.Side, Body: c.Body, Deleted: deleted,
	})
}

func (s *Server) handleClientEditComment(w http.ResponseWriter, r *http.Request) error {
	ticket, c, deleted, err := s.clientComment(r)
	if err != nil {
		return err
	}
	body := strings.TrimSpace(r.FormValue("body"))
	if body == "" {
		return handlers.Errorf(http.StatusBadRequest, "comment body is empty")
	}
	if err := s.review.Edit(r.Context(), ticket, c.ID, body); err != nil {
		return fmt.Errorf("edit comment: %w", err)
	}
	c.Body = body
	return writeClientComment(w, ticket, c, deleted)
}

func (s *Server) setClientCommentDeleted(w http.ResponseWriter, r *http.Request, deleted bool) error {
	ticket, c, _, err := s.clientComment(r)
	if err != nil {
		return err
	}
	if err := s.review.SetDeleted(r.Context(), c.ID, deleted, s.clock.Now()); err != nil {
		return fmt.Errorf("set comment deleted: %w", err)
	}
	return writeClientComment(w, ticket, c, deleted)
}

func (s *Server) handleClientDeleteComment(w http.ResponseWriter, r *http.Request) error {
	return s.setClientCommentDeleted(w, r, true)
}

func (s *Server) handleClientRestoreComment(w http.ResponseWriter, r *http.Request) error {
	return s.setClientCommentDeleted(w, r, false)
}

func (s *Server) handleIntentUndo(w http.ResponseWriter, r *http.Request) error {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return handlers.Errorf(http.StatusBadRequest, "intent id must be a number: %q", r.PathValue("id"))
	}
	switch err := s.reconcile.WithdrawHeld(r.Context(), id, s.clock.Now()); {
	case errors.Is(err, reconcile.ErrIntentTooLate):
		return handlers.Errorf(http.StatusConflict, "too late to undo intent %d: it has already run", id)
	case err != nil:
		return fmt.Errorf("withdraw intent: %w", err)
	}
	s.nudge()
	return s.writeQueued(w, id)
}

func (s *Server) handleFeaturePreview(w http.ResponseWriter, r *http.Request) error {
	feature := r.URL.Query().Get("feature")
	if feature == "" {
		return handlers.Errorf(http.StatusBadRequest, "feature is required")
	}
	preview, err := s.view.FeaturePreview(feature, r.URL.Query().Get("workflow"))
	if err != nil {
		return fmt.Errorf("preview feature launch: %w", err)
	}
	return writeJSON(w, preview)
}
