package derive

type AutoFollowUp struct {
	Ticket TicketURL
	Tip    SHA
}

func (s Snapshot) AutoFollowUps() []AutoFollowUp {
	var out []AutoFollowUp
	for _, e := range s.Entries {
		auto, ok := s.autoCandidate(e)
		if !ok {
			continue
		}
		if s.fedTips[e.Ticket.URL] == auto.Tip || len(s.intents[e.Ticket.URL]) > 0 {
			continue
		}
		out = append(out, auto)
	}
	return out
}

func (s Snapshot) autoCandidate(e Entry) (AutoFollowUp, bool) {
	push, ok := e.LastPush.Get()
	if e.State != CIFailed || !ok {
		return AutoFollowUp{}, false
	}
	if len(e.RedChecks(s.obs.PRs[e.Ticket.Ref()].Checks)) == 0 {
		return AutoFollowUp{}, false
	}
	return AutoFollowUp{Ticket: e.Ticket.URL, Tip: push.PushedTip}, true
}

func (s Snapshot) AutoRemovals() []TicketURL {
	var out []TicketURL
	for _, e := range s.Entries {
		_, present := s.obs.Worktrees[e.Ticket.Ref()]
		_, refused := s.refusals[e.Ticket.URL]
		queued := len(s.intents[e.Ticket.URL]) + len(s.held[e.Ticket.URL])
		settled := e.State == PRMerged || e.State == IssueClosed || e.State == Withdrawn
		if !settled || !present || refused || queued > 0 {
			continue
		}
		out = append(out, e.Ticket.URL)
	}
	return out
}

func (s Snapshot) Undoable(url TicketURL) bool {
	e, ok := s.Entry(url)
	return ok && e.State != PRMerged
}
