package derive

func StackDepth(branch string, baseByBranch map[string]string) int {
	depth := 0
	visited := map[string]bool{branch: true}
	for {
		base := baseByBranch[branch]
		if base == "" || base == DefaultBaseBranch || visited[base] {
			return depth
		}
		visited[base] = true
		depth++
		branch = base
	}
}

func WaveCount(blocking map[TicketURL][]TicketURL) int {
	count := 0
	for _, wave := range WaveNumbers(blocking) {
		count = max(count, wave)
	}
	return count
}

func WaveDepths(blocking map[TicketURL][]TicketURL) map[TicketURL]int {
	depths := WaveNumbers(blocking)
	for url := range depths {
		depths[url]--
	}
	return depths
}

func WaveNumbers(blocking map[TicketURL][]TicketURL) map[TicketURL]int {
	depth := make(map[TicketURL]int, len(blocking))
	visiting := make(map[TicketURL]bool, len(blocking))
	var depthOf func(url TicketURL) int
	depthOf = func(url TicketURL) int {
		if d, ok := depth[url]; ok {
			return d
		}
		if visiting[url] {
			return 0
		}
		visiting[url] = true
		d := 0
		for _, blocker := range blocking[url] {
			if _, in := blocking[blocker]; in {
				d = max(d, depthOf(blocker)+1)
			}
		}
		visiting[url] = false
		depth[url] = d
		return d
	}
	waves := make(map[TicketURL]int, len(blocking))
	for url := range blocking {
		waves[url] = depthOf(url) + 1
	}
	return waves
}
