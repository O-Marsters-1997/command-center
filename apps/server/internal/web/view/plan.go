package view

type PlanPage struct {
	Feature  string           `json:"feature"`
	Version  int              `json:"version"`
	State    string           `json:"state"`
	SpecRef  string           `json:"spec_ref"`
	Planner  WorkflowRef      `json:"planner"`
	Graph    FeatureGraph     `json:"graph"`
	Tickets  []PlanTicketView `json:"tickets"`
	Refusal  string           `json:"refusal"`
	Versions []PlanVersionRef `json:"versions"`
	Timeline []TimelineEntry  `json:"timeline"`
	Verbs    []string         `json:"verbs"`
}

type PlanTicketView struct {
	Key       string   `json:"key"`
	Repo      string   `json:"repo"`
	Title     string   `json:"title"`
	Body      string   `json:"body"`
	BlockedBy []string `json:"blocked_by"`
}

type PlanVersionRef struct {
	Version int    `json:"version"`
	State   string `json:"state"`
}

type FeatureGraph struct {
	Nodes []string    `json:"nodes"`
	Edges [][2]string `json:"edges"`
}
