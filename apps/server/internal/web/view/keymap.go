package view

import (
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
)

type KeyRow struct {
	Keys string `json:"keys"`
	Does string `json:"does"`
}

type KeyGroup struct {
	Title string   `json:"title"`
	Rows  []KeyRow `json:"rows"`
}

var Keymap = []KeyGroup{
	{"Anywhere", []KeyRow{
		{"⌘K", "Search sessions, refs, repos and features"},
		{"J / K", "Next / previous session in the rail"},
		{"G H · G F · G T · G I · G R", "Home · Factory · All tickets · Insights · Repos"},
		{"⌘1 – ⌘9", "Scope to project 1–9"},
		{"⌘0", "All projects"},
		{"C", "Launch a feature"},
		{"[", "Collapse or expand the sidebar"},
		{"?", "Show this sheet"},
		{"Esc", "Close the sheet; clear the search"},
	}},
	{"In a session", []KeyRow{
		{"F", "Open the feature graph"},
		{"D", "Open or close review"},
		verbKeyRow(derive.VerbRemoveWorktree, "Settle a merged session (removes its worktree)"),
		verbKeyRow(derive.VerbReRun, "Re-run"),
		{"I", "Fix CI: edit the prompt and send it"},
		{"O", "Open the PR"},
		{"Enter", "Focus the composer"},
	}},
	{"On the changes page", []KeyRow{
		{"J / K", "Next / previous line"},
		{"N / P", "Next / previous change"},
		{"] / [", "Next / previous file"},
		{"} / {", "Last / first file"},
		{"V", "Mark the file viewed"},
		{"Shift V", "Mark viewed and go to the next unviewed file"},
		{"O", "Collapse or expand the file"},
		{"C", "Comment on the focused line"},
		{"Shift L", "Pending comments"},
		{"/", "Filter files"},
	}},
	{"In a feature", []KeyRow{
		{"V", "Switch graph and board"},
	}},
}
