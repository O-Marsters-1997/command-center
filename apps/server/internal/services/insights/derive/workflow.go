package derive

import (
	"cmp"
	"slices"
)

type StepStats struct {
	Workflow    string
	Revision    int
	Step        string
	Runs        int
	PassRate    float64
	MeanRounds  float64
	MeanSeconds float64
	Spend       float64
	ParkRate    float64
}

type StepRunFact struct {
	Workflow string
	Revision int
	Step     string
	Round    int
	Verdict  string
	Seconds  float64
	Spend    float64
}

type StepParkFact struct {
	Workflow string
	Revision int
	Step     string
}

type stepKey struct {
	workflow string
	revision int
	step     string
}

func DeriveStepStats(runs []StepRunFact, parks []StepParkFact) []StepStats {
	type acc struct {
		StepStats
		judged, passed, rounds, parks int
		seconds                       float64
	}
	byKey := make(map[stepKey]*acc)
	get := func(k stepKey) *acc {
		a := byKey[k]
		if a == nil {
			a = &acc{StepStats: StepStats{Workflow: k.workflow, Revision: k.revision, Step: k.step}}
			byKey[k] = a
		}
		return a
	}
	for _, r := range runs {
		a := get(stepKey{r.Workflow, r.Revision, r.Step})
		a.Runs++
		a.rounds += r.Round
		a.seconds += r.Seconds
		a.Spend += r.Spend
		if r.Verdict == "passed" || r.Verdict == "failed" {
			a.judged++
		}
		if r.Verdict == "passed" {
			a.passed++
		}
	}
	for _, p := range parks {
		if p.Step == "" {
			continue
		}
		get(stepKey{p.Workflow, p.Revision, p.Step}).parks++
	}
	out := make([]StepStats, 0, len(byKey))
	for _, a := range byKey {
		if a.judged > 0 {
			a.PassRate = float64(a.passed) / float64(a.judged)
		}
		if a.Runs > 0 {
			a.MeanRounds = float64(a.rounds) / float64(a.Runs)
			a.MeanSeconds = a.seconds / float64(a.Runs)
			a.ParkRate = float64(a.parks) / float64(a.Runs)
		}
		out = append(out, a.StepStats)
	}
	slices.SortFunc(out, func(a, b StepStats) int {
		return cmp.Or(cmp.Compare(a.Workflow, b.Workflow), cmp.Compare(a.Revision, b.Revision), cmp.Compare(a.Step, b.Step))
	})
	return out
}
