package insights

type SectionCopy struct {
	Title string `json:"title"`
	Note  string `json:"note"`
	Empty string `json:"empty"`
}

type Copy struct {
	Cost       SectionCopy `json:"cost"`
	PerTicket  SectionCopy `json:"per_ticket"`
	Rework     SectionCopy `json:"rework"`
	Stages     SectionCopy `json:"stages"`
	Parks      SectionCopy `json:"parks"`
	Workflows  SectionCopy `json:"workflows"`
	Jobs       SectionCopy `json:"jobs"`
	Hotspots   SectionCopy `json:"hotspots"`
	Pairs      SectionCopy `json:"pairs"`
	LimitsNote string      `json:"limits_note"`
}

var pageCopy = Copy{
	Cost: SectionCopy{
		Title: "Cost over time",
		Note:  "Spend across every run in this scope, including runs that have not merged.",
		Empty: "No runs in this range.",
	},
	PerTicket: SectionCopy{
		Title: "Per merged ticket",
		Note:  "Each dot is one merged ticket, from launch to merge. The line is the median.",
		Empty: "No merged tickets in this range.",
	},
	Rework: SectionCopy{
		Title: "Rework",
		Note:  "How many pushes merged tickets needed before CI went green, and what the extra pushes cost.",
		Empty: "No merged tickets in this range.",
	},
	Stages: SectionCopy{
		Title: "Where a ticket's time goes",
		Note:  "Time by stage, then time and spend by step, across merged tickets. Largest first.",
		Empty: "No recorded tickets in this range.",
	},
	Parks: SectionCopy{
		Title: "Why runs parked",
		Note:  "Reasons agents handed a ticket back to you, with the tokens those runs spent.",
		Empty: "No runs parked in this range.",
	},
	Workflows: SectionCopy{
		Title: "Workflow steps by revision",
		Note:  "Each step's runs, pass rate, mean fix rounds, mean duration, spend and park rate, per workflow revision.",
		Empty: "No workflow runs in this range.",
	},
	Jobs: SectionCopy{
		Title: "Failing jobs",
		Note:  "CI checks that failed on a pushed ticket, with the tokens fix runs spent on them.",
		Empty: "No CI job failed in this range.",
	},
	Hotspots: SectionCopy{
		Title: "Conflict hotspots",
		Note: "Paths merge conflicts left unresolved. " +
			"A repeat is a ticket conflicting again on a path it already conflicted on.",
		Empty: "No merge conflicts in this range.",
	},
	Pairs: SectionCopy{
		Title: "Should have been stacked",
		Note:  "Tickets in one feature, open at once, that conflicted on the same hand-written path.",
		Empty: "No conflicting pairs in this range.",
	},
	LimitsNote: "Launching pauses when the five-hour limit is spent. Readings come from the usage lines agents write " +
		"while they run, so a window with no recent run has no reading.",
}
