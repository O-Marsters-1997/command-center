package view

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"maps"
	"path"
	"regexp"
	"slices"
	"strconv"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/transcripts"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/viewkit"
)

type Row struct {
	URL            string                             `json:"url"`
	Ref            string                             `json:"ref"`
	Repo           string                             `json:"repo"`
	Feature        string                             `json:"feature"`
	Project        string                             `json:"project"`
	Title          string                             `json:"title"`
	State          derive.State                       `json:"state"`
	Stage          derive.Stage                       `json:"stage"`
	Lifecycle      string                             `json:"lifecycle"`
	LifecycleLabel string                             `json:"lifecycle_label"`
	Step           reconcile.StepName                 `json:"step"`
	Reason         string                             `json:"reason"`
	Label          string                             `json:"label"`
	Detail         string                             `json:"detail"`
	Updated        Age                                `json:"updated"`
	InStage        option.Option[Age]                 `json:"in_stage"`
	InStageAge     string                             `json:"in_stage_age"`
	Last           string                             `json:"last"`
	Question       string                             `json:"question"`
	Glyph          derive.GlyphWord                   `json:"glyph"`
	Alive          bool                               `json:"alive"`
	Verbs          []derive.Verb                      `json:"verbs"`
	Branch         string                             `json:"branch"`
	BlockedBy      []string                           `json:"blocked_by"`
	PendingVerbs   []derive.Verb                      `json:"pending_verbs"`
	Intent         option.Option[derive.IntentStatus] `json:"intent"`
	Queued         bool                               `json:"queued"`
	Base           string                             `json:"base"`
	StackDepth     int                                `json:"stack_depth"`
	MergeOrder     int                                `json:"merge_order"`
	Refusal        string                             `json:"refusal"`
	Blocking       []string                           `json:"blocking"`
	WaveDepth      int                                `json:"wave_depth"`
	LockedBehind   int                                `json:"locked_behind"`
	After          []string                           `json:"after"`
	Unlocks        []string                           `json:"unlocks"`
	Worktree       string                             `json:"worktree"`
	PRNumber       int                                `json:"pr_number"`
	PRURL          string                             `json:"pr_url"`
	PRState        string                             `json:"pr_state"`
	Pgid           string                             `json:"pgid"`
	Elapsed        string                             `json:"elapsed"`
	ElapsedSeconds int                                `json:"-"`
	Started        string                             `json:"started"`
	LogPath        string                             `json:"-"`
	SpendTokens    int                                `json:"spend_tokens"`
	ChecksPassed   int                                `json:"checks_passed"`
	ChecksTotal    int                                `json:"checks_total"`
	Checks         []transcripts.Check                `json:"checks"`
	RedChecks      []reconcile.RedCheck               `json:"red_checks"`
	SpendPctWeek   float64                            `json:"spend_pct_week"`
	Spend          option.Option[viewkit.Spend]       `json:"spend"`
	Protected      []reconcile.PathMatch              `json:"protected"`

	Launchable   bool         `json:"launchable"`
	Pickable     bool         `json:"selectable"`
	Armed        bool         `json:"armed"`
	FeatureTitle string       `json:"feature_title"`
	Buttons      []VerbButton `json:"buttons"`

	Availabilities []derive.Availability `json:"-"`
	SessionPath    string                `json:"session_path"`
	VerbPath       string                `json:"-"`
	Log            transcripts.LogDetail `json:"-"`
}

func (r Row) Ticket() string { return ticketRef(r.URL) }

func (r Row) Selectable() bool {
	return r.Launchable && !slices.Contains(r.PendingVerbs, derive.VerbLaunch)
}

func (r Row) WillArm() bool { return r.Glyph == derive.GlyphBlocked }

func ticketRef(url string) string { return "#" + path.Base(url) }

var (
	reasonURL     = regexp.MustCompile(`[A-Za-z][A-Za-z0-9+.-]*://[^\s,;']*[^\s,;:'.]`)
	reasonLogPath = regexp.MustCompile(`[;,:]?\s*log at \S+$`)
)

func detailOf(reason string) string {
	reason = reasonLogPath.ReplaceAllString(reason, "")
	return reasonURL.ReplaceAllStringFunc(reason, ticketRef)
}

type ProtectedLink struct {
	reconcile.PathMatch `tstype:",extends"`
	Href                string `json:"href"`
}

func (r Row) ProtectedLinks() []ProtectedLink {
	links := make([]ProtectedLink, len(r.Protected))
	for i, m := range r.Protected {
		links[i] = ProtectedLink{PathMatch: m}
		if r.PRURL != "" {
			sum := sha256.Sum256([]byte(m.Path))
			links[i].Href = fmt.Sprintf("%s/files#diff-%x", r.PRURL, sum)
		}
	}
	return links
}

func (r Row) FollowUpAvailable() bool { return slices.Contains(r.Verbs, derive.VerbFollowUp) }

func (r Row) FixCI() bool {
	return r.State.FailingChecks() && r.FollowUpAvailable() && len(r.RedChecks) > 0
}

func (r Row) AwaitingInput() bool { return r.State == derive.AwaitingInput }

func (r Row) DetailID() string {
	sum := sha256.Sum256([]byte(r.URL))
	return "detail-" + hex.EncodeToString(sum[:6])
}

type Group struct {
	Root     option.Option[Row] `json:"root"`
	Children []Row              `json:"children"`
}

func applyViewState(rows []Row, params Params) {
	for i := range rows {
		r := &rows[i]
		r.SessionPath = params.withScope(cmp.Or(viewkit.SessionPath(r.URL), ticketsPath))
		r.VerbPath = params.verbPath()
		r.Launchable = slices.Contains(r.Verbs, derive.VerbLaunch)
		r.Pickable = r.Selectable()
		r.Armed = r.WillArm()
		r.FeatureTitle = featureTitle(*r)
		r.Buttons = r.VerbButtons()
		r.Ref = r.Ticket()
	}
}

func deriveRows(
	tickets []reconcile.Ticket, in derive.Input, snap derive.Snapshot, projects map[string]viewkit.ProjectMark,
) []Row {
	rows := make([]Row, 0, len(tickets))
	baseByBranch := make(map[string]string, len(tickets))
	for _, t := range tickets {
		url := derive.TicketURL(t.URL)
		e, ok := snap.Entry(url)
		if !ok {
			continue
		}
		latestRun := in.Runs[url]
		baseByBranch[t.Branch] = e.Unlock.BaseBranch
		pr := in.Obs.PRs[t.Ref()]
		question := ""
		if e.State == derive.AwaitingInput {
			question = latestRun.Question
		}
		var pgid, elapsed string
		var elapsedSeconds int
		if latestRun.Pgid.IsSome() {
			pgid = strconv.Itoa(latestRun.Pgid.Unwrap())
		}
		var started string
		if e.Elapsed.IsSome() {
			started = in.Now.Add(-e.Elapsed.Unwrap()).UTC().Format(time.RFC3339)
			elapsed = e.Elapsed.Unwrap().String()
			elapsedSeconds = int(e.Elapsed.Unwrap().Seconds())
		}
		inStage := option.None[Age]()
		var inStageAge string
		if since, ok := e.StageSince.Get(); ok {
			inStageAge = shortAge(in.Now.Sub(since))
			inStage = option.Some(Age{Age: shortAge(in.Now.Sub(since)), Stamp: since.UTC().Format(time.RFC3339)})
		}
		refusal := removalWarning(e.State, in.Removals[url].Detail)
		rows = append(rows, Row{
			URL:            t.URL,
			Ref:            ticketRef(t.URL),
			Repo:           t.Repo,
			Feature:        t.Feature,
			Project:        projects[t.Repo].Name,
			Title:          cmp.Or(in.Obs.Titles[url], pr.Title),
			State:          e.State,
			Stage:          e.State.Stage(),
			Lifecycle:      string(e.State.Lifecycle()),
			LifecycleLabel: e.State.Lifecycle().Label(),
			Step:           latestRun.Step,
			Reason:         string(e.Reason),
			Label:          e.State.Label(),
			Detail:         detailOf(string(e.Reason)),
			Question:       question,
			InStage:        inStage,
			InStageAge:     inStageAge,
			Glyph:          e.State.Glyph(),
			Alive:          in.Obs.Runs[url].Alive,
			Verbs:          snap.OfferedVerbs(e),
			PendingVerbs:   pendingVerbs(in.Intents[url]),
			Intent:         e.Intent,
			Branch:         t.Branch,
			BlockedBy:      t.BlockedBy,
			Base:           e.Unlock.BaseBranch,
			Worktree:       in.Obs.Worktrees[t.Ref()],
			PRNumber:       pr.Number,
			PRURL:          pr.URL,
			PRState:        prStateLabel(pr),
			Pgid:           pgid,
			Elapsed:        elapsed,
			Started:        started,
			ElapsedSeconds: elapsedSeconds,
			LogPath:        e.LogPath,
			Refusal:        refusal,
			Checks:         sortedChecks(pr.Checks),
			RedChecks:      e.RedChecks(pr.Checks),
			Blocking:       urlStrings(e.Unlock.Blocking),
			LockedBehind:   e.LockedBehind,
			Protected:      e.LastPush.UnwrapOr(derive.PushRow{}).Protected,
			Availabilities: derive.Availabilities(e.Ticket, snap),
		})
	}

	for i := range rows {
		for _, c := range rows[i].Checks {
			if c.Passed() {
				rows[i].ChecksPassed++
			}
		}
		rows[i].ChecksTotal = len(rows[i].Checks)
	}
	for i := range rows {
		rows[i].StackDepth = derive.StackDepth(rows[i].Branch, baseByBranch)
		rows[i].MergeOrder = rows[i].StackDepth + 1
		rows[i].showQueuedSpawn()
	}
	nameDependencies(rows, in.Tickets)
	return rows
}

func (r *Row) showQueuedSpawn() {
	st, ok := r.Intent.Get()
	spawns := []derive.Verb{derive.VerbLaunch, derive.VerbReRun, derive.VerbFollowUp}
	if !ok || st.Outcome != derive.IntentInProgress || !slices.Contains(spawns, st.Record.Verb) {
		return
	}
	r.Glyph, r.Label, r.Detail, r.Queued = st.Glyph, intentLabel(st), "", true
}

func sortedChecks(checks map[string]derive.CheckState) []transcripts.Check {
	out := make([]transcripts.Check, 0, len(checks))
	for _, name := range slices.Sorted(maps.Keys(checks)) {
		cs := checks[name]
		cs.Name = name
		out = append(out, transcripts.Check{
			CheckState: cs, Elapsed: checkElapsed(cs), Glyph: cs.Glyph(),
			Word: checkWord(cs.Glyph()), AttemptLabel: attemptLabel(cs.Attempt),
		})
	}
	return out
}

func prStateLabel(pr derive.PR) string {
	switch {
	case pr.State == derive.Merged:
		return "Merged"
	case pr.State == derive.Closed:
		return "Closed"
	case pr.State == derive.Open && pr.IsDraft:
		return "Open · draft"
	case pr.State == derive.Open:
		return "Open"
	}
	return ""
}

var checkWords = map[derive.GlyphWord]string{
	derive.GlyphDone:    "Passed",
	derive.GlyphFailed:  "Failed",
	derive.GlyphRunning: "Running",
}

func checkWord(g derive.GlyphWord) string { return cmp.Or(checkWords[g], "Running") }

func attemptLabel(attempt int) string {
	switch {
	case attempt <= 0:
		return ""
	case attempt == 1:
		return "Run 1"
	default:
		return "Rerun"
	}
}

func checkElapsed(cs derive.CheckState) string {
	if cs.StartedAt.IsZero() || !cs.CompletedAt.After(cs.StartedAt) {
		return ""
	}
	return transcripts.FormatShort(cs.CompletedAt.Sub(cs.StartedAt))
}

func urlStrings(urls []derive.TicketURL) []string {
	out := make([]string, len(urls))
	for i, u := range urls {
		out[i] = string(u)
	}
	return out
}

func groupRows(rows []Row) []Group {
	byURL := make(map[string]Row, len(rows))
	childrenByRoot := make(map[string][]Row, len(rows))
	for _, r := range rows {
		byURL[r.URL] = r
		if len(r.Blocking) > 0 {
			root := r.Blocking[0]
			childrenByRoot[root] = append(childrenByRoot[root], r)
		}
	}

	isChild := make(map[string]bool, len(rows))
	for _, children := range childrenByRoot {
		for _, c := range children {
			isChild[c.URL] = true
		}
	}

	rootURLs := make([]string, 0, len(childrenByRoot))
	for root := range childrenByRoot {
		if !isChild[root] {
			rootURLs = append(rootURLs, root)
		}
	}
	slices.Sort(rootURLs)

	groups := make([]Group, 0, len(rootURLs)+len(rows))
	for _, root := range rootURLs {
		children := flattenChain(root, childrenByRoot)
		slices.SortFunc(children, func(a, b Row) int {
			if a.MergeOrder != b.MergeOrder {
				return cmp.Compare(a.MergeOrder, b.MergeOrder)
			}
			return cmp.Compare(a.URL, b.URL)
		})
		rootRow := byURL[root]
		groups = append(groups, Group{Root: option.Some(rootRow), Children: children})
	}

	var ungrouped []Row
	for _, r := range rows {
		if len(r.Blocking) == 0 {
			if _, isRoot := childrenByRoot[r.URL]; !isRoot {
				ungrouped = append(ungrouped, r)
			}
		}
	}
	slices.SortFunc(ungrouped, func(a, b Row) int { return cmp.Compare(a.URL, b.URL) })
	for _, r := range ungrouped {
		groups = append(groups, Group{Children: []Row{r}})
	}
	return groups
}

func flattenChain(root string, childrenByRoot map[string][]Row) []Row {
	var out []Row
	seen := map[string]bool{root: true}
	queue := []string{root}
	for len(queue) > 0 {
		u := queue[0]
		queue = queue[1:]
		for _, c := range childrenByRoot[u] {
			if seen[c.URL] {
				continue
			}
			seen[c.URL] = true
			out = append(out, c)
			queue = append(queue, c.URL)
		}
	}
	return out
}

func FilterGroupsByRepo(groups []Group, repo string) []Group {
	return filterGroups(groups, repo, func(r Row) string { return r.Repo })
}

func FilterGroupsByProject(groups []Group, repos []string) []Group {
	inProject := func(r Row) bool { return slices.Contains(repos, r.Repo) }
	return slices.DeleteFunc(slices.Clone(groups), func(g Group) bool {
		return (g.Root.IsNone() || !inProject(g.Root.Unwrap())) && !slices.ContainsFunc(g.Children, inProject)
	})
}

func FilterGroupsByFeature(groups []Group, feature string) []Group {
	return filterGroups(groups, feature, func(r Row) string { return r.Feature })
}

func filterGroups(groups []Group, scope string, scopeOf func(Row) string) []Group {
	if scope == "" {
		return groups
	}
	filtered := make([]Group, 0, len(groups))
	for _, g := range groups {
		if groupInScope(g, scope, scopeOf) {
			filtered = append(filtered, g)
		}
	}
	return filtered
}

func groupInScope(g Group, scope string, scopeOf func(Row) string) bool {
	if g.Root.IsSome() && scopeOf(g.Root.Unwrap()) == scope {
		return true
	}
	return slices.ContainsFunc(g.Children, func(c Row) bool { return scopeOf(c) == scope })
}

func setWaveDepths(groups []Group) {
	blocking := make(map[derive.TicketURL][]derive.TicketURL)
	for _, row := range rowsIn(groups) {
		blocking[derive.TicketURL(row.URL)] = derive.TicketURLs(row.Blocking)
	}
	depths := derive.WaveDepths(blocking)
	for i := range groups {
		if groups[i].Root.IsSome() {
			root := groups[i].Root.Unwrap()
			root.WaveDepth = depths[derive.TicketURL(root.URL)]
			groups[i].Root = option.Some(root)
		}
		for j := range groups[i].Children {
			groups[i].Children[j].WaveDepth = depths[derive.TicketURL(groups[i].Children[j].URL)]
		}
	}
}

func rowsIn(groups []Group) []Row {
	rows := make([]Row, 0, len(groups))
	for _, g := range groups {
		if g.Root.IsSome() {
			rows = append(rows, g.Root.Unwrap())
		}
		rows = append(rows, g.Children...)
	}
	return rows
}

func distinctFeatures(tickets []reconcile.Ticket) []string {
	seen := make(map[string]bool)
	for _, t := range tickets {
		if t.Feature != "" {
			seen[t.Feature] = true
		}
	}
	return slices.Sorted(maps.Keys(seen))
}

func pendingVerbs(intents []derive.Intent) []derive.Verb {
	verbs := make([]derive.Verb, len(intents))
	for i, intent := range intents {
		verbs[i] = intent.Verb
	}
	return verbs
}

func removalWarning(s derive.State, detail string) string {
	if detail == "" || !slices.Contains(derive.Verbs(s), derive.VerbRemoveWorktree) {
		return ""
	}
	return "worktree removal refused: " + detail
}

func runVerdictLabel(run option.Option[derive.RunFact]) string {
	if run.IsNone() || run.Unwrap().Verdict.IsNone() {
		return ""
	}
	return run.Unwrap().Verdict.Unwrap().Kind.String()
}
