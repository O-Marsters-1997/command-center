package view

import (
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/workflow"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
)

func TestBuildTrace(t *testing.T) {
	base := time.Date(2026, 1, 2, 3, 0, 0, 0, time.UTC)
	at := func(m int) time.Time { return base.Add(time.Duration(m) * time.Minute) }
	encode := func(p interface{ Encode() (string, error) }) string {
		s, err := p.Encode()
		if err != nil {
			t.Fatalf("encode payload: %v", err)
		}
		return s
	}
	runs := []reconcile.TraceRun{
		{ID: 7, Step: "implement", Workflow: "v1", Revision: 2, LaunchID: 4, Verdict: "passed",
			Cost: option.Some(0.5), Started: at(1), Ended: option.Some(at(4))},
		{ID: 8, Step: "implement", Workflow: "v1", Revision: 2, LaunchID: 4, Started: at(6),
			Cause: reconcile.Cause{Kind: workflow.CauseRound, Step: "check", Verdict: workflow.VerdictFailed}},
	}
	events := []reconcile.Event{
		{At: at(1), Kind: reconcile.EventStepQueued, Detail: encode(reconcile.StepQueuedPayload{
			Workflow: "v1", Revision: 2, Step: "implement"})},
		{At: at(5), Kind: reconcile.EventInputReceived, Detail: encode(reconcile.InputReceivedPayload{
			Kind: "message", Key: "m1"})},
		{At: at(5), Kind: reconcile.EventStepQueued, Detail: encode(reconcile.StepQueuedPayload{
			Workflow: "v1", Revision: 2, Step: "implement", InputKey: "m1"})},
		{At: at(7), Kind: reconcile.EventStepQueued, Detail: encode(reconcile.StepQueuedPayload{
			Workflow: "v1", Revision: 2, Step: "check",
			Cause: reconcile.Cause{Kind: workflow.CauseInput, Input: reconcile.InputCILog}})},
		{At: at(9), Kind: reconcile.EventFactoryDone, Detail: encode(reconcile.FactoryDonePayload{
			Workflow: "v1", Revision: 2, PRFromStep: true})},
		{At: at(10), Kind: reconcile.EventPRMerged, Detail: "merged"},
	}

	got := buildTrace("t", runs, events)

	run7, run8 := int64(7), int64(8)
	dur, spend := "3m0s", 0.5
	want := Trace{Ticket: "t", Launch: 4, Workflow: "v1", Revision: 2, Entries: []TraceEntry{
		{At: stamp(at(1)), Kind: "step_queued", Step: "implement", Detail: "v1 r2"},
		{At: stamp(at(1)), Kind: "run", RunID: &run7, Step: "implement", Verdict: "passed", Duration: &dur, Spend: &spend,
			Cause: "cause not recorded"},
		{At: stamp(at(5)), Kind: "input_received", RunID: &run8, Input: "message", InputKey: "m1"},
		{At: stamp(at(5)), Kind: "step_queued", Step: "implement", InputKey: "m1", Detail: "v1 r2"},
		{At: stamp(at(6)), Kind: "run", RunID: &run8, Step: "implement", Cause: "fix round: check failed"},
		{At: stamp(at(7)), Kind: "step_queued", Step: "check", Detail: "v1 r2", Cause: "input ci_log"},
		{At: stamp(at(9)), Kind: "factory_done", Detail: "v1 r2, PR from step"},
		{At: stamp(at(10)), Kind: "settled", Detail: "merged"},
	}}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("buildTrace() mismatch (-want +got):\n%s", diff)
	}
}
