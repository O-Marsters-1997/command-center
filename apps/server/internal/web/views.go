package web

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/gh"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/apperr"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/handlers"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/workflow"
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
	owner, err := s.reconcile.OwnerSettings(ctx)
	if err != nil {
		return view.SettingsPage{}, fmt.Errorf("load owner settings: %w", err)
	}
	values, defaults := s.ownerValues(owner)
	limits, err := s.view.Limits(ctx, s.now())
	if err != nil {
		return view.SettingsPage{}, fmt.Errorf("read spend limits: %w", err)
	}
	values[settings.SpendFiveHour] = strconv.Itoa(limits[0].Pct)
	values[settings.SpendWeekly] = strconv.Itoa(limits[1].Pct)
	values[settings.AgentCommand] = view.AgentCommandText(s.agentCmd)
	values[settings.GitHubLogin] = login
	return view.NewSettingsPage(values, defaults), nil
}

func (s *Server) ownerValues(owner settings.Owner) (values, defaults map[settings.Key]string) {
	cfg := s.reconcile.ConfigDaemon()
	effective := reconcile.ApplyOwner(cfg, owner)
	followUp := owner.FollowUp()
	values = map[settings.Key]string{
		settings.MaxAgents:        strconv.Itoa(effective.MaxAgents),
		settings.MaxCommands:      strconv.Itoa(effective.MaxCommands),
		settings.SpendLimit5h:     strconv.Itoa(effective.SpendLimit5h),
		settings.FollowUpModel:    followUp.Model,
		settings.FollowUpEffort:   string(followUp.Effort),
		settings.SubscriptionPlan: string(owner.Plan.UnwrapOr("")),
	}
	defaults = map[settings.Key]string{}
	if owner.MaxAgents.IsSome() {
		defaults[settings.MaxAgents] = strconv.Itoa(cfg.MaxAgents)
	}
	if owner.MaxCommands.IsSome() {
		defaults[settings.MaxCommands] = strconv.Itoa(cfg.MaxCommands)
	}
	if owner.SpendLimit5h.IsSome() {
		defaults[settings.SpendLimit5h] = strconv.Itoa(cfg.SpendLimit5h)
	}
	if owner.FollowUpModel.IsSome() {
		defaults[settings.FollowUpModel] = config.AgentModel
	}
	if owner.FollowUpEffort.IsSome() {
		defaults[settings.FollowUpEffort] = string(workflow.EffortMedium)
	}
	if owner.Plan.IsSome() {
		defaults[settings.SubscriptionPlan] = "Not set"
	}
	return values, defaults
}

func (s *Server) saveSetting(ctx context.Context, in view.SettingWrite) (view.SettingSaved, error) {
	def, ok := settings.Lookup(in.Key)
	if !ok || def.Source != settings.SourceOwner {
		return view.SettingSaved{}, apperr.Invalid(fmt.Sprintf("%s cannot be changed here", in.Key))
	}
	before, err := s.reconcile.OwnerSettings(ctx)
	if err != nil {
		return view.SettingSaved{}, fmt.Errorf("load owner settings: %w", err)
	}
	after := before.Without(in.Key)
	if !in.Reset {
		if after, err = before.With(in.Key, in.Value); err != nil {
			return view.SettingSaved{}, fmt.Errorf("set %s: %w", in.Key, err)
		}
	}
	if err := s.reconcile.SaveOwnerSettings(ctx, after, s.clock.Now()); err != nil {
		return view.SettingSaved{}, fmt.Errorf("save owner settings: %w", err)
	}
	s.nudge()
	undo := view.SettingWrite{Key: in.Key, Reset: true}
	if prev, ok := before.Get(in.Key).Get(); ok {
		undo = view.SettingWrite{Key: in.Key, Value: prev}
	}
	values, defaults := s.ownerValues(after)
	toast := "Saved. The loop uses it from the next tick."
	if in.Reset {
		toast = "Put back to config.toml."
	}
	return view.SettingSaved{
		Toast: toast, Row: view.NewSettingRow(def, values[in.Key], defaults[in.Key]), Undo: undo,
	}, nil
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
