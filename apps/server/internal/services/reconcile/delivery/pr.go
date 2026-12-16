package delivery

import (
	"strings"
)

type PullRequest struct {
	Title string
	Body  string
}

type Commit struct {
	Subject string
}

func DefaultPR(ticketTitle string, commits []Commit) PullRequest {
	var body strings.Builder
	for _, c := range commits {
		body.WriteString("- " + c.Subject + "\n")
	}
	return PullRequest{Title: ticketTitle, Body: strings.TrimSpace(body.String())}
}

func ParsePR(handoff string) (PullRequest, bool) {
	title, body, _ := strings.Cut(strings.TrimSpace(handoff), "\n")
	title, body = strings.TrimSpace(title), strings.TrimSpace(body)
	if title == "" || body == "" {
		return PullRequest{}, false
	}
	return PullRequest{Title: title, Body: body}, true
}
