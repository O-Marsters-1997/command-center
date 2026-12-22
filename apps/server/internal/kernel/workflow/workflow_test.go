package workflow_test

import (
	"strings"
	"testing"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/delivery"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/workflow"
)

func testWorkflow() workflow.Workflow {
	return workflow.Workflow{
		MaxFixRounds: 2,
		OnFailure:    option.Some(workflow.StepName("fix")),
		Messages:     "implement",
		Steps: []workflow.Step{
			{Name: "setup", Command: workflow.CommandSetup},
			{Name: "implement", Resumes: true},
			{Name: "check", Command: workflow.CommandVerify},
			{Name: "fix", Resumes: true},
			{Name: "pr"},
		},
	}
}

func TestWorkflow_Next(t *testing.T) {
	t.Parallel()

	w := testWorkflow()
	ok := workflow.StepEvidence{ExitCode: option.Some(0), Commits: 1}
	bad := workflow.StepEvidence{ExitCode: option.Some(1)}
	skipped := workflow.StepEvidence{ExitCode: option.Some(0), Skipped: true}
	run := func(step workflow.StepName, e workflow.StepEvidence) workflow.StepRun {
		return workflow.StepRun{Step: step, Evidence: e}
	}

	tests := []struct {
		name   string
		pass   []workflow.StepRun
		kind   workflow.NextKind
		step   workflow.StepName
		round  int
		reason string
	}{
		{name: "empty pass runs the first step", kind: workflow.NextRun, step: "setup"},
		{
			name: "passed step runs the next",
			pass: []workflow.StepRun{run("setup", ok)},
			kind: workflow.NextRun, step: "implement",
		},
		{
			name: "skipped command step passes",
			pass: []workflow.StepRun{run("setup", ok), run("implement", ok), run("check", skipped)},
			kind: workflow.NextRun, step: "pr",
		},
		{
			name: "failed check runs fix",
			pass: []workflow.StepRun{run("setup", ok), run("implement", ok), run("check", bad)},
			kind: workflow.NextRun, step: "fix", round: 1,
		},
		{
			name: "fix re-runs check",
			pass: []workflow.StepRun{run("setup", ok), run("implement", ok), run("check", bad), run("fix", ok)},
			kind: workflow.NextRun, step: "check", round: 1,
		},
		{
			name: "third failure parks naming the step",
			pass: []workflow.StepRun{
				run("setup", ok), run("implement", ok),
				run("check", bad), run("fix", ok), run("check", bad), run("fix", ok), run("check", bad),
			},
			kind: workflow.NextPark, reason: "still failing after 2 fix rounds",
		},
		{
			name: "fix that fails parks naming fix",
			pass: []workflow.StepRun{run("setup", ok), run("implement", ok), run("check", bad), run("fix", bad)},
			kind: workflow.NextPark, reason: "step fix",
		},
		{
			name: "final step with commits is done",
			pass: []workflow.StepRun{run("setup", ok), run("pr", ok)},
			kind: workflow.NextDone,
		},
		{
			name: "final step without commits parks",
			pass: []workflow.StepRun{run("setup", ok), run("pr", bad)},
			kind: workflow.NextPark, reason: "step pr",
		},
		{
			name: "asked step parks",
			pass: []workflow.StepRun{run("setup", ok), run("implement", workflow.StepEvidence{Asked: true, Commits: 1})},
			kind: workflow.NextPark, reason: "asked",
		},
		{
			name: "a pass starts at the latest first step",
			pass: []workflow.StepRun{run("setup", ok), run("pr", bad), run("setup", ok)},
			kind: workflow.NextRun, step: "implement",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := w.Next(tt.pass, workflow.Input{})
			if got.Kind != tt.kind {
				t.Fatalf("Next kind = %v, want %v (reason %q)", got.Kind, tt.kind, got.Reason)
			}
			switch {
			case tt.step == "" && got.Step.IsSome():
				t.Errorf("Next step = %q, want none", got.Step.Unwrap().Name)
			case tt.step != "" && (got.Step.IsNone() || got.Step.Unwrap().Name != tt.step):
				t.Errorf("Next step = %v, want %q", got.Step, tt.step)
			}
			if got.Round != tt.round {
				t.Errorf("Next round = %d, want %d", got.Round, tt.round)
			}
			if !strings.Contains(string(got.Reason), tt.reason) {
				t.Errorf("Next reason = %q, want it to contain %q", got.Reason, tt.reason)
			}
		})
	}
}

func TestWorkflow_Next_input(t *testing.T) {
	t.Parallel()

	w := testWorkflow()
	ok := workflow.StepEvidence{ExitCode: option.Some(0), Commits: 1}
	history := []workflow.StepRun{
		{Step: "setup", Evidence: ok},
		{Step: "implement", Evidence: ok, Session: "s1"},
		{Step: "check", Evidence: ok},
	}
	msg := workflow.Input{Kind: workflow.InputMessage, Key: "m1", Message: "hi"}

	t.Run("a message resumes the messages step's session", func(t *testing.T) {
		t.Parallel()
		got := w.Next(history, msg)
		if got.Kind != workflow.NextRun || got.Step.Unwrap().Name != "implement" {
			t.Fatalf("Next = %+v, want run implement", got)
		}
		if got.Resume != option.Some("s1") {
			t.Errorf("Next resume = %v, want s1", got.Resume)
		}
		if got.Input.Key != "m1" {
			t.Errorf("Next input key = %q, want m1", got.Input.Key)
		}
	})
	t.Run("a red CI log goes to the failure step", func(t *testing.T) {
		t.Parallel()
		got := w.Next(history, workflow.Input{Kind: workflow.InputCILog, Key: "c1", CILog: option.Some("boom")})
		if got.Kind != workflow.NextRun || got.Step.Unwrap().Name != "fix" {
			t.Fatalf("Next = %+v, want run fix", got)
		}
	})
	t.Run("red CI counts against the fix rounds", func(t *testing.T) {
		t.Parallel()
		ci := workflow.Input{Kind: workflow.InputCILog, Key: "c9", CILog: option.Some("boom")}
		fix := workflow.StepRun{Step: "fix", Evidence: ok, Input: workflow.InputCILog}
		tests := []struct {
			name      string
			maxRounds int
			fixRuns   int
			noFix     bool
			kind      workflow.NextKind
			round     int
		}{
			{name: "first round", maxRounds: 2, kind: workflow.NextRun, round: 1},
			{name: "last round", maxRounds: 2, fixRuns: 1, kind: workflow.NextRun, round: 2},
			{name: "budget spent", maxRounds: 2, fixRuns: 2, kind: workflow.NextPark},
			{name: "no maxFixRounds parks", maxRounds: 0, kind: workflow.NextPark},
			{name: "no onFailure step parks without maxFixRounds", maxRounds: 0, noFix: true, kind: workflow.NextPark},
			{name: "no onFailure step runs messages within budget", maxRounds: 1, noFix: true, kind: workflow.NextRun, round: 1},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()
				w := testWorkflow()
				w.MaxFixRounds = tt.maxRounds
				if tt.noFix {
					w.OnFailure = option.None[workflow.StepName]()
				}
				h := append([]workflow.StepRun{}, history...)
				for range tt.fixRuns {
					h = append(h, fix)
				}
				got := w.Next(h, ci)
				if got.Kind != tt.kind || got.Round != tt.round {
					t.Errorf("Next = %+v, want kind %v round %d", got, tt.kind, tt.round)
				}
			})
		}
	})
	t.Run("red CI rounds survive the messages step being the first step", func(t *testing.T) {
		t.Parallel()
		w := workflow.Workflow{
			MaxFixRounds: 2,
			Messages:     "implement",
			Steps:        []workflow.Step{{Name: "implement", Resumes: true}},
		}
		ci := workflow.StepRun{Step: "implement", Evidence: ok, Input: workflow.InputCILog}
		h := []workflow.StepRun{{Step: "implement", Evidence: ok}, ci, ci}
		got := w.Next(h, workflow.Input{Kind: workflow.InputCILog, Key: "c9", CILog: option.Some("boom")})
		if got.Kind != workflow.NextPark {
			t.Errorf("Next = %+v, want park", got)
		}
	})
	t.Run("an answered input is ignored", func(t *testing.T) {
		t.Parallel()
		answered := append([]workflow.StepRun{}, history...)
		answer := workflow.StepRun{Step: "implement", Evidence: ok, InputKey: "m1", Input: workflow.InputMessage}
		answered = append(answered, answer)
		got := w.Next(answered, msg)
		if got.Kind != workflow.NextRun || got.Step.Unwrap().Name != "check" {
			t.Fatalf("Next = %+v, want run check", got)
		}
	})
	t.Run("a workflow without a messages step parks", func(t *testing.T) {
		t.Parallel()
		w := testWorkflow()
		w.Messages = ""
		if got := w.Next(history, msg); got.Kind != workflow.NextPark {
			t.Fatalf("Next kind = %v, want park", got.Kind)
		}
	})
}

func TestWorkflow_Next_cause(t *testing.T) {
	t.Parallel()

	w := testWorkflow()
	ok := workflow.StepEvidence{ExitCode: option.Some(0), Commits: 1}
	bad := workflow.StepEvidence{ExitCode: option.Some(1)}
	run := func(step workflow.StepName, e workflow.StepEvidence) workflow.StepRun {
		return workflow.StepRun{Step: step, Evidence: e}
	}
	failedCheck := []workflow.StepRun{run("setup", ok), run("implement", ok), run("check", bad)}
	start := workflow.Cause{Kind: workflow.CauseStart}
	round := workflow.Cause{Kind: workflow.CauseRound, Step: "check", Verdict: workflow.VerdictFailed}
	red := workflow.Cause{Kind: workflow.CauseInput, Input: workflow.InputCILog}
	ciFix := workflow.StepRun{Step: "fix", Evidence: ok, Input: workflow.InputCILog, Cause: red}
	message := workflow.StepRun{
		Step: "implement", Evidence: ok, Input: workflow.InputMessage,
		Cause: workflow.Cause{Kind: workflow.CauseInput, Input: workflow.InputMessage},
	}

	tests := []struct {
		name string
		pass []workflow.StepRun
		in   workflow.Input
		want workflow.Cause
	}{
		{name: "first step", want: start},
		{name: "next step", pass: failedCheck[:2], want: start},
		{name: "fix step", pass: failedCheck, want: round},
		{name: "check after the fix", pass: append(failedCheck[:3:3], run("fix", ok)), want: round},
		{
			name: "step not yet run after a round",
			pass: append(failedCheck[:3:3], run("fix", ok), run("check", ok)),
			want: start,
		},
		{name: "input", pass: failedCheck[:2], in: workflow.Input{Kind: workflow.InputConflict, Key: "k"},
			want: workflow.Cause{Kind: workflow.CauseInput, Input: workflow.InputConflict}},
		{name: "check after a red CI fix", pass: append(failedCheck[:2:2], run("check", ok), ciFix), want: red},
		{
			name: "check repeated after a message",
			pass: []workflow.StepRun{run("setup", ok), run("implement", ok), run("check", ok), message},
			want: message.Cause,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := w.Next(tt.pass, tt.in).Cause; got != tt.want {
				t.Errorf("Next cause = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestStep_Passed(t *testing.T) {
	t.Parallel()

	verify := workflow.Step{Command: workflow.CommandVerify}
	writer := workflow.Step{Writes: true}
	tests := []struct {
		name string
		step workflow.Step
		e    workflow.StepEvidence
		want bool
	}{
		{"command exit zero", verify, workflow.StepEvidence{ExitCode: option.Some(0)}, true},
		{"command exit non-zero", verify, workflow.StepEvidence{ExitCode: option.Some(1)}, false},
		{"command without exit", verify, workflow.StepEvidence{}, false},
		{"command skipped", verify, workflow.StepEvidence{Skipped: true}, true},
		{"writer with handoff", writer, workflow.StepEvidence{Handoff: option.Some("notes")}, true},
		{"writer with findings", writer, workflow.StepEvidence{Handoff: option.Some("FINDINGS: x")}, false},
		{"writer without handoff", writer, workflow.StepEvidence{}, false},
		{"editor with commits", workflow.Step{}, workflow.StepEvidence{Commits: 1}, true},
		{"editor without commits", workflow.Step{}, workflow.StepEvidence{}, false},
		{"asked editor", workflow.Step{}, workflow.StepEvidence{Commits: 1, Asked: true}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := tt.step.Passed(tt.e); got != tt.want {
				t.Errorf("Passed(%+v) = %v, want %v", tt.e, got, tt.want)
			}
		})
	}
}

func TestComposeStep(t *testing.T) {
	t.Parallel()

	ticket := workflow.Ticket{URL: "https://example.test/issues/7"}
	pass := []workflow.StepRun{
		{Step: "read", Evidence: workflow.StepEvidence{Handoff: option.Some("first notes")}},
		{Step: "implement"},
		{Step: "review", Evidence: workflow.StepEvidence{Handoff: option.Some("second notes")}},
	}
	got := workflow.ComposeStep(ticket, workflow.Step{Prompt: "Do the thing."}, pass)

	rest := got
	for _, want := range []string{"Do the thing.", string(ticket.URL), "first notes", "second notes"} {
		i := strings.Index(rest, want)
		if i < 0 {
			t.Fatalf("ComposeStep() = %q, want %q in order", got, want)
		}
		rest = rest[i+len(want):]
	}
}

func TestComposeStep_ticketSections(t *testing.T) {
	t.Parallel()

	ticket := workflow.Ticket{
		URL: "sandbox://CC-2", WorkedExampleBranch: "cc-1-first", LaunchContext: "prefer table tests",
	}
	got := workflow.ComposeStep(ticket, workflow.Step{Prompt: "Do the thing."}, nil)

	rest := got
	for _, want := range []string{
		"sandbox://CC-2", "## Worked example: cc-1-first", "git diff main...cc-1-first", "prefer table tests",
	} {
		i := strings.Index(rest, want)
		if i < 0 {
			t.Fatalf("ComposeStep() = %q, want %q in order", got, want)
		}
		rest = rest[i+len(want):]
	}
	if strings.Contains(got, "/implement") {
		t.Errorf("ComposeStep() = %q, want no /implement instruction", got)
	}
}

func TestWorkflow_Next_pullRequest(t *testing.T) {
	t.Parallel()

	w := testWorkflow()
	w.PullRequest = option.Some(workflow.StepName("pr"))
	pass := func(handoff string) []workflow.StepRun {
		return []workflow.StepRun{
			{Step: "setup", Evidence: workflow.StepEvidence{ExitCode: option.Some(0)}},
			{Step: "implement", Evidence: workflow.StepEvidence{ExitCode: option.Some(0)}},
			{Step: "check", Evidence: workflow.StepEvidence{ExitCode: option.Some(0)}},
			{Step: "pr", Evidence: workflow.StepEvidence{
				ExitCode: option.Some(0), Commits: 1, Handoff: option.Some(handoff),
			}},
		}
	}

	t.Run("done carries the PR step's title and body", func(t *testing.T) {
		t.Parallel()
		got := w.Next(pass("Add x\n\nWhy x."), workflow.Input{})
		want := delivery.PullRequest{Title: "Add x", Body: "Why x."}
		if got.Kind != workflow.NextDone || got.PR.IsNone() || got.PR.Unwrap() != want {
			t.Errorf("Next() = %+v, want done with PR Add x / Why x.", got)
		}
	})

	t.Run("an empty body leaves no PR", func(t *testing.T) {
		t.Parallel()
		if got := w.Next(pass("Add x"), workflow.Input{}); got.Kind != workflow.NextDone || got.PR.IsSome() {
			t.Errorf("Next() = %+v, want done with no PR", got)
		}
	})

	t.Run("a factory with no PR step leaves no PR", func(t *testing.T) {
		t.Parallel()
		w := testWorkflow()
		if got := w.Next(pass("Add x\n\nWhy x."), workflow.Input{}); got.Kind != workflow.NextDone || got.PR.IsSome() {
			t.Errorf("Next() = %+v, want done with no PR", got)
		}
	})
}

func TestWorkflow_Next_finalCheck(t *testing.T) {
	t.Parallel()

	w := workflow.Workflow{Steps: []workflow.Step{
		{Name: "implement"},
		{Name: "check", Command: workflow.CommandVerify},
	}}
	implement := workflow.StepRun{Step: "implement", Evidence: workflow.StepEvidence{Commits: 1}}
	check := func(e workflow.StepEvidence) []workflow.StepRun {
		return []workflow.StepRun{implement, {Step: "check", Evidence: e}}
	}

	tests := []struct {
		name string
		pass []workflow.StepRun
		want workflow.NextKind
	}{
		{"a passing check is done", check(workflow.StepEvidence{ExitCode: option.Some(0), Commits: 1}), workflow.NextDone},
		{
			"a skipped check is done",
			check(workflow.StepEvidence{ExitCode: option.Some(0), Commits: 1, Skipped: true}),
			workflow.NextDone,
		},
		{"a failing check parks", check(workflow.StepEvidence{ExitCode: option.Some(1), Commits: 1}), workflow.NextPark},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := w.Next(tt.pass, workflow.Input{}); got.Kind != tt.want {
				t.Errorf("Next kind = %v, want %v", got.Kind, tt.want)
			}
		})
	}
}
