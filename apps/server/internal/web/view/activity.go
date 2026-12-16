package view

import (
	"cmp"
	"context"
	"fmt"
	"net/url"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/memory"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/viewkit"
)

const (
	activityPageSize  = 25
	activityRetention = 30 * 24 * time.Hour
)

type ActivityRange string

const (
	RangeAny   ActivityRange = ""
	RangeToday ActivityRange = "today"
	Range7d    ActivityRange = "7d"
	Range30d   ActivityRange = "30d"
)

func (r ActivityRange) since(now time.Time) time.Time {
	switch r {
	case RangeToday:
		y, m, d := now.Date()
		return time.Date(y, m, d, 0, 0, 0, 0, now.Location())
	case Range7d:
		return now.AddDate(0, 0, -7)
	case Range30d:
		return now.Add(-activityRetention)
	case RangeAny:
	}
	return time.Time{}
}

type ActivityParams struct {
	Query   string               `json:"query"`
	Outcome derive.IntentOutcome `json:"outcome"`
	Verb    derive.Verb          `json:"verb"`
	Project string               `json:"project"`
	Feature string               `json:"feature"`
	Range   ActivityRange        `json:"range"`
	Page    int                  `json:"page"`
}

func ParseActivityParams(q url.Values, rail Params) ActivityParams {
	p := ActivityParams{
		Query: strings.TrimSpace(q.Get("q")), Project: rail.Project, Feature: rail.Feature, Page: 1, Range: Range30d,
	}
	switch o := derive.IntentOutcome(q.Get("outcome")); o {
	case derive.IntentDone, derive.IntentFailed, derive.IntentWithdrawn, derive.IntentAttention:
		p.Outcome = o
	case derive.IntentInProgress:
	}
	if verb := derive.Verb(q.Get("verb")); slices.Contains(derive.ReportedVerbs(), verb) {
		p.Verb = verb
	} else if verb, err := derive.ParseVerb(q.Get("verb")); err == nil {
		p.Verb = verb
	}
	if q.Has("project") {
		p.Project = q.Get("project")
	}
	if q.Has("feature") {
		p.Feature = q.Get("feature")
	}
	switch r := ActivityRange(q.Get("range")); r {
	case RangeToday, Range7d:
		p.Range = r
	case RangeAny, Range30d:
	}
	if n, err := strconv.Atoi(q.Get("page")); err == nil && n > 1 {
		p.Page = n
	}
	return p
}

func (p ActivityParams) Filtered() bool {
	return p.Query != "" || p.Outcome != derive.IntentInProgress || p.Verb != derive.VerbUnknown ||
		p.Project != "" || p.Feature != "" || p.Range != Range30d
}

func (p ActivityParams) Encode() string {
	q := url.Values{}
	for k, v := range map[string]string{
		"q": p.Query, "outcome": string(p.Outcome), "verb": string(p.Verb),
		"project": p.Project, "feature": p.Feature, "range": string(p.Range),
	} {
		if v != "" {
			q.Set(k, v)
		}
	}
	if p.Range == Range30d {
		q.Del("range")
	}
	if p.Page > 1 {
		q.Set("page", strconv.Itoa(p.Page))
	}
	return q.Encode()
}

func (p ActivityParams) pagePath(page int) string {
	p.Page = page
	return withQuery("/activity", p.Encode())
}

type ActivityPage struct {
	Chrome    `tstype:",extends"`
	Params    ActivityParams                    `json:"params"`
	Counts    map[derive.IntentOutcome]int      `json:"counts"`
	Days      []ActivityDay                     `json:"days"`
	Total     int                               `json:"total"`
	Page      int                               `json:"page"`
	Pages     int                               `json:"pages"`
	Verbs     []derive.Verb                     `json:"verbs"`
	Empty     option.Option[viewkit.EmptyState] `json:"empty"`
	Tabs      []ActivityTab                     `json:"tabs"`
	Features  []string                          `json:"features"`
	Projects  []string                          `json:"projects"`
	ReadError string                            `json:"read_error"`
	First     int                               `json:"first"`
	Last      int                               `json:"last"`
	NewerPath string                            `json:"newer_path"`
	OlderPath string                            `json:"older_path"`
	ClearPath string                            `json:"clear_path"`
	Filtered  bool                              `json:"filtered"`

	Sub               string                `json:"sub"`
	SearchPlaceholder string                `json:"search_placeholder"`
	Ranges            []ActivityRangeOption `json:"ranges"`
	OlderNote         string                `json:"older_note"`
	Progress          ActivityProgress      `json:"progress"`
}

type ActivityRangeOption struct {
	Value ActivityRange `json:"value"`
	Label string        `json:"label"`
}

type ActivityProgress struct {
	Title string `json:"title"`
	Count int    `json:"count"`
	Aside string `json:"aside"`
	Empty string `json:"empty"`
}

var activityRanges = []ActivityRangeOption{
	{Value: RangeToday, Label: "Today"},
	{Value: Range7d, Label: "7 days"},
	{Value: Range30d, Label: "30 days"},
}

func (p ActivityPage) all() int {
	return p.Counts[derive.IntentDone] + p.Counts[derive.IntentFailed] + p.Counts[derive.IntentWithdrawn] +
		p.Counts[derive.IntentAttention]
}

func (p ActivityPage) newerPath() string {
	if p.Page <= 1 {
		return ""
	}
	return p.Params.pagePath(p.Page - 1)
}

func (p ActivityPage) olderPath() string {
	if p.Page >= p.Pages {
		return ""
	}
	return p.Params.pagePath(p.Page + 1)
}

type ActivityTab struct {
	Label   string               `json:"label"`
	Value   derive.IntentOutcome `json:"value"`
	Glyph   derive.GlyphWord     `json:"glyph"`
	Count   int                  `json:"count"`
	Current bool                 `json:"current"`
}

var activityOutcomes = []ActivityTab{
	{Label: "Done", Value: derive.IntentDone, Glyph: derive.GlyphDone},
	{Label: "Failed", Value: derive.IntentFailed, Glyph: derive.GlyphFailed},
	{Label: "Withdrawn", Value: derive.IntentWithdrawn, Glyph: derive.GlyphPending},
	{Label: "Needs you", Value: derive.IntentAttention, Glyph: derive.GlyphAttention},
}

func tallies(counts map[derive.IntentOutcome]int) []ActivityTab {
	tabs := slices.Clone(activityOutcomes)
	for i := range tabs {
		tabs[i].Count = counts[tabs[i].Value]
	}
	return tabs
}

func (p ActivityPage) tabs() []ActivityTab {
	all := ActivityTab{Label: "All", Count: p.all(), Glyph: derive.GlyphPending}
	tabs := append([]ActivityTab{all}, tallies(p.Counts)...)
	for i := range tabs {
		tabs[i].Current = tabs[i].Value == p.Params.Outcome
	}
	return tabs
}

type ActivityDay struct {
	Key     string                       `json:"key"`
	Label   string                       `json:"label"`
	Sub     string                       `json:"sub"`
	Counts  map[derive.IntentOutcome]int `json:"counts"`
	Tallies []ActivityTab                `json:"tallies"`
	Rows    []ActivityRow                `json:"rows"`
}

type ActivityRow struct {
	ID           int64                `json:"id"`
	Queued       time.Time            `json:"queued"`
	Glyph        derive.GlyphWord     `json:"glyph"`
	Action       string               `json:"action"`
	Auto         bool                 `json:"auto"`
	Ref          string               `json:"ref"`
	Title        string               `json:"title"`
	Feature      string               `json:"feature"`
	Outcome      derive.IntentOutcome `json:"outcome"`
	Detail       string               `json:"detail"`
	FeaturePath  string               `json:"feature_path"`
	OutcomeLabel string               `json:"outcome_label"`
	Duration     string               `json:"duration"`
	Trail        []ActivityStep       `json:"trail"`
	Session      string               `json:"session"`
	PeakNote     string               `json:"peak_note"`
	PeakHeavy    bool                 `json:"peak_heavy"`
}

type ActivityStep struct {
	Phase   derive.IntentPhase   `json:"phase"`
	Outcome derive.IntentOutcome `json:"outcome"`
	Offset  string               `json:"offset"`
}

func (r ActivityRow) WithPeak(peak option.Option[memory.RunPeak]) ActivityRow {
	p, ok := peak.Get()
	if !ok {
		return r
	}
	r.PeakNote = fmt.Sprintf("Peak memory %.1f GB", float64(p.RSS)/1e9)
	r.PeakHeavy = p.Heavy()
	return r
}

func trailOf(queued time.Time, steps []derive.IntentStep) []ActivityStep {
	trail := make([]ActivityStep, len(steps))
	for i, s := range steps {
		trail[i] = ActivityStep{
			Phase: s.Phase, Outcome: s.Outcome, Offset: "+" + s.At.Sub(queued).Round(time.Second).String(),
		}
	}
	return trail
}

func (r ActivityRow) matches(p ActivityParams, now time.Time) bool {
	if r.Queued.Before(p.Range.since(now)) || (p.Verb != derive.VerbUnknown && r.Action != string(p.Verb)) {
		return false
	}
	if p.Query == "" {
		return true
	}
	needle := strings.ToLower(p.Query)
	for _, field := range []string{r.Ref, r.Title, r.Feature, r.Detail} {
		if strings.Contains(strings.ToLower(field), needle) {
			return true
		}
	}
	return false
}

func NewActivityPage(
	chrome Chrome, p ActivityParams, rows []ActivityRow, features []string, now time.Time,
) ActivityPage {
	page := ActivityPage{Chrome: chrome, Params: p, Counts: map[derive.IntentOutcome]int{},
		Features: slices.Concat([]string{}, features), Projects: []string{}, Verbs: derive.ReportedVerbs()}
	var matched []ActivityRow
	for _, r := range rows {
		if !slices.Contains(page.Verbs, derive.Verb(r.Action)) {
			page.Verbs = append(page.Verbs, derive.Verb(r.Action))
		}
		if !r.matches(p, now) {
			continue
		}
		page.Counts[r.Outcome]++
		if p.Outcome == derive.IntentInProgress || r.Outcome == p.Outcome {
			matched = append(matched, r)
		}
	}
	slices.Sort(page.Verbs)
	page.Total = len(matched)
	page.Pages = max(1, (page.Total+activityPageSize-1)/activityPageSize)
	page.Page = min(p.Page, page.Pages)
	page.Params.Page = page.Page
	lo := (page.Page - 1) * activityPageSize
	page.Days = groupDays(matched[lo:min(lo+activityPageSize, len(matched))], now)
	page.ClearPath = withQuery("/activity", Params{Project: chrome.ProjectScope}.Query())
	if page.Total == 0 {
		page.Empty = activityConsole(p, page.ClearPath)
	}
	page.Tabs = page.tabs()
	page.First = min((page.Page-1)*activityPageSize+1, page.Total)
	page.Last = min(page.Page*activityPageSize, page.Total)
	page.NewerPath, page.OlderPath = page.newerPath(), page.olderPath()
	page.Filtered = p.Filtered()
	page.Sub = "What was asked of command centre and how it ended, over the last 30 days."
	page.SearchPlaceholder = "Search ref, title, feature or detail"
	page.Ranges = activityRanges
	page.OlderNote = fmt.Sprintf(
		"Showing %d of %d. Older activity loads %d at a time.", page.Last, page.Total, activityPageSize,
	)
	page.Progress = ActivityProgress{Title: "In progress", Count: len(chrome.Tray.InProgress),
		Aside: "The loop acts on its next tick",
		Empty: "Nothing in progress. Verbs you queue show here until the loop acts on them."}
	return page
}

func groupDays(rows []ActivityRow, now time.Time) []ActivityDay {
	days := []ActivityDay{}
	for _, r := range rows {
		local := r.Queued.In(now.Location())
		key := local.Format(time.DateOnly)
		if len(days) == 0 || days[len(days)-1].Key != key {
			label, sub := dayLabel(local, now)
			days = append(days, ActivityDay{Key: key, Label: label, Sub: sub, Counts: map[derive.IntentOutcome]int{}})
		}
		day := &days[len(days)-1]
		day.Rows = append(day.Rows, r)
		day.Counts[r.Outcome]++
	}
	for i := range days {
		days[i].Tallies = tallies(days[i].Counts)
	}
	return days
}

func dayLabel(day, now time.Time) (label, sub string) {
	switch day.Format(time.DateOnly) {
	case now.Format(time.DateOnly):
		return "Today", day.Format("Monday 2 January")
	case now.AddDate(0, 0, -1).Format(time.DateOnly):
		return "Yesterday", day.Format("Monday 2 January")
	}
	return day.Format("Mon 2 Jan"), ""
}

func (r *Reader) ActivityPage(ctx context.Context, now time.Time, q url.Values) (ActivityPage, error) {
	params := ParseActivityParams(q, ParseParams(q))
	f, err := r.loadFrame(ctx, now, Params{Project: params.Project, Feature: params.Feature})
	if err != nil {
		return ActivityPage{}, fmt.Errorf("load frame: %w", err)
	}
	params.Project, params.Feature = f.params.Project, f.params.Feature
	chrome := f.chrome
	chrome.setCurrent("")
	chrome.titled("Activity")
	chrome.Crumbs = []Crumb{{Label: "Activity"}}
	titled := map[derive.TicketURL]string{}
	for _, row := range f.rows {
		titled[derive.TicketURL(row.URL)] = row.Title
	}
	for i, item := range chrome.Tray.InProgress {
		chrome.Tray.InProgress[i].Title = titled[derive.TicketURL(item.Ticket)]
	}
	records, err := r.reconcile.IntentHistory(ctx, now.Add(-activityRetention))
	if err != nil {
		page := NewActivityPage(chrome, params, nil, nil, now)
		page.ReadError = fmt.Sprintf("Could not load activity: %v", err)
		return page, nil
	}
	tickets := make(map[derive.TicketURL]Row, len(f.rows))
	for _, row := range f.rows {
		tickets[derive.TicketURL(row.URL)] = row
	}
	var rows []ActivityRow
	var runIDs []int64
	runOf := map[int64]int64{}
	for _, rec := range records {
		ticket, known := tickets[rec.Ticket]
		outsideProject := params.Project != "" && ticket.Project != params.Project
		outsideFeature := params.Feature != "" && ticket.Feature != params.Feature
		if outsideProject || outsideFeature {
			continue
		}
		run, err := r.intentRun(ctx, rec, f.in.Runs)
		if err != nil {
			return ActivityPage{}, err
		}
		st := derive.StatusOf(rec, run, now)
		if st.Phase != derive.PhaseFinished || st.Outcome == derive.IntentInProgress {
			continue
		}
		row := ActivityRow{
			ID: rec.ID, Queued: rec.At, Glyph: st.Glyph, Action: string(rec.Verb), Auto: rec.QueuedBy == derive.QueuedByLoop,
			Ref: ticketRef(string(rec.Ticket)), Outcome: st.Outcome, Detail: st.Detail, Trail: trailOf(rec.At, derive.Trail(st)),
			Duration: "0s", OutcomeLabel: titleCase(string(st.Outcome)),
		}
		if known {
			row.Ref, row.Title, row.Feature = ticket.Repo+ticket.Ticket(), ticket.Title, ticket.Feature
			row.Session = viewkit.SessionPath(ticket.URL)
			if ticket.Feature != "" {
				row.FeaturePath = FeaturePath(ticket.Feature)
			}
		}
		if st.Ended.IsSome() {
			row.Duration = st.Ended.Unwrap().Sub(rec.ConsumedAt.UnwrapOr(rec.At)).Round(time.Second).String()
		}
		if id, ok := rec.Run.Get(); ok {
			runOf[rec.ID] = int64(id)
			runIDs = append(runIDs, int64(id))
		}
		rows = append(rows, row)
	}
	peaks, peaksErr := r.memory.RunPeaks(ctx, runIDs)
	for i := range rows {
		if p, ok := peaks[runOf[rows[i].ID]]; ok {
			rows[i] = rows[i].WithPeak(option.Some(p))
		}
	}
	slices.SortFunc(rows, func(a, b ActivityRow) int {
		return cmp.Or(b.Queued.Compare(a.Queued), cmp.Compare(b.ID, a.ID))
	})
	page := NewActivityPage(chrome, params, rows, distinctFeatures(f.tickets), now)
	for _, p := range f.projectList {
		page.Projects = append(page.Projects, p.Name)
	}
	slices.SortFunc(page.Projects, compareFold)
	if peaksErr != nil {
		page.ReadError = fmt.Sprintf("Could not load memory: %v", peaksErr)
	}
	return page, nil
}

func (r *Reader) intentRun(
	ctx context.Context, rec derive.IntentRecord, latest map[derive.TicketURL]derive.RunSummary,
) (option.Option[derive.RunSummary], error) {
	if rec.Run.IsNone() {
		return option.None[derive.RunSummary](), nil
	}
	id := rec.Run.Unwrap()
	if s, ok := latest[rec.Ticket]; ok && s.ID == id {
		return option.Some(s), nil
	}
	d, err := r.reconcile.RunDetails(ctx, id)
	if err != nil {
		return option.None[derive.RunSummary](), fmt.Errorf("load run of intent %d: %w", rec.ID, err)
	}
	return option.Some(derive.RunSummary{ID: id, Outcome: d.Outcome, EndedAt: rec.FinishedAt}), nil
}

const (
	trayRecent = 8

	featureRecentMax = 6
	trayHistory      = 24 * time.Hour
)

type Tray struct {
	Glyph      derive.GlyphWord `json:"glyph"`
	InProgress []TrayItem       `json:"in_progress"`
	Recent     []TrayLine       `json:"recent"`
}

type TrayItem struct {
	ID        int64                    `json:"id"`
	Ticket    string                   `json:"ticket"`
	Verb      derive.Verb              `json:"verb"`
	Action    string                   `json:"action"`
	Ref       string                   `json:"ref"`
	Phase     string                   `json:"phase"`
	Glyph     derive.GlyphWord         `json:"glyph"`
	Since     Age                      `json:"since"`
	UndoUntil option.Option[time.Time] `json:"undo_until"`
	Auto      bool                     `json:"auto"`
	Path      string                   `json:"path"`
	Title     string                   `json:"title"`
	Detail    string                   `json:"detail"`
	Trail     []ActivityStep           `json:"trail"`
	Withdraw  Confirm                  `json:"withdraw"`
}

func withdrawConfirm(verb derive.Verb, ref, phase string) Confirm {
	return Confirm{
		Title:  fmt.Sprintf("Withdraw the %s for %s?", verb, ref),
		Body:   "The action has not run yet. Withdrawing it keeps the ticket as it is.",
		Risk:   []viewkit.Figure{{Label: "Ticket", Value: ref}, {Label: "Phase", Value: phase}},
		Action: "Withdraw",
	}
}

type TrayLine struct {
	At     time.Time `json:"at"`
	Action string    `json:"action"`
	Ref    string    `json:"ref"`
	Phase  string    `json:"phase"`
}

func buildTray(records []derive.IntentRecord, runs map[derive.TicketURL]derive.RunSummary, now time.Time) Tray {
	tray := Tray{InProgress: []TrayItem{}}
	lines := []TrayLine{}
	for _, rec := range records {
		st := intentStatus(rec, runs, now)
		ticket := string(rec.Ticket)
		ref := trayRef(ticket)
		for _, step := range derive.Trail(st) {
			lines = append(lines, TrayLine{At: step.At, Action: string(rec.Verb), Ref: ref, Phase: stepPhase(step)})
		}
		if st.Phase != derive.PhaseQueued && st.Phase != derive.PhaseHeld && st.Phase != derive.PhaseRunning {
			continue
		}
		item := TrayItem{
			ID: rec.ID, Ticket: ticket, Verb: rec.Verb, Action: string(rec.Verb), Ref: ref,
			Phase: phaseLabel(st.Phase), Glyph: st.Glyph, Auto: rec.QueuedBy == derive.QueuedByLoop,
			Since: Age{Age: shortAge(now.Sub(rec.At)), Stamp: rec.At.UTC().Format(time.RFC3339)},
			Path:  viewkit.SessionPath(ticket), Trail: trailOf(rec.At, derive.Trail(st)),
			Detail: queuedDetail(now.Sub(rec.At)),
		}
		item.Withdraw = withdrawConfirm(rec.Verb, ref, item.Phase)
		if st.Phase == derive.PhaseHeld {
			item.UndoUntil = option.Some(rec.HoldUntil)
		}
		tray.InProgress = append(tray.InProgress, item)
		if tray.Glyph != derive.GlyphRunning {
			tray.Glyph = st.Glyph
		}
	}
	slices.SortStableFunc(lines, func(a, b TrayLine) int { return b.At.Compare(a.At) })
	tray.Recent = lines[:min(len(lines), trayRecent)]
	return tray
}

func intentStatus(
	rec derive.IntentRecord, runs map[derive.TicketURL]derive.RunSummary, now time.Time,
) derive.IntentStatus {
	run := option.None[derive.RunSummary]()
	if s, ok := runs[rec.Ticket]; ok && rec.Run.IsSome() && s.ID == rec.Run.Unwrap() {
		run = option.Some(s)
	}
	return derive.StatusOf(rec, run, now)
}

type FeatureEvent struct {
	Glyph derive.GlyphWord `json:"glyph"`
	Text  string           `json:"text"`
	At    Age              `json:"at"`
}

func featureRecent(
	records []derive.IntentRecord, runs map[derive.TicketURL]derive.RunSummary, rows []Row, now time.Time,
) []FeatureEvent {
	in := make(map[string]bool, len(rows))
	for _, row := range rows {
		in[row.URL] = true
	}
	type dated struct {
		at time.Time
		FeatureEvent
	}
	var found []dated
	for _, rec := range records {
		if !in[string(rec.Ticket)] {
			continue
		}
		st := intentStatus(rec, runs, now)
		ref := trayRef(string(rec.Ticket))
		for _, step := range derive.Trail(st) {
			found = append(found, dated{step.At, FeatureEvent{
				Glyph: st.Glyph,
				Text:  fmt.Sprintf("%s %s: %s", ref, rec.Verb, stepPhase(step)),
				At:    relative(now, step.At),
			}})
		}
	}
	slices.SortStableFunc(found, func(a, b dated) int { return b.at.Compare(a.at) })
	events := make([]FeatureEvent, 0, featureRecentMax)
	for _, d := range found[:min(len(found), featureRecentMax)] {
		events = append(events, d.FeatureEvent)
	}
	return events
}

func trayRef(ticketURL string) string {
	ref, err := ParseSessionRef(derive.TicketURL(ticketURL))
	if err != nil {
		return path.Base(ticketURL)
	}
	return ref.Name + "#" + ref.N
}

func phaseLabel(p derive.IntentPhase) string { return strings.ReplaceAll(string(p), "_", " ") }

func stepPhase(s derive.IntentStep) string {
	if s.Outcome != derive.IntentInProgress {
		return string(s.Outcome)
	}
	return phaseLabel(s.Phase)
}

func (r *Reader) Tray(ctx context.Context, now time.Time) (Tray, error) {
	history, err := r.reconcile.IntentHistory(ctx, now.Add(-trayHistory))
	if err != nil {
		return Tray{}, fmt.Errorf("load intent history: %w", err)
	}
	runs, err := r.reconcile.LatestRunsByTicket(ctx)
	if err != nil {
		return Tray{}, fmt.Errorf("load latest runs: %w", err)
	}
	return buildTray(history, runs, now), nil
}

func applyActivities(rows []Row, activities []reconcile.Activity, now time.Time) {
	byTicket := make(map[string]reconcile.Activity, len(activities))
	for _, a := range activities {
		byTicket[a.TicketURL] = a
	}
	for i := range rows {
		a, ok := byTicket[rows[i].URL]
		if !ok {
			continue
		}
		rows[i].Updated = Age{Age: shortAge(now.Sub(a.At)), Stamp: a.At.UTC().Format(time.RFC3339)}
		rows[i].Last = firstLine(a.LastMessage)
	}
}

func queuedDetail(d time.Duration) string {
	if age := shortAge(d); age != "now" {
		return "Queued " + age + " ago"
	}
	return "Queued just now"
}

func shortAge(d time.Duration) string {
	switch {
	case d < time.Minute:
		return "now"
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh", int(d.Hours()))
	default:
		return fmt.Sprintf("%dd", int(d.Hours()/24))
	}
}

func firstLine(s string) string {
	for line := range strings.SplitSeq(s, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			return line
		}
	}
	return ""
}
