package store

import (
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
)

// Ticket is a tracked issue; tracker fields refresh on import while branch and blockers are seeded once.
type Ticket struct {
	URL       string
	Repo      string
	Branch    string
	BlockedBy []string
	Source    string
	Title     string
	Body      string
	Status    string
	Feature   string
	SyncedAt  time.Time
}

func (t Ticket) Ref() derive.BranchRef { return derive.BranchRef{Repo: t.Repo, Branch: t.Branch} }

func (t Ticket) Plan() derive.Ticket {
	blockedBy := make([]derive.TicketURL, len(t.BlockedBy))
	for i, url := range t.BlockedBy {
		blockedBy[i] = derive.TicketURL(url)
	}
	return derive.Ticket{
		URL: derive.TicketURL(t.URL), Repo: t.Repo, Branch: t.Branch, Feature: t.Feature, BlockedBy: blockedBy,
		Title: t.Title, Body: t.Body,
	}
}

type ImportedTicket struct {
	URL       string
	Title     string
	Body      string
	Status    string
	BlockedBy []string
	Branch    string
	Repo      string
	Source    string
}

// TickError holds the last failed tick and its age.
type TickError struct {
	At      time.Time `json:"at"`
	Message string    `json:"message"`
}

// TickPeriod separates non-overlapping ticks and determines verdict checking time.
const TickPeriod = 15 * time.Second
