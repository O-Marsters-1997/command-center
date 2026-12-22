package workflow

type CauseKind string

const (
	CauseStart CauseKind = "start" // first run of the step in this pass
	CauseRound CauseKind = "round" // a fix round
	CauseStale CauseKind = "stale" // its last verdict went stale
	CauseInput CauseKind = "input" // red CI, comments, a conflict or a message
)

type Cause struct {
	Kind    CauseKind
	Step    StepName  // CauseRound: the judging step
	Verdict Verdict   // CauseRound: what it reported
	Input   InputKind // CauseInput
}

func causeAfterFix(fix StepRun, judged StepName) Cause {
	if fix.Input != InputNone {
		return Cause{Kind: CauseInput, Input: fix.Input}
	}
	return Cause{Kind: CauseRound, Step: judged, Verdict: VerdictFailed}
}

func causeForward(pass []StepRun, next StepName) Cause {
	for _, r := range pass {
		if r.Step == next {
			return pass[len(pass)-1].Cause
		}
	}
	return Cause{Kind: CauseStart}
}
