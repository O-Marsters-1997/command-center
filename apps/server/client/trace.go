package client

type TraceOutput struct {
	Ticket   string       `json:"ticket"`
	Launch   int64        `json:"launch_id"`
	Workflow string       `json:"workflow"`
	Revision int          `json:"revision"`
	Entries  []TraceEntry `json:"entries"`
}

type TraceEntry struct {
	At       string   `json:"at"`
	Kind     string   `json:"kind"`
	RunID    *int64   `json:"run_id,omitempty"`
	Step     string   `json:"step,omitempty"`
	Round    int      `json:"round,omitempty"`
	Input    string   `json:"input,omitempty"`
	InputKey string   `json:"input_key,omitempty"`
	Verdict  string   `json:"verdict,omitempty"`
	Duration *string  `json:"duration,omitempty"`
	Spend    *float64 `json:"spend,omitempty"`
	Detail   string   `json:"detail,omitempty"`
}
