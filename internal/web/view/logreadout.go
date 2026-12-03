package view

import (
	"fmt"
	"time"

	"github.com/O-Marsters-1997/command-center/internal/plan/agentlog"
	"github.com/O-Marsters-1997/command-center/internal/plan/option"
	"github.com/O-Marsters-1997/command-center/internal/services/transcripts"
)

type WorkedLine struct {
	Label string `json:"label"`
	Stats string `json:"stats"`
}

type WorkedSummary struct {
	Wall  string `json:"wall"`
	Turns int    `json:"turns"`
}

type runStats struct {
	wall  time.Duration
	turns int
}

func measure(run agentlog.Run) runStats {
	stats := runStats{wall: run.End}
	for _, phase := range run.Phases {
		stats.turns += phase.Turns
	}
	if run.Result.IsSome() {
		r := run.Result.Unwrap()
		stats.wall = r.Duration
		stats.turns = r.Turns
	}
	return stats
}

func storedStats(m option.Option[agentlog.RunMetrics]) (runStats, bool) {
	if !m.IsSome() || !m.Unwrap().Wall.IsSome() {
		return runStats{}, false
	}
	return runStats{wall: m.Unwrap().Wall.Unwrap(), turns: m.Unwrap().Turns}, true
}

func (s runStats) worked() WorkedLine {
	line := WorkedLine{Label: "Worked for " + formatShort(s.wall)}
	if s.turns > 0 {
		line.Stats = "· " + transcripts.Plural(s.turns, "turn", "turns")
	}
	return line
}

func formatShort(d time.Duration) string {
	d = d.Round(time.Second)
	if d < time.Minute {
		return fmt.Sprintf("%ds", d/time.Second)
	}
	if d < time.Hour {
		return fmt.Sprintf("%dm %02ds", d/time.Minute, d%time.Minute/time.Second)
	}
	return fmt.Sprintf("%dh %02dm", d/time.Hour, d%time.Hour/time.Minute)
}
