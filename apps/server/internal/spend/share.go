package spend

func Pct(utilization float64) int { return int(utilization*100 + 0.5) }

func Paused(fiveHourUtilization float64, limit5h int) bool {
	return limit5h > 0 && Pct(fiveHourUtilization) >= limit5h
}

// Share returns cc's portion of a window's utilization, clamped to [0, totalPct].
func Share(totalPct int, f Factor, ccUSD float64) int {
	if !f.Known() {
		return 0
	}
	return max(0, min(Pct(ccUSD*f.Value), totalPct))
}

func PctWeek(usd, factor float64) float64 { return usd * factor * 100 }

func KindPctWeek(agentUSD, followUpUSD, factor float64) (agent, followUp, total float64) {
	agent = PctWeek(agentUSD, factor)
	followUp = PctWeek(followUpUSD, factor)
	return agent, followUp, agent + followUp
}
