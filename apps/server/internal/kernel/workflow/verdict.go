package workflow

type Verdict string

const (
	VerdictPassed  Verdict = "passed"
	VerdictFailed  Verdict = "failed"
	VerdictSkipped Verdict = "skipped"
)

func (s Step) Verdict(e StepEvidence) Verdict {
	switch {
	case e.Skipped:
		return VerdictSkipped
	case s.Passed(e):
		return VerdictPassed
	}
	return VerdictFailed
}
