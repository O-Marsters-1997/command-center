package web

import (
	"cmp"
	"context"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/handlers"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/web/view"
)

func commentTarget(r *http.Request) (view.DiffLine, error) {
	target := view.DiffLine{Path: r.FormValue("path"), Side: derive.Side(r.FormValue("side"))}
	target.Line, _ = strconv.Atoi(r.FormValue("line"))
	if target.Path == "" || target.Line < 1 || (target.Side != derive.SideOld && target.Side != derive.SideNew) {
		return view.DiffLine{}, handlers.Errorf(http.StatusBadRequest,
			"comment target %q %q %q is not a diff line", target.Path, target.Side, r.FormValue("line"))
	}
	return target, nil
}

func (s *Server) handleAddComment(w http.ResponseWriter, r *http.Request) error {
	target, err := commentTarget(r)
	if err != nil {
		return err
	}
	body := strings.TrimSpace(r.FormValue("body"))
	if body == "" {
		return handlers.Errorf(http.StatusBadRequest, "comment body is empty")
	}
	now := s.clock.Now()
	anchor, err := s.view.CommentAnchor(r.Context(), now, sessionRef(r), target)
	if err != nil {
		return fmt.Errorf("anchor comment: %w", err)
	}
	c := derive.ReviewComment{
		Tip: anchor.Tip, Path: target.Path, Line: target.Line, Side: target.Side, Hunk: anchor.Hunk, Body: body,
	}
	c.ID, err = s.review.Add(r.Context(), string(anchor.Ticket), c, now)
	if err != nil {
		return fmt.Errorf("add comment: %w", err)
	}
	return writeView(w, r, view.PendingComment{ID: c.ID, ReviewComment: c})
}

func (s *Server) pendingComment(r *http.Request) (derive.TicketURL, derive.ReviewComment, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return "", derive.ReviewComment{}, handlers.Errorf(http.StatusBadRequest,
			"comment id %q is not a number", r.PathValue("id"))
	}
	ticket, err := s.view.SessionTicket(r.Context(), s.clock.Now(), sessionRef(r))
	if err != nil {
		return "", derive.ReviewComment{}, fmt.Errorf("resolve ticket: %w", err)
	}
	comments, err := s.review.Comments(r.Context(), string(ticket))
	if err != nil {
		return "", derive.ReviewComment{}, fmt.Errorf("load comments: %w", err)
	}
	i := slices.IndexFunc(comments, func(c derive.ReviewComment) bool { return c.ID == id })
	if i < 0 {
		return "", derive.ReviewComment{}, handlers.Errorf(http.StatusNotFound, "no pending comment %d", id)
	}
	return ticket, comments[i], nil
}

func (s *Server) handleDeleteComment(w http.ResponseWriter, r *http.Request) error {
	ticket, c, err := s.pendingComment(r)
	if err != nil {
		return err
	}
	if err := s.review.Delete(r.Context(), string(ticket), c.ID); err != nil {
		return fmt.Errorf("delete comment: %w", err)
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) handleEditComment(w http.ResponseWriter, r *http.Request) error {
	ticket, c, err := s.pendingComment(r)
	if err != nil {
		return err
	}
	body := strings.TrimSpace(r.FormValue("body"))
	if body == "" {
		return handlers.Errorf(http.StatusBadRequest, "comment body is empty")
	}
	if err := s.review.Edit(r.Context(), string(ticket), c.ID, body); err != nil {
		return fmt.Errorf("edit comment: %w", err)
	}
	c.Body = body
	return writeView(w, r, view.PendingComment{ID: c.ID, ReviewComment: c})
}

func (s *Server) handleRestoreComment(w http.ResponseWriter, r *http.Request) error {
	target, err := commentTarget(r)
	if err != nil {
		return err
	}
	body := strings.TrimSpace(r.FormValue("body"))
	tip := derive.SHA(r.FormValue("tip"))
	if body == "" || tip == "" {
		return handlers.Errorf(http.StatusBadRequest, "a restored comment needs its tip and body")
	}
	now := s.clock.Now()
	ticket, err := s.view.SessionTicket(r.Context(), now, sessionRef(r))
	if err != nil {
		return fmt.Errorf("resolve ticket: %w", err)
	}
	c := derive.ReviewComment{
		Tip: tip, Path: target.Path, Line: target.Line, Side: target.Side, Hunk: r.FormValue("hunk"), Body: body,
	}
	c.ID, err = s.review.Add(r.Context(), string(ticket), c, now)
	if err != nil {
		return fmt.Errorf("restore comment: %w", err)
	}
	return writeView(w, r, view.PendingComment{ID: c.ID, ReviewComment: c})
}

func (s *Server) handleRequestChanges(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	ref := sessionRef(r)
	now := s.clock.Now()
	ticket, snap, err := s.view.SessionSnapshot(ctx, now, ref)
	if err != nil {
		return fmt.Errorf("resolve ticket: %w", err)
	}
	if err := requireOffer(snap, ticket, derive.VerbFollowUp); err != nil {
		return err
	}
	comments, err := s.review.Comments(ctx, string(ticket))
	if err != nil {
		return fmt.Errorf("load comments: %w", err)
	}
	note := strings.TrimSpace(r.FormValue("note"))
	if note == "" && len(comments) == 0 {
		return handlers.Errorf(http.StatusBadRequest, "add a comment or a note before requesting changes")
	}
	choice, err := parseAgentChoice(r.FormValue("model"), r.FormValue("effort"))
	if err != nil {
		return handlers.Errorf(http.StatusBadRequest, "%v", err)
	}
	payload := reconcile.FollowUpPayload{
		Message: note, Model: choice.Model, Effort: choice.Effort.UnwrapOr(""), Comments: comments,
	}
	if err := s.reconcile.RequestChanges(ctx, ticket, payload, now); err != nil {
		return fmt.Errorf("request changes: %w", err)
	}
	if err := s.review.ClearTicket(ctx, string(ticket)); err != nil {
		return fmt.Errorf("clear comments after request: %w", err)
	}
	s.nudge()
	entry, _ := snap.Entry(ticket)
	defaults, err := s.view.FollowUpDefaults(ctx, entry)
	if err != nil {
		return fmt.Errorf("load follow-up defaults: %w", err)
	}
	sent := view.NewRequestChanges(ref.Path(), "", true, "", note, comments, defaults).
		Sent(cmp.Or(choice.Model, defaults.Model), cmp.Or(payload.Effort, defaults.Effort))
	return writeView(w, r, sent)
}

func (s *Server) handleRequest(w http.ResponseWriter, r *http.Request) error {
	req, err := s.view.RequestChanges(r.Context(), s.clock.Now(), sessionRef(r), r.FormValue("note"))
	if err != nil {
		return fmt.Errorf("load request changes: %w", err)
	}
	return writeView(w, r, req)
}

const raisePollEvery = 200 * time.Millisecond

func (s *Server) handleRaise(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	ref := sessionRef(r)
	now := s.clock.Now()
	tip := derive.SHA(strings.TrimSpace(r.FormValue("sha")))
	if tip == "" {
		return handlers.Errorf(http.StatusBadRequest, "sha is required to raise")
	}
	ticket, snap, err := s.view.SessionSnapshot(ctx, now, ref)
	if err != nil {
		return fmt.Errorf("resolve ticket: %w", err)
	}
	if err := requireOffer(snap, ticket, derive.VerbRaise); err != nil {
		return err
	}
	id, err := s.reconcile.Raise(ctx, ticket, tip, now)
	if err != nil {
		return fmt.Errorf("raise: %w", err)
	}
	if err := s.review.ClearTicket(ctx, string(ticket)); err != nil {
		return fmt.Errorf("clear comments after raise: %w", err)
	}
	s.nudge()
	if err := s.awaitConsumed(ctx, id); err != nil {
		return err
	}
	result, err := s.view.RaiseResult(ctx, s.clock.Now(), ref)
	if err != nil {
		return fmt.Errorf("read raise result: %w", err)
	}
	return writeView(w, r, result)
}

func (s *Server) awaitConsumed(ctx context.Context, id int64) error {
	ctx, cancel := context.WithTimeout(ctx, 3*reconcile.TickPeriod)
	defer cancel()
	tick := time.NewTicker(raisePollEvery)
	defer tick.Stop()
	for {
		consumed, err := s.reconcile.IntentConsumed(ctx, id)
		switch {
		case err != nil && ctx.Err() != nil:
			return errRaiseTimeout
		case err != nil:
			return fmt.Errorf("poll raise intent: %w", err)
		case consumed:
			return s.awaitFrameAfter(ctx, s.view.FrameSeq(), tick)
		}
		select {
		case <-ctx.Done():
			return errRaiseTimeout
		case <-tick.C:
		}
	}
}

func (s *Server) awaitFrameAfter(ctx context.Context, seq uint64, tick *time.Ticker) error {
	for s.view.FrameSeq() <= seq {
		select {
		case <-ctx.Done():
			return errRaiseTimeout
		case <-tick.C:
		}
	}
	return nil
}

var errRaiseTimeout = handlers.Errorf(http.StatusGatewayTimeout, "the loop has not run the raise yet; reload to check")
