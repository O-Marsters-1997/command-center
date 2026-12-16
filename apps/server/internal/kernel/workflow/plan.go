package workflow

import (
	"fmt"
	"strings"
)

type PlanFile struct {
	Tickets []PlannedTicket `json:"tickets"`
}

type PlannedTicket struct {
	Key       string   `json:"key"`
	Repo      string   `json:"repo"`
	Title     string   `json:"title"`
	Body      string   `json:"body"`
	BlockedBy []string `json:"blocked_by"`
}

type PlanError struct{ Reason string }

func (e *PlanError) Error() string { return e.Reason }

func (p PlanFile) Validate() error {
	if len(p.Tickets) == 0 {
		return &PlanError{Reason: "the plan has no tickets"}
	}
	keys := make(map[string]PlannedTicket, len(p.Tickets))
	for _, t := range p.Tickets {
		switch {
		case t.Key == "":
			return &PlanError{Reason: "a ticket has no key"}
		case t.Repo == "" || t.Title == "":
			return &PlanError{Reason: fmt.Sprintf("ticket %s needs a repo and a title", t.Key)}
		}
		if _, dup := keys[t.Key]; dup {
			return &PlanError{Reason: fmt.Sprintf("key %s is repeated", t.Key)}
		}
		keys[t.Key] = t
	}
	for _, t := range p.Tickets {
		for _, b := range t.BlockedBy {
			if _, ok := keys[b]; !ok && !strings.HasPrefix(b, "https://") {
				reason := fmt.Sprintf(
					"ticket %s is blocked by %s, which is neither a key in the plan nor a ticket URL", t.Key, b,
				)
				return &PlanError{Reason: reason}
			}
		}
	}
	state := make(map[string]int, len(keys))
	var visit func(key string) error
	visit = func(key string) error {
		switch state[key] {
		case 1:
			return &PlanError{Reason: fmt.Sprintf("ticket %s is part of a blocking cycle", key)}
		case 2:
			return nil
		}
		state[key] = 1
		for _, b := range keys[key].BlockedBy {
			if _, ok := keys[b]; !ok {
				continue
			}
			if err := visit(b); err != nil {
				return err
			}
		}
		state[key] = 2
		return nil
	}
	for _, t := range p.Tickets {
		if err := visit(t.Key); err != nil {
			return err
		}
	}
	return nil
}

type PlanState string

const (
	PlanPlanning  PlanState = "planning"
	PlanProposed  PlanState = "proposed"
	PlanRefused   PlanState = "refused"
	PlanApproved  PlanState = "approved"
	PlanFiled     PlanState = "filed"
	PlanDiscarded PlanState = "discarded"
)
