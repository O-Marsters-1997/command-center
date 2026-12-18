package viewkit

import (
	"strings"
	"time"
	"unicode/utf8"
)

type ScopeTab struct {
	Label   string      `json:"label"`
	Path    string      `json:"path"`
	Count   int         `json:"count"`
	Current bool        `json:"current"`
	Mark    ProjectMark `json:"mark"`
}

type ProjectMark struct {
	Name string `json:"name"`
}

func (m ProjectMark) Initial() string {
	r, size := utf8.DecodeRuneInString(m.Name)
	if size == 0 {
		return ""
	}
	return strings.ToUpper(string(r))
}

type Figure struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

type Gauge struct {
	Label       string    `json:"label"`
	Pct         int       `json:"pct"`
	Calibrating bool      `json:"calibrating"`
	Estimated   bool      `json:"estimated"`
	CCPct       int       `json:"cc_pct"`
	ResetsAt    time.Time `json:"resets_at"`
	ResetsIn    string    `json:"resets_in"`
	NoReading   bool      `json:"no_reading"`
	Stale       bool      `json:"stale"`
	ReadAt      time.Time `json:"read_at"`
	ReadAgo     string    `json:"read_ago"`
}

// SessionPath is the route for a ticket URL's session page, or "" when the URL is not a
// {owner}/{name}/issues/{n} GitHub URL.
func SessionPath(ticketURL string) string {
	parts := strings.Split(strings.TrimSuffix(ticketURL, "/"), "/")
	if len(parts) < 5 || parts[len(parts)-2] != "issues" {
		return ""
	}
	return "/s/" + parts[len(parts)-4] + "/" + parts[len(parts)-3] + "/" + parts[len(parts)-1]
}
