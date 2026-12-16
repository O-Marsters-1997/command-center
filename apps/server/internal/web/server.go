package web

import (
	"cmp"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"net/http"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/gh"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/harness"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/harness/claude"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/handlers"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/published"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/factory"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/repos"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/review"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/transcripts"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/stream"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/web/view"
)

type Server struct {
	logger     *slog.Logger
	reconcile  *reconcile.Module
	factory    *factory.Module
	review     *review.Module
	statusline StatuslineRecorder
	harness    harness.Harness
	transcript *transcripts.Module
	clock      Clock
	view       *view.Reader
	repos      *repos.Module
	mux        http.Handler
	nudger     Nudger
	build      string
	pushable   pushableCache
	previews   workflowPreviews
	agentCmd   []string
	hub        *stream.Hub
	heartbeat  time.Duration
}

const pushableTTL = time.Minute

type pushableCache struct {
	mu      sync.Mutex
	list    func(context.Context) ([]gh.RepoSummary, error)
	repos   []gh.RepoSummary
	fetched time.Time
}

func (c *pushableCache) get(ctx context.Context, now time.Time) ([]gh.RepoSummary, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.fetched.IsZero() && now.Sub(c.fetched) < pushableTTL {
		return c.repos, nil
	}
	repos, err := c.list(ctx)
	if err != nil {
		return nil, fmt.Errorf("fetch pushable repos: list pushable repos: %w", err)
	}
	c.repos, c.fetched = repos, now
	return repos, nil
}

func NewServer(d Deps, opts ...Option) *Server {
	if d.BoardPollSeconds == 0 {
		d.BoardPollSeconds = config.DefaultBoardPollSeconds
	}
	d.Logs = cmp.Or[harness.Logs](d.Logs, claude.Logs{})
	d.Transcripts = cmp.Or(d.Transcripts, transcripts.New(d.Reconcile, d.Logs, d.Logger))
	s := &Server{
		logger: d.Logger, clock: d.Clock, nudger: d.Nudger, agentCmd: d.AgentCommand,
		reconcile:  d.Reconcile,
		factory:    d.Factory,
		build:      d.Build,
		review:     d.Review,
		statusline: d.Statusline,
		harness:    d.Harness,
		transcript: d.Transcripts,
		repos:      d.Repos,
		pushable:   pushableCache{list: gh.CLI{}.PushableRepos},
		hub:        cmp.Or(d.Hub, stream.NewHub()),
		heartbeat:  streamHeartbeat,
	}
	for _, opt := range opts {
		opt(s)
	}
	if s.harness == nil {
		s.harness = claude.Harness{Now: d.Clock.Now}
	}
	board := cmp.Or(d.Board, published.New(s.hub))
	settings := view.ReaderSettings{BoardPollSeconds: d.BoardPollSeconds, SpendLimit5h: d.SpendLimit5h}
	s.view = view.NewReader(d.Reconcile, d.Logs, board, d.Usage, d.Memory, d.Repos, d.DataDir, settings)
	s.view.UseReview(d.Review)
	s.view.UseDisk(d.Disk)
	s.view.UseFactory(d.Factory)
	mux := http.NewServeMux()
	mux.Handle("GET /stream", s.handle(s.handleStream))
	mux.Handle("GET /api/s/{owner}/{name}/{n}/changes/expand", viewRoute(s, s.expand))
	mux.Handle("POST /api/s/{owner}/{name}/{n}/changes/comments", s.handle(s.handleAddComment))
	mux.Handle("POST /api/s/{owner}/{name}/{n}/changes/comments/restore", s.handle(s.handleRestoreComment))
	mux.Handle("POST /api/s/{owner}/{name}/{n}/changes/comments/{id}", s.handle(s.handleEditComment))
	mux.Handle("POST /api/s/{owner}/{name}/{n}/changes/comments/{id}/delete", s.handle(s.handleDeleteComment))
	mux.Handle("GET /api/s/{owner}/{name}/{n}/changes/request", s.handle(s.handleRequest))
	mux.Handle("POST /api/s/{owner}/{name}/{n}/changes/request", s.handle(s.handleRequestChanges))
	mux.Handle("POST /api/s/{owner}/{name}/{n}/changes/raise", s.handle(s.handleRaise))
	mux.Handle("GET /api/home", viewRoute(s, s.home))
	mux.Handle("POST /api/visit", formRoute(s, s.markVisit))
	mux.Handle("GET /api/tickets", viewRoute(s, s.tickets))
	mux.Handle("GET /api/factory", s.handle(s.handleFactory))
	mux.Handle("GET /api/f/{feature}", s.handle(s.handleFeature))
	mux.Handle("GET /api/launch", viewRoute(s, s.launchPicker))
	mux.Handle("GET /api/launch/candidates", s.handle(s.handleCandidates))
	mux.Handle("GET /api/rail", s.handle(s.handleRail))
	mux.Handle("GET /api/status", s.handle(s.handleStatus))
	mux.Handle("GET /api/inbox", s.handle(s.handleInbox))
	mux.Handle("GET /api/ticket", s.handle(s.handleClientTicket))
	mux.Handle("GET /api/intents/{id}", s.handle(s.handleIntentWait))
	mux.Handle("GET /api/palette", s.handle(s.handlePalette))
	mux.Handle("GET /api/keymap", s.handle(s.handleKeymap))
	mux.Handle("GET /api/activity", viewRoute(s, s.activity))
	mux.Handle("GET /api/activity/tray", viewRoute(s, s.tray))
	mux.Handle("GET /api/memory", viewRoute(s, s.memory))
	mux.Handle("GET /api/workflows", s.handle(s.handleWorkflowList))
	mux.Handle("POST /api/workflows", s.handle(s.handleWorkflowApply))
	mux.Handle("POST /api/plans", s.handle(s.handlePlanStart))
	mux.Handle("GET /api/plans/{feature}", s.handle(s.handlePlanPage))
	mux.Handle("POST /api/plans/{feature}/approve", s.handle(s.planVerb(derive.VerbApprovePlan)))
	mux.Handle("POST /api/plans/{feature}/request-changes", s.handle(s.planVerb(derive.VerbRequestPlanChanges)))
	mux.Handle("POST /api/plans/{feature}/discard", s.handle(s.planVerb(derive.VerbDiscardPlan)))
	mux.Handle("POST /api/workflows/preview", s.handle(s.handleWorkflowPreview))
	mux.Handle("POST /api/bindings", s.handle(s.handleBind))
	mux.Handle("POST /api/bindings/delete", s.handle(s.handleUnbind))
	mux.Handle("GET /api/workflows/preview/{token}", s.handle(s.handleWorkflowPreviewPage))
	mux.Handle("GET /api/settings", viewRoute(s, s.settings))
	mux.Handle("GET /api/repos", s.handle(s.handleRepos))
	mux.Handle("GET /api/repos/match", s.handle(s.handleRepoMatch))
	mux.Handle("GET /api/repos/{owner}/{name}", viewRoute(s, s.repo))
	mux.Handle("GET /api/s/{owner}/{name}/{n}", s.handle(s.handleSession))
	mux.Handle("GET /api/trace", s.handle(s.handleClientTrace))
	mux.Handle("GET /api/transcript", s.handle(s.handleClientTranscript))
	mux.Handle("GET /api/s/{owner}/{name}/{n}/transcript", s.handle(s.handleTranscript))
	mux.Handle("GET /api/s/{owner}/{name}/{n}/changes", viewRoute(s, s.changes))
	if d.Assets != nil {
		mux.Handle("GET /assets/", http.StripPrefix("/assets/", http.FileServerFS(d.Assets)))
	}
	mux.HandleFunc("GET /api/", http.NotFound)
	mux.HandleFunc("GET /", serveShell)
	mux.Handle("GET /api/repos/search", s.handle(s.handleRepoSearch))
	mux.Handle("POST /api/repos/track", s.handle(s.handleTrack))
	mux.Handle("POST /api/repos/{owner}/{name}/refresh", s.handle(s.handleRepoRefresh))
	mux.Handle("POST /api/features/{feature}/import", s.handle(s.handleImportFeature))
	mux.Handle("GET /api/launch/candidates.json", s.handle(s.handleCandidatesJSON))
	mux.Handle("GET /api/events", s.handle(s.handleEvents))
	mux.Handle("POST /api/launch/open", s.handle(s.handleLaunchOpen))
	mux.Handle("POST /api/launch", s.handle(s.handleLaunch))
	mux.Handle("POST /api/launch/preview", formRoute(s, s.launchPreview))
	mux.Handle("POST /api/verb", s.handle(handlers.ServeFunc(handlers.DecodeForm[verbForm], s.verb, s.respondVerb)))
	mux.Handle("POST /api/verb/undo", formRoute(s, s.verbUndo))
	mux.Handle("POST /api/intents/{id}/undo", s.handle(s.handleIntentUndo))
	mux.Handle("POST /api/comments/{id}", s.handle(s.handleClientEditComment))
	mux.Handle("POST /api/comments/{id}/delete", s.handle(s.handleClientDeleteComment))
	mux.Handle("POST /api/comments/{id}/restore", s.handle(s.handleClientRestoreComment))
	mux.Handle("GET /api/launch/feature-preview", s.handle(s.handleFeaturePreview))
	mux.Handle("POST /api/settings", formRoute(s, s.saveSetting))
	mux.Handle("POST /api/launch/pause", formRoute(s, s.pauseLaunch))
	mux.Handle("POST /api/launch/resume", formRoute(s, s.resumeLaunch))
	mux.Handle("POST /api/ticket", s.handle(s.handleTicket))
	mux.Handle("POST /api/usage", s.handle(s.handleUsage))
	if d.Insights != nil {
		s.view.UseInsights(d.Insights)
		d.Insights.Routes(mux)
	}
	if d.Repos != nil {
		d.Repos.Routes(mux)
	}
	s.transcript.Routes(mux)
	s.mux = http.NewCrossOriginProtection().Handler(mux)
	return s
}

func (s *Server) nudge() {
	if s.nudger != nil {
		s.nudger.Nudge()
	}
}

func (s *Server) now() time.Time {
	return s.clock.Now().In(time.Local)
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("CC-Build", s.build)
	s.mux.ServeHTTP(w, r)
}

func (s *Server) handleStatus(w http.ResponseWriter, _ *http.Request) error {
	seq := s.view.FrameSeq()
	state := view.DaemonUp
	if seq == 0 {
		state = view.DaemonWaiting
	}
	return writeJSON(w, view.Status{State: state, Build: s.build, Seq: seq})
}

func (s *Server) handle(h func(http.ResponseWriter, *http.Request) error) http.Handler {
	return handlers.Handle(s.logger, func(w http.ResponseWriter, r *http.Request) error {
		err := kinded(h(w, r))
		if err == nil || !isAPI(r) {
			return err
		}
		if status, _ := handlers.Classify(err); status != http.StatusServiceUnavailable || errors.Is(err, view.ErrStarting) {
			return err
		}
		s.logger.ErrorContext(r.Context(), "request failed", "method", r.Method, "path", r.URL.Path, "err", err)
		if err := writeUnreachable(w); err != nil {
			s.logger.ErrorContext(r.Context(), "write unreachable banner", "err", err)
		}
		return nil
	})
}

func requireOffer(snap derive.Snapshot, ticket derive.TicketURL, verb derive.Verb) error {
	entry, ok := snap.Entry(ticket)
	if !ok {
		return fmt.Errorf("%w %q", derive.ErrUnknownTicket, ticket)
	}
	if !snap.Offers(ticket, verb) {
		return handlers.Errorf(http.StatusConflict, "%s is %s and does not offer %s: %s",
			ticket, entry.State, verb, entry.Reason)
	}
	return nil
}

func repoParam(repo string) error {
	if !validRepo(repo) {
		return handlers.Errorf(http.StatusBadRequest, "repo %q is not owner/name", repo)
	}
	return nil
}

func (s *Server) handleFeature(w http.ResponseWriter, r *http.Request) error {
	board, err := s.featureBoard(r)
	if err != nil {
		return fmt.Errorf("load feature board: %w", err)
	}
	return writeView(w, r, board)
}

func (s *Server) featureBoard(r *http.Request) (view.Board, error) {
	feature := r.PathValue("feature")
	q := r.URL.Query()
	q.Set("feature", feature)
	board, err := s.view.Board(r.Context(), s.clock.Now(), view.ParseParams(q))
	if err != nil {
		return view.Board{}, fmt.Errorf("load board: %w", err)
	}
	if board.FeatureScope != feature {
		return view.Board{}, handlers.Errorf(http.StatusNotFound, "no feature %q", feature)
	}
	return board, nil
}

func railParams(r *http.Request) view.RailParams {
	q := r.URL.Query()
	current := q.Get("current")
	params := view.RailParams{
		Sel:       view.RailSelection(current),
		NavKey:    view.RailNavKey(current),
		Collapsed: q.Get("collapsed") == "1",
	}
	params.Project, params.Repo = view.RailScope(current)
	return params
}

func (s *Server) handlePalette(w http.ResponseWriter, r *http.Request) error {
	palette, err := s.view.Palette(r.Context(), s.clock.Now(), railParams(r))
	if err != nil {
		return fmt.Errorf("load palette: %w", err)
	}
	return writeView(w, r, palette)
}

func (s *Server) handleRail(w http.ResponseWriter, r *http.Request) error {
	params := railParams(r)
	rail, err := s.view.Rail(r.Context(), s.clock.Now(), params)
	if err != nil {
		return fmt.Errorf("load rail: %w", err)
	}
	return writeView(w, r, rail)
}

func (s *Server) handleInbox(w http.ResponseWriter, r *http.Request) error {
	var after uint64
	if raw := r.URL.Query().Get("after"); raw != "" {
		n, err := strconv.ParseUint(raw, 10, 64)
		if err != nil {
			return handlers.Errorf(http.StatusBadRequest, "after must be a frame seq: %q", raw)
		}
		after = n
	}
	inbox, err := s.view.Inbox(r.Context(), s.clock.Now(), after)
	if err != nil {
		return fmt.Errorf("load inbox: %w", err)
	}
	return writeJSON(w, inbox)
}

func (s *Server) handleClientTicket(w http.ResponseWriter, r *http.Request) error {
	var after uint64
	if raw := r.URL.Query().Get("after"); raw != "" {
		n, err := strconv.ParseUint(raw, 10, 64)
		if err != nil {
			return handlers.Errorf(http.StatusBadRequest, "after must be a frame seq: %q", raw)
		}
		after = n
	}
	ticket, err := s.view.ClientTicket(r.Context(), s.clock.Now(), r.URL.Query().Get("ref"), after)
	if err != nil {
		return fmt.Errorf("load ticket: %w", err)
	}
	return writeJSON(w, ticket)
}

func (s *Server) handleClientTrace(w http.ResponseWriter, r *http.Request) error {
	trace, err := s.view.Trace(r.Context(), s.clock.Now(), r.URL.Query().Get("ref"))
	if err != nil {
		return fmt.Errorf("load trace: %w", err)
	}
	return writeJSON(w, trace)
}

func wantsJSON(r *http.Request) bool {
	return strings.Contains(r.Header.Get("Accept"), "application/json")
}

func (s *Server) writeQueued(w http.ResponseWriter, intent int64) error {
	return writeJSON(w, view.Queued{Intent: intent, Seq: s.view.FrameSeq()})
}

func (s *Server) handleIntentWait(w http.ResponseWriter, r *http.Request) error {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return handlers.Errorf(http.StatusBadRequest, "intent id must be a number: %q", r.PathValue("id"))
	}
	var after uint64
	if raw := r.URL.Query().Get("after"); raw != "" {
		if after, err = strconv.ParseUint(raw, 10, 64); err != nil {
			return handlers.Errorf(http.StatusBadRequest, "after must be a frame seq: %q", raw)
		}
	}
	wait, err := s.view.IntentWait(r.Context(), s.clock.Now(), id, after)
	if err != nil {
		return fmt.Errorf("load intent: %w", err)
	}
	return writeJSON(w, wait)
}

func (s *Server) handleClientTranscript(w http.ResponseWriter, r *http.Request) error {
	var after uint64
	if raw := r.URL.Query().Get("after"); raw != "" {
		n, err := strconv.ParseUint(raw, 10, 64)
		if err != nil {
			return handlers.Errorf(http.StatusBadRequest, "after must be a frame seq: %q", raw)
		}
		after = n
	}
	transcript, err := s.view.ClientTranscript(r.Context(), s.clock.Now(), r.URL.Query().Get("ref"), after)
	if err != nil {
		return fmt.Errorf("load transcript: %w", err)
	}
	return writeJSON(w, transcript)
}

func (s *Server) handleTranscript(w http.ResponseWriter, r *http.Request) error {
	transcript, err := s.view.Transcript(r.Context(), s.clock.Now(), sessionRef(r))
	if err != nil {
		return fmt.Errorf("load transcript: %w", err)
	}
	return writeJSON(w, transcript)
}

func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) error {
	events, err := s.reconcile.Events(r.Context())
	if err != nil {
		return fmt.Errorf("load events: %w", err)
	}
	return writeJSON(w, events)
}

func (s *Server) handleLaunchOpen(w http.ResponseWriter, r *http.Request) error {
	feature := r.FormValue("feature")
	if feature != "" {
		if _, err := s.reconcile.Queue(r.Context(), reconcile.VerbRequest{
			Ticket: feature, Verb: derive.VerbImport, At: s.clock.Now(),
		}); err != nil {
			return fmt.Errorf("queue verb intent: %w", err)
		}
		s.nudge()
	}
	modal, err := s.launchModal(r.Context(), s.clock.Now(), feature, r.Form["ticket"])
	if err != nil {
		return err
	}
	http.Redirect(w, r, modal.Path(), http.StatusSeeOther)
	return nil
}

func (s *Server) handleCandidates(w http.ResponseWriter, r *http.Request) error {
	q := r.URL.Query()
	modal, err := s.launchModal(r.Context(), s.clock.Now(), q.Get("feature"), q["ticket"])
	if err != nil {
		return err
	}
	return writeView(w, r, modal)
}

func (s *Server) launchModal(
	ctx context.Context, now time.Time, feature string, tickets []string,
) (view.LaunchModal, error) {
	if feature != "" {
		modal, err := s.view.FeatureModal(ctx, now, feature)
		if err != nil {
			return view.LaunchModal{}, fmt.Errorf("load feature modal: %w", err)
		}
		return modal, nil
	}
	if len(tickets) == 0 {
		return view.LaunchModal{}, handlers.Errorf(http.StatusBadRequest, "either feature or at least one ticket is required")
	}
	modal, err := s.view.TicketModal(ctx, now, tickets)
	if err != nil {
		return view.LaunchModal{}, fmt.Errorf("load ticket modal: %w", err)
	}
	return modal, nil
}

func (s *Server) handleCandidatesJSON(w http.ResponseWriter, r *http.Request) error {
	candidates, err := s.view.Candidates(r.Context(), s.clock.Now(), r.URL.Query())
	if err != nil {
		return fmt.Errorf("load candidates: %w", err)
	}
	return writeJSON(w, candidates)
}

func (s *Server) handleLaunch(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	requested := r.Form["ticket"]
	if len(requested) == 0 {
		return handlers.Errorf(http.StatusBadRequest, "at least one ticket is required")
	}
	previewed := make(map[string]string, len(r.Form["hash"]))
	for _, field := range r.Form["hash"] {
		ticketURL, hash, ok := strings.Cut(field, " ")
		if !ok {
			return handlers.Errorf(http.StatusBadRequest, "malformed hash field %q, want \"<ticket> <hash>\"", field)
		}
		previewed[ticketURL] = hash
	}

	snap, err := s.view.Snapshot()
	if err != nil {
		return fmt.Errorf("load snapshot: %w", err)
	}
	if wantsJSON(r) {
		requested = slices.Clone(requested)
		for i, ref := range requested {
			ticket, err := view.ResolveTicketRef(snap, ref)
			if err != nil {
				return fmt.Errorf("resolve ticket %q: %w", ref, err)
			}
			requested[i] = string(ticket)
		}
	}
	choice, err := parseAgentChoice(r.FormValue("model"), r.FormValue("effort"))
	if err != nil {
		return handlers.Errorf(http.StatusBadRequest, "%w", err)
	}
	heads, err := s.reconcile.CurrentWorkflows(r.Context())
	if err != nil {
		return fmt.Errorf("list workflows: %w", err)
	}
	workflows := map[string]string{}
	if override := r.FormValue("workflow"); override != "" {
		for _, u := range requested {
			workflows[u] = override
		}
	} else {
		resolved, err := s.view.ResolveTickets(ctx, requested)
		if err != nil {
			return fmt.Errorf("resolve workflows: %w", err)
		}
		for u, res := range resolved {
			workflows[u] = res.Workflow.Name
		}
	}
	for _, workflow := range slices.Compact(slices.Sorted(maps.Values(workflows))) {
		if !slices.ContainsFunc(heads, func(ref reconcile.WorkflowRef) bool { return ref.Name == workflow }) {
			return handlers.Errorf(http.StatusBadRequest, "unknown workflow %q", workflow)
		}
		if workflow != config.DefaultWorkflow && len(s.agentCmd) > 0 && !slices.Contains(s.agentCmd, "{tools}") {
			return handlers.Errorf(http.StatusBadRequest, "workflow %q needs an agent_command with {tools}", workflow)
		}
	}
	launchContext := strings.TrimSpace(r.FormValue("context"))
	base, err := snap.Preview(derive.TicketURLs(requested), "")
	if err != nil {
		return fmt.Errorf("preview launch: %w", err)
	}
	for _, row := range base {
		ticketURL := string(row.Ticket.URL)
		if want, ok := previewed[ticketURL]; ok && want != row.PromptHash {
			return handlers.Errorf(http.StatusConflict, "ticket %s was previewed at hash %s and now composes to %s",
				ticketURL, want, row.PromptHash)
		}
	}
	rows, err := snap.Preview(derive.TicketURLs(requested), launchContext)
	if err != nil {
		return fmt.Errorf("preview launch with context: %w", err)
	}
	hashes := make(map[string]string, len(rows))
	for _, row := range rows {
		hashes[string(row.Ticket.URL)] = row.PromptHash
	}

	groups := map[string]string{}
	now := s.clock.Now()
	for _, ticketURL := range requested {
		name := workflows[ticketURL]
		group, ok := groups[name]
		if !ok {
			if group, err = randomGroup(); err != nil {
				return fmt.Errorf("pick launch group: %w", err)
			}
			groups[name] = group
		}
		launch := reconcile.LaunchRequest{
			Ticket: ticketURL, PromptHash: hashes[ticketURL], Group: group,
			Context: launchContext, Choice: choice, Workflow: name, At: now,
		}
		if err := s.reconcile.QueueLaunch(ctx, launch); err != nil {
			return fmt.Errorf("queue launch intent: %w", err)
		}
	}
	if wantsJSON(r) {
		return s.writeQueued(w, 0)
	}
	http.Redirect(w, r, returnPath(r.FormValue("return"), "/", "/"), http.StatusSeeOther)
	return nil
}

func parseAgentChoice(model, effort string) (reconcile.AgentChoice, error) {
	choice := reconcile.AgentChoice{Effort: option.None[reconcile.Effort]()}
	if model != "" {
		if !slices.Contains(config.AgentModels(), model) {
			return reconcile.AgentChoice{}, fmt.Errorf("unknown model %q", model)
		}
		choice.Model = model
	}
	if effort != "" {
		parsed, err := reconcile.ParseEffort(effort)
		if err != nil {
			return reconcile.AgentChoice{}, fmt.Errorf("parse effort: %w", err)
		}
		choice.Effort = option.Some(parsed)
	}
	return choice, nil
}

const undoHold = 5 * time.Second

type verbForm struct {
	Verb   string `form:"verb"`
	Ticket string `form:"ticket"`
	Prompt string `form:"prompt"`
	Model  string `form:"model"`
	Effort string `form:"effort"`
	From   string `form:"from"`
	Return string `form:"return"`
}

type verbDone struct {
	intent      int64
	fromSession bool
	undoID      int64
	returnTo    string
}

func (s *Server) verb(ctx context.Context, in verbForm) (verbDone, error) {
	if in.Verb == "" || in.Ticket == "" {
		return verbDone{}, handlers.Errorf(http.StatusBadRequest, "verb and ticket are both required")
	}
	verb, err := derive.ParseVerb(in.Verb)
	if err != nil || !verb.IsRowVerb() {
		return verbDone{}, handlers.Errorf(http.StatusBadRequest, "unsupported verb %q", in.Verb)
	}

	var payload string
	if verb == derive.VerbFollowUp {
		message := strings.TrimSpace(in.Prompt)
		if message == "" {
			return verbDone{}, handlers.Errorf(http.StatusBadRequest, "prompt is required for follow-up")
		}
		choice, err := parseAgentChoice(in.Model, in.Effort)
		if err != nil {
			return verbDone{}, handlers.Errorf(http.StatusBadRequest, "%v", err)
		}
		payload, err = reconcile.FollowUpPayload{
			Message: message, Model: choice.Model, Effort: choice.Effort.UnwrapOr(""),
		}.Encode()
		if err != nil {
			return verbDone{}, fmt.Errorf("encode follow-up payload: %w", err)
		}
	}

	snap, err := s.view.Snapshot()
	if err != nil {
		return verbDone{}, fmt.Errorf("load snapshot: %w", err)
	}
	ticket, err := view.ResolveTicketRef(snap, in.Ticket)
	if err != nil {
		return verbDone{}, fmt.Errorf("resolve ticket %q: %w", in.Ticket, err)
	}
	if err := requireOffer(snap, ticket, verb); err != nil {
		return verbDone{}, err
	}

	fromSession := in.From == "session"
	undoable := fromSession && snap.Undoable(ticket)
	now := s.clock.Now()
	request := reconcile.VerbRequest{Ticket: string(ticket), Verb: verb, Payload: payload, At: now}
	if undoable {
		request.HoldUntil = now.Add(undoHold)
	}
	id, err := s.reconcile.Queue(ctx, request)
	if err != nil {
		return verbDone{}, fmt.Errorf("queue verb intent: %w", err)
	}
	s.nudge()
	done := verbDone{intent: id, fromSession: fromSession, returnTo: returnPath(in.Return, "/", "/")}
	if undoable {
		done.undoID = id
	}
	return done, nil
}

func (s *Server) respondVerb(w http.ResponseWriter, r *http.Request, done verbDone) error {
	if done.fromSession {
		return writeVerbResult(w, done.undoID)
	}
	if wantsJSON(r) {
		return s.writeQueued(w, done.intent)
	}
	seeOther(w, r, done.returnTo)
	return nil
}

type verbUndoForm struct {
	Ticket string `form:"ticket"`
	Verb   string `form:"verb"`
	Intent string `form:"intent"`
	From   string `form:"from"`
}

func (s *Server) verbUndo(ctx context.Context, in verbUndoForm) (verbResult, error) {
	verb, err := derive.ParseVerb(in.Verb)
	id, idErr := strconv.ParseInt(in.Intent, 10, 64)
	if err != nil || idErr != nil || in.Ticket == "" {
		return verbResult{}, handlers.Errorf(http.StatusBadRequest, "ticket, verb and intent are required")
	}
	switch err := s.reconcile.WithdrawHeld(ctx, id, s.clock.Now()); {
	case errors.Is(err, reconcile.ErrIntentTooLate):
		if in.From != "tray" {
			return verbResult{}, handlers.Errorf(http.StatusConflict, "too late to undo %s: it has already run", verb)
		}
	case err != nil:
		return verbResult{}, fmt.Errorf("withdraw verb intent: %w", err)
	}
	return verbResult{}, nil
}

func nonBlank(values []string) []string {
	var kept []string
	for _, v := range values {
		if v = strings.TrimSpace(v); v != "" {
			kept = append(kept, v)
		}
	}
	return kept
}

func (s *Server) handleTicket(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	ticketURL := r.FormValue("ticket")
	branch := r.FormValue("branch")
	if ticketURL == "" || branch == "" {
		return handlers.Errorf(http.StatusBadRequest, "ticket and branch are both required")
	}
	blockedBy := nonBlank(r.Form["blocked_by"])

	tickets, err := s.reconcile.Tickets(ctx)
	if err != nil {
		return fmt.Errorf("load tickets: %w", err)
	}
	ticket, ok := ticketByURL(tickets, ticketURL)
	if !ok {
		return handlers.Errorf(http.StatusBadRequest, "unknown ticket %q", ticketURL)
	}

	if branch != ticket.Branch {
		obs, _, err := s.reconcile.LastObservation(ctx)
		if err != nil {
			return fmt.Errorf("load last observation: %w", err)
		}
		if worktreePath, ok := obs.Worktrees[ticket.Ref()]; ok {
			return handlers.Errorf(http.StatusConflict,
				"branch %s already has a worktree at %s, remove it before changing branch", ticket.Branch, worktreePath)
		}
	}

	edit := reconcile.EditRequest{Ticket: ticketURL, Branch: branch, BlockedBy: blockedBy, At: s.clock.Now()}
	if err := s.reconcile.QueueEditTicket(ctx, edit); err != nil {
		return fmt.Errorf("queue edit ticket intent: %w", err)
	}
	http.Redirect(w, r, returnPath(r.FormValue("return"), "/s/", "/"), http.StatusSeeOther)
	return nil
}

func (s *Server) handleRepos(w http.ResponseWriter, r *http.Request) error {
	offers := s.importOffers(r.Context())
	page, err := s.view.Repos(r.Context(), s.clock.Now(), view.ParseParams(r.URL.Query()).Shipped, offers)
	if err != nil {
		return fmt.Errorf("load repos: %w", err)
	}
	return writeView(w, r, page)
}

var repoName = regexp.MustCompile(`^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$`)

func validRepo(name string) bool {
	return repoName.MatchString(name) && !slices.ContainsFunc(strings.Split(name, "/"), func(seg string) bool {
		return seg == "." || seg == ".."
	})
}

func (s *Server) handleTrack(w http.ResponseWriter, r *http.Request) error {
	repo := strings.TrimSpace(r.FormValue("repo"))
	if err := repoParam(repo); err != nil {
		return err
	}
	seedPath := strings.TrimSpace(r.FormValue("seed_path"))
	if seedPath != "" && !filepath.IsAbs(seedPath) {
		return handlers.Errorf(http.StatusBadRequest, "seed path %q is not an absolute path", seedPath)
	}
	queued, err := s.reconcile.QueueTrack(r.Context(), repo, seedPath, s.clock.Now())
	if err != nil {
		return fmt.Errorf("queue track intent: %w", err)
	}
	if queued {
		s.nudge()
	}
	if wantsJSON(r) {
		return s.writeQueued(w, 0)
	}
	seeOther(w, r, view.RepoPath(repo))
	return nil
}

func (s *Server) handleRepoRefresh(w http.ResponseWriter, r *http.Request) error {
	repo := r.PathValue("owner") + "/" + r.PathValue("name")
	if err := repoParam(repo); err != nil {
		return err
	}
	queued, err := s.reconcile.QueueRepoRefresh(r.Context(), repo, s.clock.Now())
	if err != nil {
		return fmt.Errorf("queue repo refresh: %w", err)
	}
	if queued {
		s.nudge()
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) handleRepoSearch(w http.ResponseWriter, r *http.Request) error {
	query := r.URL.Query().Get("q")
	if strings.TrimSpace(query) == "" {
		return writeView(w, r, view.RepoSearch{})
	}
	search, err := s.searchRepos(r.Context(), query)
	if err != nil {
		return fmt.Errorf("search repos: %w", err)
	}
	return writeView(w, r, search)
}

func (s *Server) searchRepos(ctx context.Context, query string) (view.RepoSearch, error) {
	search := view.RepoSearch{Query: strings.TrimSpace(query)}
	pushable, err := s.pushable.get(ctx, s.clock.Now())
	if err != nil {
		search.SearchError = err.Error()
	}
	rows, err := s.view.SearchRepos(ctx, query, pushable)
	if err != nil {
		return view.RepoSearch{}, fmt.Errorf("search repos: %w", err)
	}
	search.Rows = rows
	return search, nil
}

func ticketByURL(tickets []reconcile.Ticket, ticketURL string) (reconcile.Ticket, bool) {
	for _, t := range tickets {
		if t.URL == ticketURL {
			return t, true
		}
	}
	return reconcile.Ticket{}, false
}

func (s *Server) handleImportFeature(w http.ResponseWriter, r *http.Request) error {
	feature, repo := r.PathValue("feature"), strings.TrimSpace(r.PostForm.Get("repo"))
	if repo != "" {
		if err := repoParam(repo); err != nil {
			return err
		}
	}
	id, err := s.reconcile.Queue(r.Context(), reconcile.VerbRequest{
		Ticket: feature, Verb: derive.VerbImport, Payload: repo, At: s.clock.Now(),
	})
	if err != nil {
		return fmt.Errorf("queue verb intent: %w", err)
	}
	s.nudge()
	if wantsJSON(r) {
		return s.writeQueued(w, id)
	}
	if repo != "" {
		seeOther(w, r, returnPath(r.PostForm.Get("return"), "/repos", "/repos"))
		return nil
	}
	seeOther(w, r, returnPath(r.FormValue("return"), "/", "/"))
	return nil
}

func (s *Server) importOffers(ctx context.Context) map[string][]view.ImportOffer {
	offers, err := s.loadImportOffers(ctx)
	if err != nil {
		s.logger.WarnContext(ctx, "list import offers", "err", err)
	}
	return offers
}

func (s *Server) loadImportOffers(ctx context.Context) (map[string][]view.ImportOffer, error) {
	obs, _, err := s.reconcile.LastObservation(ctx)
	if err != nil {
		return nil, fmt.Errorf("load last observation: %w", err)
	}
	tickets, err := s.reconcile.Tickets(ctx)
	if err != nil {
		return nil, fmt.Errorf("load tickets: %w", err)
	}
	found, err := s.repos.ImportOffers(ctx, obs.Settings, tickets)
	offers := make(map[string][]view.ImportOffer, len(found))
	for repo, list := range found {
		for _, o := range list {
			offers[repo] = append(offers[repo], view.ImportOffer(o))
		}
	}
	if err != nil {
		return offers, fmt.Errorf("list import offers: %w", err)
	}
	return offers, nil
}

func randomGroup() (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate launch group: %w", err)
	}
	return hex.EncodeToString(buf), nil
}
