package web

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/gh"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/apperr"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/handlers"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/settings"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/web/view"
)

func viewRoute[Q, Out any](s *Server, fn func(context.Context, Q) (Out, error)) http.Handler {
	return s.handle(handlers.ViewFunc(fn))
}

func formRoute[In, Out any](s *Server, fn func(context.Context, In) (Out, error)) http.Handler {
	return s.handle(handlers.FormFunc(fn))
}

func kinded(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, derive.ErrUnknownTicket):
		return fmt.Errorf("%w: %w", apperr.Invalid("unknown ticket"), err)
	case reconcile.Unreachable(err):
		return fmt.Errorf("%w: %w", apperr.Unavailable("database unreachable"), err)
	}
	return err
}

type noQuery struct{}

type sessionQuery struct {
	Owner string `path:"owner"`
	Name  string `path:"name"`
	N     string `path:"n"`
	Run   int64  `query:"run"`
}

func (q sessionQuery) ref() view.SessionRef {
	return view.SessionRef{Owner: q.Owner, Name: q.Name, N: q.N, Run: derive.RunID(q.Run)}
}

type expandQuery struct {
	Owner string `path:"owner"`
	Name  string `path:"name"`
	N     string `path:"n"`
	Run   int64  `query:"run"`
	Path  string `query:"path"`
	Edge  string `query:"edge"`
	Hunk  int    `query:"hunk,required"`
	Above int    `query:"above,required"`
	Below int    `query:"below,required"`
}

type repoQuery struct {
	Owner string `path:"owner"`
	Name  string `path:"name"`
}

func (s *Server) home(ctx context.Context, _ noQuery) (view.Home, error) {
	home, err := s.view.Home(ctx, s.clock.Now())
	if err != nil {
		return view.Home{}, fmt.Errorf("load home: %w", err)
	}
	return home, nil
}

func (s *Server) markVisit(ctx context.Context, _ noQuery) (struct{}, error) {
	if err := s.reconcile.MarkVisit(ctx, s.clock.Now()); err != nil {
		return struct{}{}, fmt.Errorf("mark visit: %w", err)
	}
	return struct{}{}, nil
}

func (s *Server) tickets(ctx context.Context, q url.Values) (view.Board, error) {
	q.Set("all", "1")
	board, err := s.view.Board(ctx, s.clock.Now(), view.ParseParams(q))
	if err != nil {
		return view.Board{}, fmt.Errorf("load board: %w", err)
	}
	return board, nil
}

func (s *Server) launchPicker(ctx context.Context, _ noQuery) (view.LaunchPicker, error) {
	page, err := s.view.LaunchPicker(ctx, s.clock.Now())
	if err != nil {
		return view.LaunchPicker{}, fmt.Errorf("load launch picker: %w", err)
	}
	return page, nil
}

type launchPreviewForm struct {
	Picks []string `form:"picks"`
}

func (s *Server) launchPreview(ctx context.Context, in launchPreviewForm) (view.LaunchPreviewView, error) {
	preview, err := s.view.LaunchPreview(ctx, s.clock.Now(), in.Picks)
	if err != nil {
		return view.LaunchPreviewView{}, fmt.Errorf("preview launch: %w", err)
	}
	return preview, nil
}

func (s *Server) tray(ctx context.Context, _ noQuery) (view.Tray, error) {
	tray, err := s.view.Tray(ctx, s.clock.Now())
	if err != nil {
		return view.Tray{}, fmt.Errorf("load tray: %w", err)
	}
	return tray, nil
}

func (s *Server) activity(ctx context.Context, q url.Values) (view.ActivityPage, error) {
	page, err := s.view.ActivityPage(ctx, s.now(), q)
	if err != nil {
		return view.ActivityPage{}, fmt.Errorf("load activity page: %w", err)
	}
	return page, nil
}

func (s *Server) settings(ctx context.Context, _ noQuery) (view.SettingsPage, error) {
	login, err := gh.Viewer(ctx)
	if err != nil {
		s.logger.Warn("read gh login for settings", "err", err)
	}
	return view.NewSettingsPage(map[settings.Key]string{
		settings.AgentCommand: strings.Join(s.agentCmd, " "),
		settings.GitHubLogin:  login,
	}), nil
}

func (s *Server) memory(ctx context.Context, q url.Values) (view.MemoryChart, error) {
	chart, err := s.view.MemoryChart(ctx, s.now(), q)
	if err != nil {
		return view.MemoryChart{}, fmt.Errorf("load memory chart: %w", err)
	}
	return chart, nil
}

func (s *Server) repo(ctx context.Context, q repoQuery) (view.RepoPage, error) {
	scope := q.Owner + "/" + q.Name
	if !validRepo(scope) {
		return view.RepoPage{}, handlers.Errorf(http.StatusNotFound, "repo %q is not owner/name", scope)
	}
	page, err := s.view.RepoPage(ctx, s.clock.Now(), scope, s.importOffers(ctx))
	if err != nil {
		return view.RepoPage{}, fmt.Errorf("load repo page: %w", err)
	}
	return page, nil
}

func (s *Server) changes(ctx context.Context, q sessionQuery) (view.ChangesPage, error) {
	page, err := s.view.Changes(ctx, s.clock.Now(), q.ref())
	if err != nil {
		return view.ChangesPage{}, fmt.Errorf("load changes: %w", err)
	}
	return page, nil
}

func (s *Server) expand(ctx context.Context, q expandQuery) (view.Expansion, error) {
	ref := sessionQuery{Owner: q.Owner, Name: q.Name, N: q.N, Run: q.Run}.ref()
	e := view.Expand{Path: q.Path, Edge: view.ExpandEdge(q.Edge), Hunk: q.Hunk}
	x, err := s.view.ExpandMore(ctx, s.clock.Now(), ref, e, q.Above, q.Below)
	if err != nil {
		return view.Expansion{}, fmt.Errorf("expand gap: %w", err)
	}
	return x, nil
}
