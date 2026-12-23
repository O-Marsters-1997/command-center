package workflow

import "github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"

type Verdict string

const (
	VerdictPassed  Verdict = "passed"
	VerdictFailed  Verdict = "failed"
	VerdictSkipped Verdict = "skipped"
)

func (s Step) Verdict(e StepEvidence) option.Option[Verdict] {
	switch {
	case e.Skipped:
		return option.Some(VerdictSkipped)
	case len(s.Routes) > 0 && s.Command == CommandNone:
		return e.Reported
	case s.Passed(e):
		return option.Some(VerdictPassed)
	}
	return option.Some(VerdictFailed)
}
