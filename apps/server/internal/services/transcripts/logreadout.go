package transcripts

import (
	"fmt"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/harness/claude/agentlog"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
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

func StoredWorked(m option.Option[agentlog.RunMetrics]) (WorkedLine, WorkedSummary, bool) {
	if !m.IsSome() || !m.Unwrap().Wall.IsSome() {
		return WorkedLine{}, WorkedSummary{}, false
	}
	stats := runStats{wall: m.Unwrap().Wall.Unwrap(), turns: m.Unwrap().Turns}
	return stats.worked(), WorkedSummary{Wall: FormatShort(stats.wall), Turns: stats.turns}, true
}

func (s runStats) worked() WorkedLine {
	line := WorkedLine{Label: "Worked for " + FormatShort(s.wall)}
	if s.turns > 0 {
		line.Stats = "· " + Plural(s.turns, "turn", "turns")
	}
	return line
}

func FormatShort(d time.Duration) string {
	d = d.Round(time.Second)
	if d < time.Minute {
		return fmt.Sprintf("%ds", d/time.Second)
	}
	if d < time.Hour {
		return fmt.Sprintf("%dm %02ds", d/time.Minute, d%time.Minute/time.Second)
	}
	return fmt.Sprintf("%dh %02dm", d/time.Hour, d%time.Hour/time.Minute)
}
