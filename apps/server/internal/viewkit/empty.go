package viewkit

type EmptyKind string

const (
	EmptyFirstRun EmptyKind = "first-run"
	EmptyCaughtUp EmptyKind = "caught-up"
	EmptyFiltered EmptyKind = "filtered"
)

type EmptyAction struct {
	Label   string `json:"label"`
	Path    string `json:"path"`
	Key     string `json:"key"`
	Primary bool   `json:"primary"`
}

type KeyHint struct {
	Label string   `json:"label"`
	Keys  []string `json:"keys"`
}

type FilterChip struct {
	Label string `json:"label"`
	Path  string `json:"path"`
}

type EmptyState struct {
	Kind    EmptyKind     `json:"kind"`
	Title   string        `json:"title"`
	Body    string        `json:"body"`
	Actions []EmptyAction `json:"actions"`
	Keys    []KeyHint     `json:"keys"`
	Compact bool          `json:"compact"`
	Chips   []FilterChip  `json:"chips"`
	Clear   string        `json:"clear"`
}
