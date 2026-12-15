package derive_test

import (
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/workflow"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/verdict"
)

func key(branch string) derive.BranchRef { return derive.BranchRef{Repo: "r", Branch: branch} }

func ticket(n, branch string, blockedBy ...derive.TicketURL) derive.Ticket {
	return derive.Ticket{URL: derive.TicketURL("sandbox://CC-" + n), Repo: "r", Branch: branch, BlockedBy: blockedBy}
}

func openPRs(tickets ...derive.Ticket) map[derive.BranchRef]derive.PR {
	prs := make(map[derive.BranchRef]derive.PR, len(tickets))
	for _, t := range tickets {
		prs[key(t.Branch)] = derive.PR{Number: 1, State: derive.Open}
	}
	return prs
}

func deriveSnap(rules derive.Rules, in derive.Input) derive.Snapshot {
	if in.Now.IsZero() {
		in.Now = time.Date(2026, 8, 20, 12, 0, 0, 0, time.UTC)
	}
	return rules.Derive(in)
}

func entry(t *testing.T, snap derive.Snapshot, url derive.TicketURL) derive.Entry {
	t.Helper()
	e, ok := snap.Entry(url)
	if !ok {
		t.Fatalf("snapshot has no entry for %s", url)
	}
	return e
}

func TestRules_Derive(t *testing.T) {
	t.Parallel()

	t.Run("conflicted base", deriveConflictedBase)
	t.Run("conflicting peer", deriveConflictingPeer)
	t.Run("a chain does not serialise past the holding peer", deriveChainHeldByOnePeer)
	t.Run("draft reason", deriveDraftReason)
	t.Run("workflow pass", deriveWorkflowPass)
	t.Run("intent", deriveIntent)
	t.Run("no-commit reason", deriveNoCommitReason)
	t.Run("failed resolve", deriveFailedResolve)
}

func deriveFailedResolve(t *testing.T) {
	t.Parallel()

	tk := ticket("1", "cc-1-first")
	tests := []struct {
		name string
		kind derive.RunKind
		obs  derive.Observation
		want derive.State
	}{
		{
			name: "a merge still staged offers resolve again", kind: derive.RunKindResolve,
			obs:  derive.Observation{MidMerge: map[derive.BranchRef]bool{key(tk.Branch): true}},
			want: derive.RefreshConflicted,
		},
		{
			name: "a branch that moved past the run leaves failed", kind: derive.RunKindResolve,
			obs:  derive.Observation{LocalTips: map[derive.BranchRef]derive.SHA{key(tk.Branch): "human"}},
			want: derive.PushPending,
		},
		{
			name: "an untouched branch stays failed", kind: derive.RunKindResolve,
			obs:  derive.Observation{LocalTips: map[derive.BranchRef]derive.SHA{key(tk.Branch): "base"}},
			want: derive.Failed,
		},
		{
			name: "only a resolve run recovers", kind: derive.RunKindAgent,
			obs:  derive.Observation{MidMerge: map[derive.BranchRef]bool{key(tk.Branch): true}},
			want: derive.Failed,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			in := derive.Input{
				Tickets: []derive.Ticket{tk},
				Obs:     tt.obs,
				Runs: map[derive.TicketURL]derive.RunSummary{
					tk.URL: {Kind: tt.kind, BaselineSHA: "base", Outcome: option.Some(derive.OutcomeFailed)},
				},
			}
			if got := entry(t, deriveSnap(derive.Rules{}, in), tk.URL).State; got != tt.want {
				t.Errorf("state = %v, want %v", got, tt.want)
			}
		})
	}
}

func deriveNoCommitReason(t *testing.T) {
	t.Parallel()

	tk := ticket("1", "cc-1-first")
	tests := []struct {
		name     string
		inFlight []string
		want     string
	}{
		{name: "nothing running", want: "no commits after this run's baseline"},
		{
			name: "work running at turn end", inFlight: []string{"implementation subagent", "background command"},
			want: "ended its turn with implementation subagent and background command still running",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			in := derive.Input{
				Tickets: []derive.Ticket{tk},
				Runs: map[derive.TicketURL]derive.RunSummary{
					tk.URL: {Outcome: option.Some(derive.OutcomeFailed), InFlight: tt.inFlight},
				},
			}
			got := entry(t, deriveSnap(derive.Rules{}, in), tk.URL)
			if got.State != derive.Failed || !strings.Contains(string(got.Reason), tt.want) {
				t.Errorf("state, reason = %v, %q; want failed containing %q", got.State, got.Reason, tt.want)
			}
		})
	}
}

func deriveIntent(t *testing.T) {
	t.Parallel()

	tk := ticket("1", "cc-1-first")
	derived := func(rec derive.IntentRecord) derive.Entry {
		rec.Ticket = tk.URL
		in := derive.Input{
			Tickets: []derive.Ticket{tk},
			Latest:  map[derive.TicketURL]derive.IntentRecord{tk.URL: rec},
		}
		return entry(t, deriveSnap(derive.Rules{}, in), tk.URL)
	}
	state := derived(derive.IntentRecord{}).State
	at := time.Date(2026, 8, 20, 11, 0, 0, 0, time.UTC)
	queued := derive.IntentRecord{ID: 1, Verb: derive.VerbResolve, At: at}
	failed := derive.IntentRecord{
		ID: 1, Verb: derive.VerbRefresh, At: at, ConsumedAt: option.Some(at), FinishedAt: option.Some(at),
		Outcome: derive.IntentFailed, Detail: "dirty", TicketState: state,
	}
	moved := failed
	moved.TicketState = derive.Failed
	done := failed
	done.Outcome = derive.IntentDone
	withdrawn := failed
	withdrawn.Outcome = derive.IntentWithdrawn

	tests := []struct {
		name  string
		rec   derive.IntentRecord
		want  bool
		glyph derive.GlyphWord
	}{
		{name: "a queued verb shows pending", rec: queued, want: true, glyph: derive.GlyphPending},
		{name: "a failed verb shows while the state has not moved", rec: failed, want: true, glyph: derive.GlyphFailed},
		{name: "a failed verb clears once the ticket's state moves", rec: moved},
		{name: "a done verb clears", rec: done},
		{name: "a withdrawn verb clears", rec: withdrawn},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := derived(tt.rec).Intent
			if got.IsSome() != tt.want {
				t.Fatalf("Entry.Intent present = %t, want %t", got.IsSome(), tt.want)
			}
			if tt.want && got.Unwrap().Glyph != tt.glyph {
				t.Errorf("Entry.Intent glyph = %q, want %q", got.Unwrap().Glyph, tt.glyph)
			}
		})
	}
}

func deriveWorkflowPass(t *testing.T) {
	t.Parallel()

	steps := []workflow.Step{{Name: "read"}, {Name: "check"}, {Name: "fix"}, {Name: "pr"}}
	v1 := workflow.Workflow{
		Ref: workflow.Ref{Name: "v1", Revision: 1}, Hash: "h1", MaxFixRounds: 1, Steps: steps,
		OnFailure: option.Some(workflow.StepName("fix")),
	}
	v1r2 := workflow.Workflow{
		Ref: workflow.Ref{Name: "v1", Revision: 2}, Hash: "h1b", Steps: []workflow.Step{{Name: "scout"}, {Name: "pr"}},
	}
	v0 := workflow.Workflow{Ref: workflow.Ref{Name: "v0", Revision: 1}, Hash: "h0", Steps: []workflow.Step{{Name: "implement"}}}
	workflows := map[workflow.Ref]workflow.Workflow{v0.Ref: v0, v1.Ref: v1, v1r2.Ref: v1r2}
	tk := ticket("1", "cc-1-first")
	passed, failed := 1, 0
	run := func(step workflow.StepName, commits int) workflow.StepRun {
		return workflow.StepRun{ID: 1, Step: step, Evidence: workflow.StepEvidence{Commits: commits}}
	}
	outcomeOf := func(r workflow.StepRun) option.Option[derive.Outcome] {
		if r.Evidence.Commits > 0 {
			return option.Some(derive.OutcomePassed)
		}
		return option.Some(derive.OutcomeFailed)
	}
	derived := func(
		ran, launched workflow.Ref, last workflow.StepRun, outcome option.Option[derive.Outcome], pass ...workflow.StepRun,
	) derive.Entry {
		if outcome.IsNone() {
			outcome = outcomeOf(last)
		}
		in := derive.Input{
			Tickets:     []derive.Ticket{tk},
			Memberships: map[derive.TicketURL]derive.LaunchTicket{tk.URL: {LaunchID: 1, Workflow: launched}},
			Runs: map[derive.TicketURL]derive.RunSummary{
				tk.URL: {Outcome: outcome, Step: last.Step, Workflow: ran},
			},
			Passes:    map[derive.TicketURL][]workflow.StepRun{tk.URL: pass},
			Workflows: workflows,
		}
		if ran == (workflow.Ref{}) {
			delete(in.Runs, tk.URL)
		}
		return entry(t, deriveSnap(derive.Rules{}, in), tk.URL)
	}

	tests := []struct {
		name      string
		ran       workflow.Ref
		launched  workflow.Ref
		last      workflow.StepRun
		outcome   option.Option[derive.Outcome]
		pass      []workflow.StepRun
		state     derive.State
		reason    string
		wantFlown bool
	}{
		{
			name: "a passed step queues the next", ran: v1.Ref, launched: v1.Ref, last: run("read", passed),
			pass: []workflow.StepRun{run("read", passed)}, state: derive.Queued, reason: "next step: check", wantFlown: true,
		},
		{
			name: "a failed check queues fix", ran: v1.Ref, launched: v1.Ref, last: run("check", failed),
			pass:  []workflow.StepRun{run("read", passed), run("check", failed)},
			state: derive.Queued, reason: "next step: fix (fix round 1)", wantFlown: true,
		},
		{
			name: "exhausted fix rounds fail naming the step", ran: v1.Ref, launched: v1.Ref, last: run("check", failed),
			pass: []workflow.StepRun{
				run("read", passed), run("check", failed), run("fix", passed), run("check", failed),
			},
			state: derive.Failed, reason: "step check",
		},
		{
			name: "later steps stay on the pass's first revision after a newer launch pin",
			ran:  v1.Ref, launched: v1r2.Ref, last: run("read", passed),
			pass: []workflow.StepRun{run("read", passed)}, state: derive.Queued, reason: "next step: check", wantFlown: true,
		},
		{
			name: "a failed cut parks instead of queueing fix", ran: v1.Ref, launched: v1.Ref, last: run("check", failed),
			outcome: option.Some(derive.OutcomeCutFailed),
			pass:    []workflow.StepRun{run("read", passed), run("check", failed)},
			state:   derive.Failed, reason: "cutting the worktree failed",
		},
		{
			name: "a continued run waits for its resume instead of queueing fix", ran: v1.Ref, launched: v1.Ref,
			last: run("check", failed), outcome: option.Some(derive.OutcomeContinued),
			pass:  []workflow.StepRun{run("read", passed), run("check", failed)},
			state: derive.Queued, reason: "resuming with your message",
		},
		{
			name:     "a launch with no run starts on the launch's pinned revision",
			launched: v1r2.Ref, state: derive.Queued, reason: "waiting for a slot", wantFlown: true,
		},
		{
			name: "a failed single-step workflow keeps its own reason", ran: v0.Ref, launched: v1.Ref, last: run("implement", failed),
			pass: []workflow.StepRun{run("implement", failed)}, state: derive.Failed, reason: "no commits after",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := derived(tt.ran, tt.launched, tt.last, tt.outcome, tt.pass...)
			if got.State != tt.state || !strings.Contains(string(got.Reason), tt.reason) {
				t.Errorf("state, reason = %v, %q; want %v containing %q", got.State, got.Reason, tt.state, tt.reason)
			}
			if inFlight := got.Next.Kind == workflow.NextRun && got.Next.Step.IsSome(); inFlight != tt.wantFlown {
				t.Errorf("Next runs a step = %t, want %t", inFlight, tt.wantFlown)
			}
		})
	}
}

func deriveConflictedBase(t *testing.T) {
	t.Parallel()

	root := ticket("1", "cc-1-first")
	child := ticket("2", "cc-2-second", root.URL)
	tickets := []derive.Ticket{root, child}

	conflicts := derive.Observation{ConflictsWithBase: map[derive.BranchRef]bool{key(root.Branch): true}}
	midMerge := derive.Observation{MidMerge: map[derive.BranchRef]bool{key(root.Branch): true}}
	clean := derive.Observation{ConflictsWithBase: map[derive.BranchRef]bool{key(root.Branch): false}}
	withPR := func(o derive.Observation) derive.Observation {
		o.PRs = openPRs(root)
		return o
	}

	tests := []struct {
		name     string
		stacking bool
		obs      derive.Observation
		url      derive.TicketURL
		want     string
	}{
		{
			name: "a base that does not merge cleanly", stacking: true,
			obs: withPR(conflicts), url: child.URL, want: root.Branch,
		},
		{name: "a base left mid-merge", stacking: true, obs: withPR(midMerge), url: child.URL, want: root.Branch},
		{name: "a clean base", stacking: true, obs: withPR(clean), url: child.URL, want: ""},
		{name: "main is never the conflicted base", stacking: true, obs: withPR(conflicts), url: root.URL, want: ""},
		{
			name:     "a locked row is judged on the base it would get once unlocked",
			stacking: true, obs: conflicts, url: child.URL, want: root.Branch,
		},
		{name: "an unstacked cut is from main", stacking: false, obs: withPR(conflicts), url: child.URL, want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			rules := derive.Rules{Stacking: map[string]bool{"r": tt.stacking}}
			snap := deriveSnap(rules, derive.Input{Tickets: tickets, Obs: tt.obs})
			if got := entry(t, snap, tt.url).ConflictedBase; got != tt.want {
				t.Errorf("Derive().Entry(%s).ConflictedBase = %q, want %q", tt.url, got, tt.want)
			}
		})
	}
}

func pushedRun() derive.RunSummary {
	return derive.RunSummary{Outcome: option.Some(derive.OutcomePush), LogPath: "run.log"}
}

func peerConflicts(pairs ...[2]string) map[derive.BranchRef]map[derive.BranchRef]bool {
	out := map[derive.BranchRef]map[derive.BranchRef]bool{}
	for _, p := range pairs {
		if out[key(p[0])] == nil {
			out[key(p[0])] = map[derive.BranchRef]bool{}
		}
		out[key(p[0])][key(p[1])] = true
	}
	return out
}

func deriveConflictingPeer(t *testing.T) {
	t.Parallel()

	lower := ticket("1", "cc-1-lower")
	higher := ticket("2", "cc-2-higher")
	both := peerConflicts([2]string{lower.Branch, higher.Branch}, [2]string{higher.Branch, lower.Branch})

	tests := []struct {
		name     string
		tickets  []derive.Ticket
		stacking bool
		prs      map[derive.BranchRef]derive.PR
		peers    map[derive.BranchRef]map[derive.BranchRef]bool
		want     map[derive.TicketURL]string
	}{
		{
			name:    "a conflicting pair holds the higher ref behind the lower",
			tickets: []derive.Ticket{higher, lower}, prs: openPRs(lower, higher), peers: both,
			want: map[derive.TicketURL]string{higher.URL: lower.Branch},
		},
		{
			name:    "a clean pair holds neither",
			tickets: []derive.Ticket{higher, lower}, prs: openPRs(lower, higher),
			peers: map[derive.BranchRef]map[derive.BranchRef]bool{key(lower.Branch): {key(higher.Branch): false}},
			want:  map[derive.TicketURL]string{},
		},
		{
			name:     "a stacked branch is never a candidate",
			tickets:  []derive.Ticket{lower, ticket("2", higher.Branch, lower.URL)},
			stacking: true, prs: openPRs(lower, higher), peers: both,
			want: map[derive.TicketURL]string{},
		},
		{
			name:    "a branch with no open pull request is never a candidate",
			tickets: []derive.Ticket{higher, lower}, prs: openPRs(lower), peers: both,
			want: map[derive.TicketURL]string{},
		},
		{
			name: "ref order is by ticket number, not branch string, across a digit-count boundary",
			tickets: []derive.Ticket{
				ticket("100", "cc-100-hundred"), ticket("9", "cc-9-nine"),
			},
			prs: openPRs(ticket("100", "cc-100-hundred"), ticket("9", "cc-9-nine")),
			peers: peerConflicts(
				[2]string{"cc-9-nine", "cc-100-hundred"}, [2]string{"cc-100-hundred", "cc-9-nine"}),
			want: map[derive.TicketURL]string{"sandbox://CC-100": "cc-9-nine"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			in := derive.Input{
				Tickets: tt.tickets,
				Obs:     derive.Observation{PRs: tt.prs, ConflictsWithPeer: tt.peers},
				Runs:    map[derive.TicketURL]derive.RunSummary{},
			}
			for _, tk := range tt.tickets {
				in.Runs[tk.URL] = pushedRun()
			}
			snap := deriveSnap(derive.Rules{Stacking: map[string]bool{"r": tt.stacking}}, in)

			got := map[derive.TicketURL]string{}
			for _, tk := range tt.tickets {
				if e := entry(t, snap, tk.URL); e.Run.IsSome() && e.Run.Unwrap().ConflictingPeer != "" {
					got[tk.URL] = e.Run.Unwrap().ConflictingPeer
				}
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("Derive() ConflictingPeer by ticket mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func deriveChainHeldByOnePeer(t *testing.T) {
	t.Parallel()

	a, b, c := ticket("1", "cc-1-a"), ticket("2", "cc-2-b"), ticket("3", "cc-3-c")
	in := derive.Input{
		Tickets: []derive.Ticket{c, b, a},
		Obs: derive.Observation{
			PRs: openPRs(a, b, c),
			ConflictsWithPeer: map[derive.BranchRef]map[derive.BranchRef]bool{
				key(a.Branch): {key(b.Branch): true},
				key(b.Branch): {key(a.Branch): true, key(c.Branch): true},
				key(c.Branch): {key(b.Branch): true},
			},
		},
		Runs: map[derive.TicketURL]derive.RunSummary{a.URL: pushedRun(), b.URL: pushedRun(), c.URL: pushedRun()},
	}
	snap := deriveSnap(derive.Rules{}, in)

	if got := entry(t, snap, b.URL).Run.Unwrap().ConflictingPeer; got != a.Branch {
		t.Errorf("Derive().Entry(%s).ConflictingPeer = %q, want %q", b.URL, got, a.Branch)
	}
	for _, free := range []derive.Ticket{a, c} {
		if got := entry(t, snap, free.URL).Run.UnwrapOr(derive.RunFact{}).ConflictingPeer; got != "" {
			t.Errorf("Derive().Entry(%s).ConflictingPeer = %q, want none", free.URL, got)
		}
	}
}

func deriveDraftReason(t *testing.T) {
	t.Parallel()

	consumer := derive.Ticket{
		URL: "sandbox://CC-1", Repo: "r", Branch: "cc-1", BlockedBy: []derive.TicketURL{"sandbox://PLA-40"},
	}
	blocker := derive.Ticket{URL: "sandbox://PLA-40", Repo: "other", Branch: "pla-40"}
	pushedAt := time.Date(2026, 8, 20, 11, 0, 0, 0, time.UTC)
	rules := derive.Rules{Checks: map[string]verdict.Predicate{"r": {Success: "CI"}}}

	tests := []struct {
		name    string
		draft   bool
		blocker derive.PRState
		checks  string
		want    string
	}{
		{name: "a ready pull request has no reason", draft: false, blocker: derive.Open, want: ""},
		{
			name: "an open gating blocker keeps it a draft", draft: true, blocker: derive.Open, checks: "SUCCESS",
			want: "waiting on sandbox://PLA-40",
		},
		{
			name: "a merged blocker with red checks keeps it a draft", draft: true, blocker: derive.Merged, checks: "FAILURE",
			want: "waiting on its own checks",
		},
		{
			name: "a gate that says ready names the failed un-draft", draft: true, blocker: derive.Merged, checks: "SUCCESS",
			want: "ready to un-draft; the last gh pr ready call has not taken effect yet",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			in := derive.Input{
				Tickets: []derive.Ticket{consumer, blocker},
				Obs: derive.Observation{
					PRs: map[derive.BranchRef]derive.PR{
						key(consumer.Branch): {
							State: derive.Open, IsDraft: tt.draft, HeadOid: "tip",
							Checks: map[string]derive.CheckState{"CI": {Status: "COMPLETED", Conclusion: tt.checks}},
						},
						{Repo: "other", Branch: blocker.Branch}: {State: tt.blocker},
					},
					BranchTips: map[derive.BranchRef]derive.SHA{key("main"): "main-tip"},
				},
				Runs: map[derive.TicketURL]derive.RunSummary{consumer.URL: pushedRun()},
				Verdict: derive.VerdictFacts{PushRows: map[derive.TicketURL]derive.PushRow{
					consumer.URL: {PushedTip: "tip", BaseBranch: "main", BaseSHAAtPush: "main-tip", PushedAt: pushedAt},
				}},
			}
			got := entry(t, deriveSnap(rules, in), consumer.URL)
			wantReady := tt.draft && tt.blocker == derive.Merged && tt.checks == "SUCCESS"
			if got.ReadyToUndraft != wantReady {
				t.Errorf("Derive().Entry(%s).ReadyToUndraft = %t, want %t", consumer.URL, got.ReadyToUndraft, wantReady)
			}
			if !got.OpensAsDraft {
				t.Errorf("Derive().Entry(%s).OpensAsDraft = false, want true", consumer.URL)
			}
			if got.DraftReason != tt.want {
				t.Errorf("Derive().Entry(%s).DraftReason = %q, want %q", consumer.URL, got.DraftReason, tt.want)
			}
		})
	}
}

func TestSnapshot_Offers(t *testing.T) {
	t.Parallel()

	tk := ticket("1", "cc-1")
	snap := deriveSnap(derive.Rules{}, derive.Input{Tickets: []derive.Ticket{tk}})

	tests := []struct {
		name string
		url  derive.TicketURL
		verb derive.Verb
		want bool
	}{
		{name: "a ready ticket offers launch", url: tk.URL, verb: derive.VerbLaunch, want: true},
		{name: "a ready ticket does not offer kill", url: tk.URL, verb: derive.VerbKill},
		{name: "an unknown ticket offers nothing", url: "sandbox://CC-404", verb: derive.VerbLaunch},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := snap.Offers(tt.url, tt.verb); got != tt.want {
				t.Errorf("Offers(%s, %s) = %t, want %t", tt.url, tt.verb, got, tt.want)
			}
		})
	}
}
