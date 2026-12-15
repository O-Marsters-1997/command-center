package derive_test

import (
	"slices"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
)

var equateOptions = cmpopts.EquateComparable(option.Option[time.Time]{}, option.Option[derive.RunID]{})

var allGlyphWords = []derive.GlyphWord{
	derive.GlyphFailed, derive.GlyphAttention, derive.GlyphRunning, derive.GlyphPending,
	derive.GlyphChecking, derive.GlyphReady, derive.GlyphBlocked, derive.GlyphDone,
}

func TestStatusOf(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	at := now.Add(-10 * time.Minute)
	consumed := now.Add(-8 * time.Minute)
	finished := now.Add(-5 * time.Minute)

	base := derive.IntentRecord{ID: 1, Ticket: "sandbox://T-1", Verb: derive.VerbRefresh, QueuedBy: derive.QueuedByOwner,
		At: at}
	held := base
	held.HoldUntil = now.Add(time.Minute)
	elapsed := base
	elapsed.HoldUntil = now.Add(-time.Second)
	picked := base
	picked.ConsumedAt = option.Some(consumed)
	agent := picked
	agent.Verb = derive.VerbReRun
	agent.Run = option.Some(derive.RunID(7))
	gitDone := picked
	gitDone.FinishedAt = option.Some(finished)
	gitDone.Outcome = derive.IntentDone
	gitFailed := gitDone
	gitFailed.Outcome = derive.IntentFailed
	gitFailed.Detail = "merge conflict"
	withdrawn := picked
	withdrawn.Outcome = derive.IntentWithdrawn
	withdrawn.FinishedAt = option.Some(consumed)

	stale := agent
	stale.Outcome = derive.IntentFailed
	closedAgent := agent
	closedAgent.Outcome = derive.IntentDone
	closedAgent.FinishedAt = option.Some(finished)
	queuedWithdrawn := base
	queuedWithdrawn.Outcome = derive.IntentWithdrawn
	queuedWithdrawn.ConsumedAt = option.Some(finished)

	ended := func(o derive.Outcome) option.Option[derive.RunSummary] {
		return option.Some(derive.RunSummary{ID: 7, Outcome: option.Some(o), EndedAt: option.Some(finished)})
	}
	noRun := option.None[derive.RunSummary]()
	runningRun := option.Some(derive.RunSummary{ID: 7})

	pending := func(p derive.IntentPhase) derive.IntentStatus {
		return derive.IntentStatus{Phase: p, Glyph: derive.GlyphPending}
	}
	running := derive.IntentStatus{Phase: derive.PhaseRunning, Glyph: derive.GlyphRunning}
	finishedDone := derive.IntentStatus{
		Phase: derive.PhaseFinished, Outcome: derive.IntentDone, Glyph: derive.GlyphDone, Ended: option.Some(finished),
	}
	finishedFailed := derive.IntentStatus{
		Phase: derive.PhaseFinished, Outcome: derive.IntentFailed, Glyph: derive.GlyphFailed, Ended: option.Some(finished),
	}
	failedWithDetail := finishedFailed
	failedWithDetail.Detail = "merge conflict"
	withdrawnAt := func(end time.Time) derive.IntentStatus {
		return derive.IntentStatus{
			Phase: derive.PhaseFinished, Outcome: derive.IntentWithdrawn, Glyph: derive.GlyphPending, Ended: option.Some(end),
		}
	}

	tests := []struct {
		name string
		rec  derive.IntentRecord
		run  option.Option[derive.RunSummary]
		want derive.IntentStatus
	}{
		{"queued", base, noRun, pending(derive.PhaseQueued)},
		{"held", held, noRun, pending(derive.PhaseHeld)},
		{"hold elapsed", elapsed, noRun, pending(derive.PhaseQueued)},
		{"picked up git verb", picked, noRun, pending(derive.PhasePickedUp)},
		{"running agent verb", agent, runningRun, running},
		{"agent run not loaded", agent, noRun, running},
		{"running ignores stored outcome", stale, runningRun, running},
		{"agent run replaced by a newer one", closedAgent, noRun, finishedDone},
		{"withdrawn from queue", queuedWithdrawn, noRun, withdrawnAt(finished)},
		{"done git verb", gitDone, noRun, finishedDone},
		{"failed with detail", gitFailed, noRun, failedWithDetail},
		{"withdrawn", withdrawn, noRun, withdrawnAt(consumed)},
		{"agent run pushed", agent, ended(derive.OutcomePush), finishedDone},
		{"agent run continued", agent, ended(derive.OutcomeContinued), finishedDone},
		{"agent run passed", agent, ended(derive.OutcomePassed), finishedDone},
		{"agent run failed", agent, ended(derive.OutcomeFailed), finishedFailed},
		{"agent run asked", agent, ended(derive.OutcomeAsked), finishedFailed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := derive.StatusOf(tt.rec, tt.run, now)
			want := tt.want
			want.Record = tt.rec
			if diff := cmp.Diff(want, got, equateOptions); diff != "" {
				t.Errorf("StatusOf() mismatch (-want +got):\n%s", diff)
			}
			if !slices.Contains(allGlyphWords, got.Glyph) {
				t.Errorf("StatusOf().Glyph = %q, want one of the eight words", got.Glyph)
			}
		})
	}
}

func TestTrail(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	at := now.Add(-10 * time.Minute)
	consumed := now.Add(-8 * time.Minute)
	finished := now.Add(-5 * time.Minute)
	noRun := option.None[derive.RunSummary]()

	base := derive.IntentRecord{Verb: derive.VerbRefresh, At: at}
	held := base
	held.HoldUntil = now.Add(time.Minute)
	git := base
	git.ConsumedAt = option.Some(consumed)
	git.FinishedAt = option.Some(finished)
	git.Outcome = derive.IntentDone
	agent := base
	agent.Verb = derive.VerbFollowUp
	agent.ConsumedAt = option.Some(consumed)
	agent.Run = option.Some(derive.RunID(3))
	withdrawn := git
	withdrawn.Outcome = derive.IntentWithdrawn
	withdrawn.FinishedAt = option.Some(consumed)
	failedRun := option.Some(derive.RunSummary{Outcome: option.Some(derive.OutcomeFailed), EndedAt: option.Some(finished)})

	tests := []struct {
		name string
		st   derive.IntentStatus
		want []derive.IntentStep
	}{
		{"queued", derive.StatusOf(base, noRun, now), []derive.IntentStep{
			{Phase: derive.PhaseQueued, At: at}}},
		{"held", derive.StatusOf(held, noRun, now), []derive.IntentStep{
			{Phase: derive.PhaseQueued, At: at}, {Phase: derive.PhaseHeld, At: at}}},
		{"git verb skips running", derive.StatusOf(git, noRun, now), []derive.IntentStep{
			{Phase: derive.PhaseQueued, At: at}, {Phase: derive.PhasePickedUp, At: consumed},
			{Phase: derive.PhaseFinished, Outcome: derive.IntentDone, At: finished}}},
		{"agent verb running", derive.StatusOf(agent, noRun, now), []derive.IntentStep{
			{Phase: derive.PhaseQueued, At: at}, {Phase: derive.PhasePickedUp, At: consumed},
			{Phase: derive.PhaseRunning, At: consumed}}},
		{"agent verb finished", derive.StatusOf(agent, failedRun, now), []derive.IntentStep{
			{Phase: derive.PhaseQueued, At: at}, {Phase: derive.PhasePickedUp, At: consumed},
			{Phase: derive.PhaseRunning, At: consumed},
			{Phase: derive.PhaseFinished, Outcome: derive.IntentFailed, At: finished}}},
		{"withdrawn skips picked up", derive.StatusOf(withdrawn, noRun, now), []derive.IntentStep{
			{Phase: derive.PhaseQueued, At: at},
			{Phase: derive.PhaseFinished, Outcome: derive.IntentWithdrawn, At: consumed}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := derive.Trail(tt.st)
			if diff := cmp.Diff(tt.want, got, equateOptions); diff != "" {
				t.Errorf("Trail() mismatch (-want +got):\n%s", diff)
			}
			if !slices.IsSortedFunc(got, func(a, b derive.IntentStep) int { return a.At.Compare(b.At) }) {
				t.Errorf("Trail() not in time order: %v", got)
			}
		})
	}
}
