package derive

import (
	"maps"
	"slices"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/spend"
)

type Interval struct {
	Window                           spend.Window
	Start, End                       time.Time
	UtilizationStart, UtilizationEnd float64
	WeightUSD                        float64
}

func Span(intervals []Interval) (from, to time.Time, ok bool) {
	for _, iv := range intervals {
		if !ok || iv.Start.Before(from) {
			from = iv.Start
		}
		if iv.End.After(to) {
			to = iv.End
		}
		ok = true
	}
	return from, to, ok
}

func Intervals(
	readings []spend.Reading, previous map[spend.Window]spend.Reading, requests []spend.Request,
) []Interval {
	sorted := slices.Clone(readings)
	slices.SortFunc(sorted, func(a, b spend.Reading) int { return a.At.Compare(b.At) })

	latest := make(map[spend.Window]spend.Reading, len(previous))
	maps.Copy(latest, previous)

	var intervals []Interval
	for _, reading := range sorted {
		prev, ok := latest[reading.Window]
		if ok && !reading.At.After(prev.At) {
			continue
		}
		if ok && reading.Utilization >= prev.Utilization {
			intervals = append(intervals, Interval{
				Window: reading.Window, Start: prev.At, End: reading.At,
				UtilizationStart: prev.Utilization, UtilizationEnd: reading.Utilization,
				WeightUSD: SumWeight(requests, prev.At, reading.At),
			})
		}
		latest[reading.Window] = reading
	}
	return intervals
}
