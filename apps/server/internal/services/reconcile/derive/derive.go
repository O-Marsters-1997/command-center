package derive

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/delivery"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/workflow"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/spend"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/verdict"
)

type LaunchMembership struct {
	LaunchID   int64
	Members    int
	Cancelled  bool
	PromptHash string
	Context    string
	Choice     workflow.AgentChoice
	Workflow   string
}

type RunSummary struct {
	ID            RunID
	Pgid          option.Option[int]
	ProcStartedAt option.Option[time.Time]
	Outcome       option.Option[Outcome]
	ExitCode      option.Option[int]
	EndedAt       option.Option[time.Time]
	LogPath       string
	BaselineSHA   SHA
	PromptHash    string
	Kind          RunKind
	Question      string
	Step          workflow.StepName
	WorkflowHash  string
	Cause         FollowUpCause
	InFlight      []string
}

type PushRow struct {
	PushedTip     SHA
	BaseBranch    string
	BaseSHAAtPush SHA
	PushedAt      time.Time
	Protected     []delivery.PathMatch
}

type PushFact struct {
	Refused bool
	Denied  []delivery.PathMatch
	Failed  bool
}

type RefreshFact struct {
	Tried    bool
	Refused  bool
	Reason   string
	Advanced bool
	Conflict option.Option[ConflictAt]
	Held     option.Option[ConflictAt]
}

type Recorded struct {
	Opened     bool
	Merged     bool
	Parked     bool
	Stage      Stage
	StageSince option.Option[time.Time]
	State      State
	StateSince option.Option[time.Time]
}

type VerdictFacts struct {
	PushRows    map[TicketURL]PushRow
	CheckingFor map[TicketURL]time.Duration
}

// Input holds the facts and observation for a derivation, keyed by ticket URL.
type Input struct {
	Now          time.Time
	Observed     bool
	Tickets      []Ticket
	Obs          Observation
	Prev         Observation
	Repos        []RepoStatus
	Memberships  map[TicketURL]LaunchMembership
	Runs         map[TicketURL]RunSummary
	Pushes       map[TicketURL]PushFact
	Refreshes    map[TicketURL]RefreshFact
	Restacked    map[TicketURL]bool
	Recorded     map[TicketURL]Recorded
	LastVerdicts map[TicketURL]string
	Verdict      VerdictFacts
	Intents      map[TicketURL][]Intent
	Latest       map[TicketURL]IntentRecord
	Held         map[TicketURL][]Intent
	Removals     map[TicketURL]RemovalRefusal
	FiveHour     float64
	LaunchPaused option.Option[time.Time]
	Passes       map[TicketURL][]workflow.StepRun
	Auto         map[TicketURL]AutoHistory
	Verifies     map[TicketURL]VerifyFact
	Pending      []PendingRun
	Edits        []EditIntent
	Taken        map[TicketURL]time.Time
}

type PendingRun struct {
	ID            int64
	TicketID      string
	Kind          RunKind
	Pgid          int
	ProcStartedAt time.Time
	BaselineSHA   string
	LogPath       string
	Step          workflow.StepName
	WorkflowHash  string
}

type EditIntent struct {
	ID        int64
	TicketID  string
	Branch    string
	BlockedBy []string
}

type RemovalRefusal struct {
	Detail string
	At     time.Time
}

type Entry struct {
	Ticket         Ticket
	Unlock         Unlock
	State          State
	Attention      Attention
	Reason         Reason
	Intent         option.Option[IntentStatus]
	Run            option.Option[RunFact]
	Elapsed        option.Option[time.Duration]
	LogPath        string
	ConflictedBase string
	DraftReason    string
	LaunchID       int64
	Base           string
	ReadyToUndraft bool
	OpensAsDraft   bool
	PromptHash     string
	LastPush       option.Option[PushRow]
	Restacked      bool
	Next           workflow.Next
	Workflow       string
	Raise          RaiseMode
	LockedBehind   int
	RedBlocker     TicketURL
	StageSince     option.Option[time.Time]
	StateSince     option.Option[time.Time]
	Taken          bool
}

func (e Entry) HoldsWorktree() bool {
	run, ok := e.Run.Get()
	return ok && !run.Alive && run.Outcome == option.Some(OutcomeAsked)
}

func (e Entry) Verdict() option.Option[verdict.Result] {
	run, ok := e.Run.Get()
	if !ok {
		return option.None[verdict.Result]()
	}
	return run.Verdict
}

func (e Entry) RedChecks(checks map[string]CheckState) []workflow.RedCheck {
	res, ok := e.Verdict().Get()
	if !ok {
		return nil
	}
	red := make([]workflow.RedCheck, len(res.RedLeaves))
	for i, name := range res.RedLeaves {
		red[i] = workflow.RedCheck{Name: name, DetailsURL: checks[name].DetailsURL}
	}
	slices.SortFunc(red, func(a, b workflow.RedCheck) int { return cmp.Compare(a.Name, b.Name) })
	return red
}

type Snapshot struct {
	Entries       []Entry
	byURL         map[TicketURL]int
	launch        []LaunchCandidate
	load          Load
	caps          Caps
	spendPaused   bool
	ownerPausedAt option.Option[time.Time]
	intents       map[TicketURL][]Intent
	held          map[TicketURL][]Intent
	sessions      map[TicketURL]string
	removals      map[TicketURL]Removal
	refusals      map[TicketURL]RemovalRefusal
	transitions   []Transition
	verdicts      map[TicketURL]string
	repos         []RepoStatus
	obs           Observation
	refreshes     map[TicketURL]RefreshFact
	auto          map[TicketURL]AutoHistory
	runs          map[TicketURL]RunSummary
	verifies      []Verify
	verifyFacts   map[TicketURL]VerifyFact
	now           time.Time
}

func (s Snapshot) LaunchAfter(spawned []TicketURL) []TicketURL {
	load := s.load
	for _, c := range s.launch {
		if slices.Contains(spawned, c.URL) {
			load = load.charge(c.command())
		}
	}
	return LaunchPlan(s.launch, load, s.caps, s.Pause().IsSome())
}

func (s Snapshot) SlotFree(command bool, started Load) bool {
	load := Load{Agents: s.load.Agents + started.Agents, Commands: s.load.Commands + started.Commands}
	return load.fits(command, s.caps)
}

func (s Snapshot) Skipping() Snapshot {
	repos := s.SkippedRepos()
	if len(repos) == 0 && !slices.ContainsFunc(s.Entries, func(e Entry) bool { return e.Taken }) {
		return s
	}
	out := s
	out.Entries = nil
	out.launch = nil
	out.byURL = make(map[TicketURL]int, len(s.Entries))
	for _, e := range s.Entries {
		if repos[e.Ticket.Repo] || e.Taken {
			continue
		}
		out.byURL[e.Ticket.URL] = len(out.Entries)
		out.Entries = append(out.Entries, e)
	}
	for _, c := range s.launch {
		if _, ok := out.byURL[c.URL]; ok {
			out.launch = append(out.launch, c)
		}
	}
	out.verifies = nil
	for _, v := range s.verifies {
		if _, ok := out.byURL[v.Ticket]; ok {
			out.verifies = append(out.verifies, v)
		}
	}
	return out
}

func (s Snapshot) Entry(url TicketURL) (Entry, bool) {
	i, ok := s.byURL[url]
	if !ok {
		return Entry{}, false
	}
	return s.Entries[i], true
}

func (s Snapshot) Offers(url TicketURL, verb Verb) bool {
	e, ok := s.Entry(url)
	return ok && slices.Contains(s.OfferedVerbs(e), verb)
}

func (s Snapshot) OfferedVerbs(e Entry) []Verb {
	switch {
	case e.Taken:
		return []Verb{VerbHandBack}
	case s.obs.Worktrees[e.Ticket.Ref()] != "":
		return append(Verbs(e.State), VerbTakeOver)
	}
	return Verbs(e.State)
}

func exceptTakenVerbs(intents map[TicketURL][]Intent, taken map[TicketURL]time.Time) map[TicketURL][]Intent {
	if len(taken) == 0 {
		return intents
	}
	out := make(map[TicketURL][]Intent, len(intents))
	for url, list := range intents {
		if _, ok := taken[url]; !ok {
			out[url] = list
			continue
		}
		out[url] = slices.DeleteFunc(slices.Clone(list), func(i Intent) bool { return i.Verb != VerbHandBack })
	}
	return out
}

func ticketsByURL(tickets []Ticket) map[TicketURL]Ticket {
	byURL := make(map[TicketURL]Ticket, len(tickets))
	for _, t := range tickets {
		byURL[t.URL] = t
	}
	return byURL
}

func prsByBranch(tickets []Ticket, obs Observation) map[string]PRState {
	prs := make(map[string]PRState, len(tickets))
	for _, t := range tickets {
		prs[t.Branch] = obs.PRs[t.Ref()].State
	}
	return prs
}

func (r Rules) Derive(in Input) Snapshot {
	byURL := ticketsByURL(in.Tickets)
	prs := prsByBranch(in.Tickets, in.Obs)
	peers := r.conflictingPeerHold(in.Tickets, byURL, prs, in.Obs)

	snap := Snapshot{
		Entries:       make([]Entry, 0, len(in.Tickets)),
		byURL:         make(map[TicketURL]int, len(in.Tickets)),
		caps:          Caps{Agents: r.MaxAgents, Commands: r.MaxVerifies},
		spendPaused:   spend.Paused(in.FiveHour, r.SpendLimit5h),
		ownerPausedAt: in.LaunchPaused,
		intents:       exceptTakenVerbs(in.Intents, in.Taken),
		held:          exceptTakenVerbs(in.Held, in.Taken),
		sessions:      make(map[TicketURL]string, len(in.Tickets)),
		removals:      make(map[TicketURL]Removal, len(in.Tickets)),
		refusals:      in.Removals,
		repos:         in.Repos,
		obs:           in.Obs,
		refreshes:     in.Refreshes,
		auto:          in.Auto,
		runs:          in.Runs,
		verifyFacts:   in.Verifies,
		now:           in.Now,
	}
	unlocks := Unlocks(in.Tickets)
	var parked, staged []Transition
	for _, t := range in.Tickets {
		unlock := blockersLanded(t, byURL, in.Obs, Unlocked(t, byURL, prs, r.Stacking[t.Repo]))
		base := unlock.BaseBranch
		if base == "" {
			base = ProspectiveBase(t, byURL, r.Stacking[t.Repo])
		}
		lastPush := option.None[PushRow]()
		if row, ok := in.Verdict.PushRows[t.URL]; ok {
			lastPush = option.Some(row)
		}
		verify := r.verifyPhase(t, in, lastPush)
		run, elapsed, logPath := r.runFor(t, in, peers[t.URL], verify)
		membership := in.Memberships[t.URL]
		t.LaunchContext, t.Choice = membership.Context, membership.Choice
		authorised := membership.LaunchID != 0
		var conflictedBase string
		if r.conflictedBase(t, base, in) {
			conflictedBase = base
		}
		redBlocker := r.redBlocker(t, byURL, in)
		wf, next := r.nextFor(t, in, membership.Workflow)
		if session := sessionOf(wf, in.Passes[t.URL], r.Verify[t.Repo]); session != "" {
			snap.sessions[t.URL] = session
		}
		if run.IsSome() && len(wf.Steps) != 1 {
			fact := run.Unwrap()
			fact.Next = option.Some(next)
			run = option.Some(fact)
		}
		raise := r.Raise[t.Repo]
		if lastPush.IsSome() {
			raise = RaiseAuto
		}
		state, reason := Status(Facts{
			Unlock:          unlock,
			Authorised:      authorised,
			LatestRun:       run,
			CancelledMember: membership.Cancelled,
			ConflictedBase:  conflictedBase,
			Raise:           raise,
			RedBlocker:      redBlocker,
		})
		state, reason = parkExhausted(state, reason, in.Auto[t.URL])
		_, taken := in.Taken[t.URL]
		if !taken {
			snap.launch = append(snap.launch, LaunchCandidate{
				URL:               t.URL,
				Unlock:            unlock,
				Authorised:        authorised,
				PromptHashMatches: authorised && membership.PromptHash == workflow.Hash(workflow.Compose(t)),
				HasRun:            run.IsSome(),
				ConflictedBase:    conflictedBase,
				Next:              next,
				InFlight:          run.IsSome() && next.Kind == workflow.NextRun,
				LaunchID:          membership.LaunchID,
				RedBlocker:        redBlocker,
			})
		}
		if in.Runs[t.URL].Pgid.IsSome() && run.IsSome() && run.Unwrap().Outcome.IsNone() {
			snap.load = snap.load.charge(slices.ContainsFunc(in.Passes[t.URL], func(r workflow.StepRun) bool {
				return r.Alive && r.Command
			}))
		}
		if in.Verifies[t.URL].Alive {
			snap.load = snap.load.charge(true)
		}
		if verify == VerifyWaiting && !taken {
			snap.verifies = append(snap.verifies, Verify{Ticket: t.URL, Tip: in.Obs.LocalTips[t.Ref()]})
		}

		pr := in.Obs.PRs[t.Ref()]
		gating := GatingBlockers(t, byURL)
		snap.byURL[t.URL] = len(snap.Entries)
		entry := Entry{
			Ticket: t, Unlock: unlock, State: state, Attention: attentionFor(state), Reason: reason, Run: run,
			Elapsed: elapsed, LogPath: logPath, ConflictedBase: conflictedBase,
			OpensAsDraft: len(gating) > 0,
			PromptHash:   membership.PromptHash, LastPush: lastPush,
			Restacked: in.Restacked[t.URL], LaunchID: membership.LaunchID, Base: base,
			Next: next, Workflow: membership.Workflow, Raise: raise, RedBlocker: redBlocker,
			StageSince: in.Recorded[t.URL].StageSince, StateSince: in.Recorded[t.URL].StateSince,
			Taken: taken,
		}
		if taken {
			entry.Attention = AttentionWithYou
		}
		if state != in.Recorded[t.URL].State {
			entry.StateSince = option.Some(in.Now)
			staged = append(staged, Transition{
				Ticket: t.URL, Kind: TransitionState, At: in.Now, Detail: state.String() + ": " + string(reason),
			})
		}
		if stage := state.Stage(); stage != in.Recorded[t.URL].Stage {
			entry.StageSince = option.Some(in.Now)
			staged = append(staged, Transition{Ticket: t.URL, Kind: TransitionStage, At: in.Now, Detail: string(stage)})
		}
		if rec, ok := in.Latest[t.URL]; ok {
			entry.Intent = railIntent(rec, in.Runs[t.URL], state, in.Now)
		}
		draftWhy, readyToUndraft := draftReason(pr, gating, prs, entry.Verdict())
		entry.DraftReason = draftWhy
		entry.ReadyToUndraft = readyToUndraft && pr.State == Open
		if state == Parked {
			entry.LockedBehind = lockedBehind(t.URL, unlocks, byURL, prs)
		}
		snap.Entries = append(snap.Entries, entry)
		snap.removals[t.URL] = removalFor(entry, pr)
		if state == Parked && !in.Recorded[t.URL].Parked {
			parked = append(parked, Transition{Ticket: t.URL, Kind: TransitionParked, At: in.Now, Detail: string(reason)})
		}
	}
	snap.transitions, snap.verdicts = r.transitions(in)
	snap.transitions = append(snap.transitions, parked...)
	snap.transitions = append(snap.transitions, staged...)
	return snap
}

func lockedBehind(
	root TicketURL, unlocks map[TicketURL][]TicketURL, byURL map[TicketURL]Ticket, prs map[string]PRState,
) int {
	seen := map[TicketURL]bool{root: true}
	queue := []TicketURL{root}
	locked := 0
	for len(queue) > 0 {
		next := unlocks[queue[0]]
		queue = queue[1:]
		for _, url := range next {
			if seen[url] {
				continue
			}
			seen[url] = true
			queue = append(queue, url)
			if prs[byURL[url].Branch] != Merged {
				locked++
			}
		}
	}
	return locked
}

func sessionOf(w workflow.Workflow, runs []workflow.StepRun, hasVerify bool) string {
	if pass := w.Pass(runs, hasVerify); len(pass) > 0 {
		if r := w.Resumable(pass); r.IsSome() {
			return r.Unwrap().Session
		}
		return ""
	}
	for i := len(runs) - 1; i >= 0; i-- {
		if runs[i].Session != "" {
			return runs[i].Session
		}
	}
	return ""
}

func (r Rules) nextFor(t Ticket, in Input, launchWorkflow string) (workflow.Workflow, workflow.Next) {
	summary, hasRun := in.Runs[t.URL]
	var w workflow.Workflow
	var found bool
	switch {
	case !hasRun:
		w, found = r.Workflows[launchWorkflow]
	case summary.WorkflowHash == "":
		return workflow.Workflow{}, workflow.Next{}
	default:
		for _, candidate := range r.Workflows {
			if candidate.Hash == summary.WorkflowHash {
				w, found = candidate, true
			}
		}
		if !found {
			return workflow.Workflow{}, workflow.Next{Kind: workflow.NextPark, Reason: Reason(fmt.Sprintf(
				"workflow %s is not in this build", summary.WorkflowHash))}
		}
	}
	if !found {
		return workflow.Workflow{}, workflow.Next{}
	}
	return w, w.Next(in.Passes[t.URL], r.Verify[t.Repo])
}

func (r Rules) redBlocker(t Ticket, byURL map[TicketURL]Ticket, in Input) TicketURL {
	for _, url := range t.BlockedBy {
		blocker, ok := byURL[url]
		if !ok || blocker.Repo != t.Repo || in.Obs.PRs[blocker.Ref()].State != Open {
			continue
		}
		if res := r.ApplyVerdict(blocker, in.Obs, in.Verdict); res.IsSome() && res.Unwrap().Kind == verdict.CIFailed {
			return url
		}
	}
	return ""
}

func (r Rules) conflictedBase(t Ticket, base string, in Input) bool {
	if base == DefaultBaseBranch {
		return false
	}
	baseRef := BranchRef{Repo: t.Repo, Branch: base}
	return in.Obs.ConflictsWithBase[baseRef] || in.Obs.MidMerge[baseRef]
}

func (r Rules) conflictingPeerHold(
	tickets []Ticket, byURL map[TicketURL]Ticket, prs map[string]PRState, obs Observation,
) map[TicketURL]string {
	var candidates []Ticket
	for _, t := range tickets {
		if prs[t.Branch] != Open {
			continue
		}
		if ProspectiveBase(byURL[t.URL], byURL, r.Stacking[t.Repo]) != DefaultBaseBranch {
			continue
		}
		candidates = append(candidates, t)
	}
	slices.SortFunc(candidates, func(a, b Ticket) int { return compareByRef(a.Branch, b.Branch) })

	held := make(map[TicketURL]string, len(candidates))
	for i, t := range candidates {
		for _, peer := range candidates[:i] {
			if _, peerHeld := held[peer.URL]; peerHeld {
				continue
			}
			if obs.ConflictsWithPeer[t.Ref()][peer.Ref()] {
				held[t.URL] = peer.Branch
				break
			}
		}
	}
	return held
}

func compareByRef(a, b string) int {
	na, oka := branchNumber(a)
	nb, okb := branchNumber(b)
	if oka && okb {
		return cmp.Compare(na, nb)
	}
	return strings.Compare(a, b)
}

func branchNumber(branch string) (int, bool) {
	rest, ok := strings.CutPrefix(branch, "cc-")
	if !ok {
		return 0, false
	}
	numStr, _, _ := strings.Cut(rest, "-")
	n, err := strconv.Atoi(numStr)
	return n, err == nil
}

func draftReason(
	pr PR, gating []Ticket, prs map[string]PRState, v option.Option[verdict.Result],
) (reason string, ready bool) {
	if !pr.IsDraft {
		return "", false
	}
	reviewMe := v.UnwrapOr(verdict.Result{}).Kind == verdict.ReviewMe
	draft, gateReason := DraftGate(gating, prs, reviewMe)
	if !draft {
		return "ready to un-draft; the last gh pr ready call has not taken effect yet", true
	}
	return string(gateReason), false
}

func (r Rules) runFor(
	t Ticket, in Input, peer string, verify VerifyPhase,
) (run option.Option[RunFact], elapsed option.Option[time.Duration], logPath string) {
	summary, ok := in.Runs[t.URL]
	if !ok {
		return option.None[RunFact](), option.None[time.Duration](), ""
	}

	key := t.Ref()
	fact := RunFact{LogPath: summary.LogPath, Alive: in.Obs.Runs[t.URL].Alive}
	ownState := in.Obs.PRs[key].State
	fact.PROpen = ownState == Open
	fact.PRMerged = ownState == Merged
	fact.PRClosedUnmerged = ownState == Closed
	fact.IssueClosed = in.Obs.ClosedIssues[t.URL]
	if failedResolveLeftWork(summary, in.Obs, key) {
		summary.Outcome = option.Some(OutcomePush)
	}
	if summary.Outcome.IsSome() {
		fact.Outcome = summary.Outcome
		fact.Question = summary.Question
		fact.InFlight = summary.InFlight
		if summary.Outcome.Unwrap() == OutcomePush {
			pf := in.Pushes[t.URL]
			fact.PushRefused = pf.Refused
			fact.PushDenied = pf.Denied
			fact.PushFailed = pf.Failed
			rf := in.Refreshes[t.URL]
			fact.RefreshRefused = rf.Refused
			fact.RefreshRefusedReason = Reason(rf.Reason)
			fact.Verify = verify
			if verify != VerifyNone {
				fact.Alive = false
			}
			if vf := in.Verifies[t.URL]; verify == VerifyRunning || verify == VerifyFailed {
				fact.LogPath, summary.LogPath = vf.LogPath, vf.LogPath
				fact.VerificationFailedReason = Reason(fmt.Sprintf("verify_command failed; log at %s", vf.LogPath))
			}
			fact.MidMerge = in.Obs.MidMerge[key]
			if in.Obs.ConflictsWithBase[key] {
				fact.ConflictsWithMain = true
				fact.ConflictsWithMainReason = Reason(fmt.Sprintf("%s no longer merges cleanly into main", t.Branch))
			}
			fact.ConflictingPeer = peer
			if fact.PROpen && !fact.PushRefused && !fact.PushFailed {
				fact.Verdict = r.ApplyVerdict(t, in.Obs, in.Verdict)
			}
		}
	}

	elapsed = option.None[time.Duration]()
	if started := summary.ProcStartedAt; fact.Alive && started.IsSome() {
		elapsed = option.Some(in.Now.Sub(started.Unwrap()).Round(time.Second))
	}
	return option.Some(fact), elapsed, summary.LogPath
}

func failedResolveLeftWork(summary RunSummary, obs Observation, key BranchRef) bool {
	if summary.Kind != RunKindResolve || summary.Outcome != option.Some(OutcomeFailed) {
		return false
	}
	tip := obs.LocalTips[key]
	return obs.MidMerge[key] || (tip != "" && tip != summary.BaselineSHA)
}

func (r Rules) ApplyVerdict(t Ticket, obs Observation, vf VerdictFacts) option.Option[verdict.Result] {
	predicate := r.Checks[t.Repo]
	if predicate.IsZero() {
		return option.None[verdict.Result]()
	}
	pushRow, pushed := vf.PushRows[t.URL]
	if !pushed {
		return option.None[verdict.Result]()
	}

	pr := obs.PRs[t.Ref()]
	mergifySHA := r.MergifySHA[t.Repo]

	result := verdict.Evaluate(predicate, verdict.Input{
		Checks:       verdictChecks(pr.Checks),
		HeadOidMatch: pushRow.PushedTip != "" && (pr.HeadOid == pushRow.PushedTip || obs.HeadDescends[t.Ref()]),
		StackedBase:  pushRow.BaseBranch != "" && pushRow.BaseBranch != DefaultBaseBranch,
		BaseSHAMatch: obs.BranchTips[BranchRef{Repo: t.Repo, Branch: pushRow.BaseBranch}] == pushRow.BaseSHAAtPush,
		ConfigHashOK: mergifySHA == "" || obs.MergifyHash[t.Repo] == mergifySHA,
		PushedAt:     pushRow.PushedAt,
		Now:          pushRow.PushedAt.Add(vf.CheckingFor[t.URL]),
		AuthorLogin:  pr.AuthorLogin,
		CompatCheck:  r.CompatCheck[t.Repo],
	})

	return option.Some(result)
}

func verdictChecks(checks map[string]CheckState) map[string]verdict.CheckState {
	out := make(map[string]verdict.CheckState, len(checks))
	for name, c := range checks {
		out[name] = ToVerdictCheckState(c)
	}
	return out
}

// ToVerdictCheckState maps a completed check other than SUCCESS or SKIPPED to Failure.
func ToVerdictCheckState(cs CheckState) verdict.CheckState {
	if cs.Status != "COMPLETED" {
		return verdict.Pending
	}
	switch cs.Conclusion {
	case "SUCCESS":
		return verdict.Success
	case "SKIPPED":
		return verdict.Skipped
	default:
		return verdict.Failure
	}
}
