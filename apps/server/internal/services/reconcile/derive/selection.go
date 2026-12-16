package derive

type LaunchPick struct {
	URL       TicketURL
	BlockedBy []TicketURL
	Refused   bool
}

type Selection struct {
	InitiallyTicked bool
	Blockers        []TicketURL
	Dependents      []TicketURL
}

func LaunchSelection(picks []LaunchPick) map[TicketURL]Selection {
	in := make(map[TicketURL]bool, len(picks))
	for _, p := range picks {
		in[p.URL] = true
	}
	out := make(map[TicketURL]Selection, len(picks))
	for _, p := range picks {
		sel := out[p.URL]
		sel.InitiallyTicked = !p.Refused
		for _, b := range p.BlockedBy {
			if b == p.URL || !in[b] {
				continue
			}
			sel.Blockers = append(sel.Blockers, b)
			dep := out[b]
			dep.Dependents = append(dep.Dependents, p.URL)
			out[b] = dep
		}
		out[p.URL] = sel
	}
	return out
}
