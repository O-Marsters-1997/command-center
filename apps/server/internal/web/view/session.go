package view

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/git"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/harness"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/apperr"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/workflow"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/insights"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	rderive "github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/transcripts"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/settings"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/spend"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/viewkit"
)

// ErrSessionNotFound is returned when no tracked ticket matches the session route.
var ErrSessionNotFound = apperr.NotFound("no such session")

type VerbSection string

const (
	SectionRun    VerbSection = "run"
	SectionPR     VerbSection = "pr"
	SectionLaunch VerbSection = "launch"
	SectionDanger VerbSection = "danger"
)

type Confirm struct {
	Title  string           `json:"title"`
	Body   string           `json:"body"`
	Risk   []viewkit.Figure `json:"risk"`
	Action string           `json:"action"`
}

type TimelineEntry struct {
	At       string                       `json:"at"`
	Kind     string                       `json:"kind"`
	RunID    int64                        `json:"run_id"`
	Step     string                       `json:"step"`
	Round    int                          `json:"round"`
	Input    string                       `json:"input"`
	Verdict  string                       `json:"verdict"`
	Duration string                       `json:"duration"`
	Spend    option.Option[viewkit.Spend] `json:"spend"`
	Detail   string                       `json:"detail"`
}

type SessionPage struct {
	Timeline       []TimelineEntry               `json:"timeline"`
	Row            Row                           `json:"row"`
	Stack          Stack                         `json:"stack"`
	Ref            string                        `json:"ref"`
	Prompt         Prompt                        `json:"prompt"`
	Turns          []SessionTurn                 `json:"turns"`
	StreamPath     string                        `json:"stream_path"`
	Raw            bool                          `json:"raw"`
	RawLog         transcripts.RawLog            `json:"raw_log"`
	TranscriptPath string                        `json:"transcript_path"`
	RawPath        string                        `json:"raw_path"`
	ChangesPath    string                        `json:"changes_path"`
	ReviewFiles    int                           `json:"review_files"`
	InsightsPath   string                        `json:"insights_path"`
	InsightsOn     bool                          `json:"insights_on"`
	Insights       SessionInsights               `json:"insights"`
	Actions        []VerbButton                  `json:"actions"`
	Card           option.Option[NeedsCard]      `json:"card"`
	Review         bool                          `json:"review"`
	PRURL          string                        `json:"prurl"`
	WeekShare      string                        `json:"week_share"`
	Settled        option.Option[SettledSummary] `json:"settled"`

	PendingMessages []string                `json:"pending_messages"`
	Model           string                  `json:"model"`
	Models          []Choice                `json:"models"`
	Efforts         []Choice                `json:"efforts"`
	Effort          string                  `json:"effort"`
	Launched        option.Option[Age]      `json:"launched"`
	Steps           []StepCell              `json:"steps"`
	Selected        option.Option[StepCell] `json:"selected"`

	Empty          bool                   `json:"empty"`
	AgentRunning   bool                   `json:"agent_running"`
	AwaitingInput  bool                   `json:"awaiting_input"`
	FollowUp       bool                   `json:"follow_up"`
	FixCI          bool                   `json:"fix_ci"`
	HasLog         bool                   `json:"has_log"`
	Worked         transcripts.WorkedLine `json:"worked"`
	Machine        string                 `json:"machine"`
	ProtectedLinks []ProtectedLink        `json:"protected_links"`
	Copy           SessionCopy            `json:"copy"`
}

type CardTone string

const (
	ToneAttention CardTone = "attention"
	ToneFailed    CardTone = "failed"
	ToneQuiet     CardTone = "quiet"
)

type NeedsCard struct {
	Tone    CardTone `json:"tone"`
	Word    string   `json:"word"`
	Title   string   `json:"title"`
	Why     string   `json:"why"`
	Actions []Action `json:"actions"`
}

type Diffstat struct {
	Added   int `json:"added"`
	Deleted int `json:"deleted"`
}

func attachDiffstat(turns []SessionTurn, diffs []git.FileDiff) {
	if len(diffs) == 0 {
		return
	}
	var stat Diffstat
	for _, d := range diffs {
		stat.Added += d.Added
		stat.Deleted += d.Deleted
	}
	for i := len(turns) - 1; i >= 0; i-- {
		if card, ok := turns[i].Result.Get(); ok && card.Glyph == rderive.GlyphDone {
			card.Diffstat = option.Some(stat)
			turns[i].Result = option.Some(card)
			return
		}
	}
}

type ResultCard struct {
	Diffstat option.Option[Diffstat] `json:"diffstat"`
	RunID    int64                   `json:"run_id"`
	Glyph    rderive.GlyphWord       `json:"glyph"`
	Word     string                  `json:"word"`
	Worked   string                  `json:"worked"`
	Stats    []string                `json:"stats"`
	PRURL    string                  `json:"prurl"`
	PRLabel  string                  `json:"pr_label"`
}

var resultWords = map[rderive.GlyphWord]string{
	rderive.GlyphDone:      "Done",
	rderive.GlyphAttention: "Asked",
	rderive.GlyphFailed:    "Failed",
}

func buildCard(row Row) option.Option[NeedsCard] {
	card := NeedsCard{Word: row.Label, Why: cmp.Or(row.Detail, row.Question), Actions: []Action{}}
	switch {
	case row.Glyph == rderive.GlyphFailed:
		card.Tone, card.Title = ToneFailed, "This run failed"
	case row.Glyph == rderive.GlyphAttention:
		card.Tone, card.Title = ToneAttention, "Needs you"
	case row.AwaitingInput():
		card.Tone, card.Title = ToneQuiet, "The agent asked a question"
	default:
		return option.None[NeedsCard]()
	}
	for _, b := range row.Buttons {
		if b.Available && b.Section == SectionRun {
			action := Action{Label: actionLabel(b.Verb), Verb: b.Verb, Primary: len(card.Actions) == 0}
			card.Actions = append(card.Actions, action)
		}
	}
	return option.Some(card)
}

func resultOf(row Row, r reconcile.SessionRun, live bool, week spend.Factor) option.Option[ResultCard] {
	m, ok := r.Metrics.Get()
	if !ok || live {
		return option.None[ResultCard]()
	}
	calls := 0
	for _, n := range m.Tools {
		calls += n
	}
	worked := "Worked"
	if wall, ok := m.Wall.Get(); ok {
		worked = "Worked for " + transcripts.FormatShort(wall)
	}
	stats := []string{strconv.Itoa(calls) + " tool calls"}
	if s, ok := spendIfAny(r.Cost.UnwrapOr(0), week).Get(); ok {
		stats = append(stats, s.Line())
	}
	label := ""
	if row.PRNumber > 0 {
		label = "#" + strconv.Itoa(row.PRNumber)
	}
	glyph := rderive.GlyphFailed
	if outcome, err := rderive.ParseOutcome(r.Outcome); err == nil {
		glyph = outcome.Glyph()
	}
	return option.Some(ResultCard{
		Diffstat: option.None[Diffstat](), RunID: r.ID, Glyph: glyph, Word: resultWords[glyph],
		Worked: worked, Stats: stats, PRURL: row.PRURL, PRLabel: label,
	})
}

type StepCell struct {
	Step    string            `json:"step"`
	Round   int               `json:"round"`
	Glyph   rderive.GlyphWord `json:"glyph"`
	Model   string            `json:"model"`
	Wall    string            `json:"wall"`
	PctWeek float64           `json:"pct_week"`
	Turns   int               `json:"turns"`
	Live    bool              `json:"live"`
	RunID   rderive.RunID     `json:"run_id"`
}

const fixStep reconcile.StepName = "fix"

type stepInputs struct {
	live   option.Option[transcripts.WorkedSummary]
	alive  bool
	factor float64
	pick   rderive.RunID
}

func buildSteps(runs []reconcile.SessionRun, in stepInputs) ([]StepCell, option.Option[StepCell]) {
	cells := make([]StepCell, len(runs))
	fixes := 0
	for i, r := range runs {
		cell := StepCell{Step: string(r.Step), Model: r.Model, RunID: rderive.RunID(r.ID), Glyph: rderive.GlyphPending}
		if r.Step == fixStep {
			fixes++
			cell.Round = fixes
		}
		switch outcome, err := rderive.ParseOutcome(r.Outcome); {
		case i == len(runs)-1 && in.alive:
			cell.Glyph, cell.Live = rderive.GlyphRunning, true
			if in.live.IsSome() {
				cell.Wall, cell.Turns = in.live.Unwrap().Wall, in.live.Unwrap().Turns
			}
		case err == nil:
			cell.Glyph = outcome.Glyph()
		}
		if r.Metrics.IsSome() && !cell.Live {
			m := r.Metrics.Unwrap()
			cell.Turns = m.Turns
			if m.Wall.IsSome() {
				cell.Wall = transcripts.FormatShort(m.Wall.Unwrap())
			}
		}
		if r.Cost.IsSome() {
			cell.PctWeek = spend.PctWeek(r.Cost.Unwrap(), in.factor)
		}
		cells[i] = cell
	}
	if len(cells) == 0 {
		return nil, option.None[StepCell]()
	}
	selected := cells[len(cells)-1]
	if i := slices.IndexFunc(cells, func(c StepCell) bool { return c.RunID == in.pick }); i >= 0 {
		selected = cells[i]
	}
	return cells, option.Some(selected)
}

type SessionTurn struct {
	Run     string                    `json:"run"`
	You     string                    `json:"you"`
	YouAt   string                    `json:"you_at"`
	Log     transcripts.LogDetail     `json:"log"`
	Ask     string                    `json:"ask"`
	Result  option.Option[ResultCard] `json:"result"`
	Live    bool                      `json:"live"`
	Expired bool                      `json:"expired"`
}

type Prompt struct {
	Text string `json:"text"`
	Lead string `json:"lead"`
	Kept bool   `json:"kept"`
	At   string `json:"at"`
}

func startStamp(run reconcile.SessionRun) string {
	started, ok := run.Started.Get()
	if !ok {
		return ""
	}
	return started.UTC().Format(time.RFC3339)
}

type SessionRef struct {
	Owner string        `json:"owner"`
	Name  string        `json:"name"`
	N     string        `json:"n"`
	Run   rderive.RunID `json:"run"`
}

func ParseSessionRef(ticketURL rderive.TicketURL) (SessionRef, error) {
	parts := strings.Split(strings.TrimSuffix(string(ticketURL), "/"), "/")
	if len(parts) < 5 || parts[len(parts)-2] != "issues" {
		return SessionRef{}, fmt.Errorf("parse session ref %q: not an owner/name/issues/n URL", ticketURL)
	}
	return SessionRef{Owner: parts[len(parts)-4], Name: parts[len(parts)-3], N: parts[len(parts)-1]}, nil
}

func (r SessionRef) Path() string {
	return "/s/" + r.Owner + "/" + r.Name + "/" + r.N
}

func (r *Reader) Session(
	ctx context.Context, now time.Time, ref SessionRef, raw option.Option[transcripts.RawFilter],
) (SessionPage, error) {
	board, row, settled, err := r.readSessionRow(ctx, now, ref)
	if err != nil {
		return SessionPage{}, err
	}
	ticketURL := row.URL
	summary := option.None[SettledSummary]()
	if s, ok := settled.Get(); ok {
		summary = option.Some(settledSummary(s, now, board.week))
	}

	intents, err := r.reconcile.PendingIntents(ctx, rderive.VerbFollowUp)
	if err != nil {
		return SessionPage{}, fmt.Errorf("load pending verb intents: %w", err)
	}
	var pendingMessages []string
	for _, intent := range intents {
		if string(intent.Ticket) == ticketURL {
			pendingMessages = append(pendingMessages, reconcile.DecodeFollowUpPayload(intent.Payload).Message)
		}
	}
	entry, _ := board.snap.Entry(rderive.TicketURL(ticketURL))
	follow, err := r.followUpDefaults(ctx, entry)
	if err != nil {
		return SessionPage{}, err
	}
	models := config.AgentModels()
	if !slices.Contains(models, follow.Model) {
		models = append(models, follow.Model)
	}

	self := ref.Path()
	actions := slices.Clone(row.Buttons)
	for i := range actions {
		actions[i].Label = actionLabel(actions[i].Verb)
	}
	runs, err := r.reconcile.SessionRunsForTicket(ctx, ticketURL)
	if err != nil {
		return SessionPage{}, fmt.Errorf("load session runs for ticket: %w", err)
	}
	var records []reconcile.Event
	err = r.reconcile.EachTicketEvent(ctx, ticketURL, 0, func(e reconcile.Event) error {
		records = append(records, e)
		return nil
	})
	if err != nil {
		return SessionPage{}, fmt.Errorf("load ticket events: %w", err)
	}
	traceRuns, err := r.reconcile.TraceRuns(ctx, ticketURL)
	if err != nil {
		return SessionPage{}, fmt.Errorf("load trace runs: %w", err)
	}
	current := transcripts.LogSource{
		Path: row.LogPath, Streaming: row.Alive, TicketURL: ticketURL, Records: records, Checks: row.Checks,
	}
	row.Log = transcripts.BuildLogDetail(r.logs, current, transcripts.LogAll)
	if len(runs) > 0 && row.Log.PhaseCount == 0 {
		if line, summary, ok := transcripts.StoredWorked(runs[len(runs)-1].Metrics); ok {
			row.Log.Worked, row.Log.Summary = line, summary
		}
	}
	worked := option.None[transcripts.WorkedSummary]()
	if row.Log.Worked.Label != "" {
		worked = option.Some(row.Log.Summary)
	}
	turns := []SessionTurn{{Log: row.Log}}
	if raw.IsNone() {
		turns = buildTurns(r.logs, row, runs, board.week)
	}
	steps, selected := buildSteps(runs, stepInputs{
		live: worked, alive: row.Alive, factor: board.week.Value, pick: ref.Run,
	})
	picked := slices.IndexFunc(runs, func(run reconcile.SessionRun) bool { return rderive.RunID(run.ID) == ref.Run })
	if picked >= 0 && raw.IsNone() {
		turns = turns[picked : picked+1]
	}
	streamPath := markTurns(turns, row.State == rderive.Running && settled.IsNone(), settled)
	promptLog := row.LogPath
	if len(runs) > 0 {
		promptLog = runs[0].LogPath
	}
	prompt, err := readPrompt(promptLog)
	if err != nil {
		return SessionPage{}, fmt.Errorf("read prompt: %w", err)
	}
	if !prompt.Kept && len(runs) > 0 && runs[0].Prompt != "" {
		prompt = keptPrompt(runs[0].Prompt)
	}
	if len(runs) > 0 {
		prompt.At = startStamp(runs[0])
	}
	var rawLog transcripts.RawLog
	if filter, ok := raw.Get(); ok {
		if rawLog, err = transcripts.ReadRaw(r.logs, row.LogPath, filter); err != nil {
			return SessionPage{}, fmt.Errorf("load raw log: %w", err)
		}
	}
	launched := option.None[Age]()
	if row.Feature != "" {
		at, err := r.reconcile.FeatureFirstLaunch(ctx, row.Feature)
		switch {
		case err == nil:
			launched = option.Some(relative(now, at))
		case !errors.Is(err, reconcile.ErrNotFound):
			return SessionPage{}, fmt.Errorf("load feature first launch: %w", err)
		}
	}
	reviewFiles := 0
	if changes, err := r.loadChanges(ctx, now, ref); err == nil {
		reviewFiles = len(changes.diffs)
		if picked < 0 {
			attachDiffstat(turns, changes.diffs)
		}
	}
	machine, err := os.Hostname()
	if err != nil {
		machine = ""
	}
	return SessionPage{
		Machine:        machine,
		Settled:        summary,
		Timeline:       timeline(buildTrace(ticketURL, traceRuns, records).Entries, board.week),
		Launched:       launched,
		Steps:          steps,
		Selected:       selected,
		Turns:          turns,
		StreamPath:     streamPath,
		Actions:        actions,
		Empty:          !slices.ContainsFunc(turns, func(t SessionTurn) bool { return len(t.Log.Phases) > 0 }),
		AgentRunning:   row.State == rderive.Running,
		AwaitingInput:  row.AwaitingInput(),
		FollowUp:       row.FollowUpAvailable(),
		FixCI:          row.FixCI(),
		HasLog:         row.LogPath != "",
		Worked:         row.Log.Worked,
		ProtectedLinks: row.ProtectedLinks(),
		Card:           buildCard(row),
		Copy:           sessionCopy(row.State == rderive.Running, row.AwaitingInput()),
		PRURL:          row.PRURL,
		WeekShare:      weekShare(row.Spend),
		Row:            row,
		Stack:          buildStack(board, row),
		Ref:            ticketRef(ticketURL),
		Prompt:         prompt,
		Raw:            raw.IsSome(),
		RawLog:         rawLog,
		TranscriptPath: self,
		RawPath:        self + "?log=raw",
		ChangesPath:    self + "/changes",
		ReviewFiles:    reviewFiles,
		InsightsPath:   self + "?log=insights",

		PendingMessages: pendingMessages,
		Model:           follow.Model,
		Models:          modelChoices(models),
		Efforts:         effortChoices(),
		Effort:          string(follow.Effort),
	}, nil
}

func (r *Reader) followUpDefaults(ctx context.Context, entry rderive.Entry) (settings.FollowUp, error) {
	owner, err := r.reconcile.OwnerSettings(ctx)
	if err != nil {
		return settings.FollowUp{}, fmt.Errorf("load owner settings: %w", err)
	}
	revisions, err := r.reconcile.WorkflowRevisions(ctx, []workflow.Ref{entry.Workflow})
	if err != nil {
		return settings.FollowUp{}, fmt.Errorf("load follow-up workflow: %w", err)
	}
	w := revisions[entry.Workflow]
	var step workflow.Step
	if i := slices.IndexFunc(w.Steps, func(s workflow.Step) bool { return s.Name == w.Messages }); i >= 0 {
		step = w.Steps[i]
	}
	chosen := step.Resolve(workflow.AgentChoice{}, entry.Ticket.Choices, entry.Ticket.Choice)
	defaults := owner.FollowUp()
	return settings.FollowUp{
		Model:  cmp.Or(chosen.Model, defaults.Model),
		Effort: chosen.Effort.UnwrapOr(defaults.Effort),
	}, nil
}

func weekShare(s option.Option[viewkit.Spend]) string {
	if v, ok := s.Get(); ok {
		return v.Line()
	}
	return ""
}

type StageTime struct {
	Name string `json:"name"`
	Time string `json:"time"`
}

type SessionInsights struct {
	Report     insights.TicketReport `json:"-"`
	Figures    []viewkit.Figure      `json:"figures"`
	ChartSrc   string                `json:"chart_src"`
	Spent      bool                  `json:"spent"`
	Tools      []ToolBar             `json:"tools"`
	ToolCalls  int                   `json:"tool_calls"`
	Stages     []insights.StageRow   `json:"stages"`
	StageTimes []StageTime           `json:"stage_times"`
	Runs       []RunRow              `json:"runs"`
}

type RunRow struct {
	ID         int64                        `json:"id"`
	Step       string                       `json:"step"`
	Start      string                       `json:"start"`
	Duration   string                       `json:"duration"`
	Tokens     string                       `json:"tokens"`
	Spend      option.Option[viewkit.Spend] `json:"spend"`
	Outcome    string                       `json:"outcome"`
	Glyph      rderive.GlyphWord            `json:"glyph"`
	RunGroup   string                       `json:"run_group"`
	ToolCalls  int                          `json:"tool_calls"`
	Mix        string                       `json:"mix"`
	LogExpired bool                         `json:"log_expired"`
}

type ToolBar struct {
	Name  string `json:"name"`
	Calls int    `json:"calls"`
	Pct   int    `json:"pct"`
}

func (r *Reader) SessionInsights(ctx context.Context, now time.Time, ref SessionRef) (SessionInsights, error) {
	board, row, settled, err := r.readSessionRow(ctx, now, ref)
	if err != nil {
		return SessionInsights{}, err
	}
	report, err := r.insights.Ticket(ctx, row.URL, board.week)
	if err != nil {
		return SessionInsights{}, fmt.Errorf("load ticket insights: %w", err)
	}
	tab := SessionInsights{
		Report: report, Figures: ticketFigures(report, board.week), ChartSrc: "/api" + ref.Path() + "/insights/chart",
		Spent: len(report.Cumulative) > 0,
	}
	tab.Tools, tab.Stages, tab.Runs = tab.ToolBars(), tab.StageRows(), tab.RunRows(board.week)
	tab.StageTimes = tab.StageTimeRows()
	for _, t := range report.Tools {
		tab.ToolCalls += t.Calls
	}
	if s, ok := settled.Get(); ok && s.LogsExpired {
		for i := range tab.Runs {
			tab.Runs[i].LogExpired = true
		}
	}
	return tab, nil
}

func ticketFigures(r insights.TicketReport, week spend.Factor) []viewkit.Figure {
	suffix := ""
	if !r.Merged {
		suffix = " so far"
	}
	launch, pushes := "—", "—"
	if d, ok := r.LaunchToMerge.Get(); ok {
		launch = insights.FormatMetric(insights.MetricWall, d.Seconds())
	}
	if n, ok := r.PushesToGreen.Get(); ok {
		pushes = strconv.Itoa(n)
	}
	return []viewkit.Figure{
		{Label: "Launch to merge", Value: launch},
		{Label: "Agents working" + suffix, Value: insights.FormatMetric(insights.MetricWall, r.AgentsWorking.Seconds())},
		{Label: "Tokens" + suffix, Value: insights.FormatMetric(insights.MetricTokens, float64(r.Tokens))},
		{Label: "Spend" + suffix, Value: viewkit.SpendOf(r.CostUSD, week).Line()},
		{Label: "Tool calls" + suffix, Value: strconv.Itoa(r.ToolCalls)},
		{Label: "Pushes to green" + suffix, Value: pushes},
	}
}

func (s SessionInsights) ToolBars() []ToolBar {
	if len(s.Report.Tools) == 0 || s.Report.Tools[0].Calls == 0 {
		return nil
	}
	bars := make([]ToolBar, len(s.Report.Tools))
	for i, t := range s.Report.Tools {
		bars[i] = ToolBar{Name: t.Name, Calls: t.Calls, Pct: t.Calls * 100 / s.Report.Tools[0].Calls}
	}
	return bars
}

func (s SessionInsights) StageTimeRows() []StageTime {
	rows := []StageTime{}
	byName := map[string]time.Duration{}
	for _, run := range s.Report.Runs {
		if run.StartedAt.IsZero() || run.EndedAt.IsZero() {
			continue
		}
		name := cmp.Or(run.Step, run.Kind)
		if _, seen := byName[name]; !seen {
			rows = append(rows, StageTime{Name: name})
		}
		byName[name] += run.EndedAt.Sub(run.StartedAt)
	}
	for i := range rows {
		rows[i].Time = insights.FormatMetric(insights.MetricWall, byName[rows[i].Name].Seconds())
	}
	return rows
}

func (s SessionInsights) StageRows() []insights.StageRow { return insights.StageRows(s.Report.Stages) }

func (s SessionInsights) RunRows(week spend.Factor) []RunRow {
	rows := make([]RunRow, len(s.Report.Runs))
	multiTurn := slices.ContainsFunc(s.Report.Runs, func(r insights.RunFact) bool {
		return r.Kind == string(rderive.RunKindFollowUp)
	})
	turn := 1
	for i, run := range s.Report.Runs {
		row := RunRow{
			ID: run.ID, Step: cmp.Or(run.Step, run.Kind), Start: "—", Duration: "—",
			Tokens:  insights.FormatMetric(insights.MetricTokens, float64(run.Tokens)),
			Spend:   spendIfAny(run.WeightUSD, week),
			Outcome: cmp.Or(run.Outcome, "running"),
			Glyph:   rderive.GlyphRunning,
		}
		if run.Outcome != "" {
			row.Glyph = rderive.GlyphFailed
			if outcome, err := rderive.ParseOutcome(run.Outcome); err == nil {
				row.Glyph = outcome.Glyph()
			}
		}
		if i > 0 && run.Kind == string(rderive.RunKindFollowUp) {
			turn++
		}
		if multiTurn {
			row.RunGroup = "Run " + strconv.Itoa(turn)
		}
		if !run.StartedAt.IsZero() {
			row.Start = run.StartedAt.UTC().Format("2 Jan 15:04")
			if !run.EndedAt.IsZero() {
				row.Duration = insights.FormatMetric(insights.MetricWall, run.EndedAt.Sub(run.StartedAt).Seconds())
			}
		}
		names := slices.Sorted(maps.Keys(run.Tools))
		parts := make([]string, len(names))
		for j, name := range names {
			parts[j] = fmt.Sprintf("%s %d", name, run.Tools[name])
			row.ToolCalls += run.Tools[name]
		}
		row.Mix = strings.Join(parts, ", ")
		rows[i] = row
	}
	return rows
}

func markTurns(turns []SessionTurn, running bool, settled option.Option[reconcile.SettledTicket]) string {
	streamPath := ""
	for i := range turns {
		turns[i].Live = running && i == len(turns)-1
		if s, ok := settled.Get(); ok {
			turns[i].Expired = s.LogsExpired && turns[i].Result.IsSome()
		}
		if p := turns[i].Log.StreamPath; p != "" {
			streamPath = p
		}
	}
	return streamPath
}

func buildTurns(logs harness.Logs, row Row, runs []reconcile.SessionRun, week spend.Factor) []SessionTurn {
	if len(runs) < 2 {
		turn := SessionTurn{Log: row.Log, Ask: row.Question}
		if len(runs) == 1 {
			turn.Result = resultOf(row, runs[0], row.Alive, week)
		}
		return []SessionTurn{turn}
	}
	turns := make([]SessionTurn, len(runs))
	for i, run := range runs {
		turns[i].Run = "Run " + strconv.Itoa(i+1)
		turns[i].Result = resultOf(row, run, i == len(runs)-1 && row.Alive, week)
		turns[i].Log = row.Log
		turns[i].Ask = run.Question
		if i != len(runs)-1 || run.LogPath != row.LogPath {
			src := transcripts.LogSource{Path: run.LogPath, TicketURL: row.URL}
			turns[i].Log = transcripts.BuildLogDetail(logs, src, transcripts.LogAll)
			turns[i].Log.StreamPath = ""
		}
		if i > 0 {
			turns[i].You = run.Message
			turns[i].YouAt = startStamp(run)
		}
	}
	return turns
}

func readPrompt(logPath string) (Prompt, error) {
	if logPath == "" {
		return Prompt{}, nil
	}
	data, err := os.ReadFile(strings.TrimSuffix(logPath, path.Ext(logPath)) + ".prompt")
	if errors.Is(err, fs.ErrNotExist) {
		return Prompt{}, nil
	}
	if err != nil {
		return Prompt{}, fmt.Errorf("read prompt for %s: %w", logPath, err)
	}
	return keptPrompt(string(data)), nil
}

const leadWords = 10

func keptPrompt(text string) Prompt {
	var words []string
	for line := range strings.Lines(text) {
		if words = strings.Fields(line); len(words) > 0 {
			break
		}
	}
	lead := strings.Join(words[:min(len(words), leadWords)], " ")
	if len(words) > leadWords {
		lead += "…"
	}
	return Prompt{Text: text, Lead: lead, Kept: true}
}
