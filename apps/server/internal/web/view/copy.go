package view

import "fmt"

type BoardCopy struct {
	Title             string `json:"title"`
	Subtitle          string `json:"subtitle"`
	SearchPlaceholder string `json:"search_placeholder"`
	GroupLabel        string `json:"group_label"`
	EmptyText         string `json:"empty_text"`
	SelectAll         string `json:"select_all"`
	ClearSelection    string `json:"clear_selection"`
}

func boardCopy(open, features, tickets int, repoScoped bool) BoardCopy {
	empty := "No tickets match this view."
	if tickets == 0 && repoScoped {
		empty = "No tickets in this repo yet"
	}
	return BoardCopy{
		Title:             "Tickets",
		Subtitle:          fmt.Sprintf("%d open across %d %s", open, features, plural(features, "feature", "features")),
		SearchPlaceholder: "Filter by title, ref, feature or repo",
		GroupLabel:        "Group by",
		EmptyText:         empty,
		SelectAll:         "Select all",
		ClearSelection:    "Clear",
	}
}

type SessionCopy struct {
	YouMeta             string `json:"you_meta"`
	QueuedMeta          string `json:"queued_meta"`
	EmptyLog            string `json:"empty_log"`
	ComposerPlaceholder string `json:"composer_placeholder"`
	ComposerLabel       string `json:"composer_label"`
	SendLabel           string `json:"send_label"`
	PendingNote         string `json:"pending_note"`
}

func sessionCopy(agentRunning, awaitingInput bool) SessionCopy {
	c := SessionCopy{
		YouMeta:             "You",
		QueuedMeta:          "Queued for when this run ends",
		EmptyLog:            "Nothing to show yet: no run has written a log.",
		ComposerPlaceholder: "Reply or add a follow-up",
		ComposerLabel:       "follow-up prompt",
		SendLabel:           "Send",
		PendingNote:         "queued: the loop acts on its next tick.",
	}
	if agentRunning {
		c.ComposerPlaceholder = "Queue a follow-up for when this run ends"
	}
	if awaitingInput {
		c.ComposerLabel, c.SendLabel = "reply", "Reply"
	}
	return c
}
