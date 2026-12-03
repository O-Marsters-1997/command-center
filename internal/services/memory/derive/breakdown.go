package memory

import (
	"cmp"
	"maps"
	"slices"
)

type RunShare struct {
	RunID int64
	RSS   int64
	Procs []ProcFact
}

type Breakdown struct {
	Runs  []RunShare
	Other int64
}

func BreakdownOf(peak BucketPeak, procs []ProcFact) Breakdown {
	byRun := map[int64]*RunShare{}
	var sum int64
	for _, p := range procs {
		r := byRun[p.RunID]
		if r == nil {
			r = &RunShare{RunID: p.RunID}
			byRun[p.RunID] = r
		}
		r.RSS += p.RSS
		r.Procs = append(r.Procs, p)
		sum += p.RSS
	}
	runs := make([]RunShare, 0, len(byRun))
	for r := range maps.Values(byRun) {
		slices.SortFunc(r.Procs, func(a, b ProcFact) int {
			return cmp.Or(cmp.Compare(b.RSS, a.RSS), cmp.Compare(a.Pid, b.Pid))
		})
		runs = append(runs, *r)
	}
	slices.SortFunc(runs, func(a, b RunShare) int {
		return cmp.Or(cmp.Compare(b.RSS, a.RSS), cmp.Compare(a.RunID, b.RunID))
	})
	return Breakdown{Runs: runs, Other: max(0, peak.Used-sum)}
}

type RunPeak struct {
	RSS, Total int64
}

func (p RunPeak) Heavy() bool {
	return p.Total > 0 && float64(p.RSS) >= SpikeRatio*float64(p.Total)
}
