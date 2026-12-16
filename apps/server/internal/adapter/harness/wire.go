package harness

import "time"

type RawLine struct {
	N       int
	At      time.Time
	Type    string
	Tool    string
	Summary string
	Failed  bool
	JSON    string
}

type ContextUse struct {
	Used   int64 `json:"used_tokens"`
	Window int64 `json:"window_tokens"`
}
