package workflow

type GlyphWord string

const (
	GlyphUnknown   GlyphWord = ""
	GlyphFailed    GlyphWord = "failed"
	GlyphAttention GlyphWord = "attention"
	GlyphRunning   GlyphWord = "running"
	GlyphPending   GlyphWord = "pending"
	GlyphChecking  GlyphWord = "checking"
	GlyphReady     GlyphWord = "ready"
	GlyphBlocked   GlyphWord = "blocked"
	GlyphDone      GlyphWord = "done"
)

type Outcome int

const (
	OutcomeUnknown Outcome = iota
	OutcomePush
	OutcomeFailed
	OutcomeCutFailed
	OutcomeAsked
	OutcomeContinued
	OutcomePassed
)

func (o Outcome) String() string {
	switch o {
	case OutcomePush:
		return "push"
	case OutcomeFailed:
		return "failed"
	case OutcomeCutFailed:
		return "cut_failed"
	case OutcomeAsked:
		return "asked"
	case OutcomeContinued:
		return "continued"
	case OutcomePassed:
		return "passed"
	case OutcomeUnknown:
	}
	return "unknown"
}

func (o Outcome) Glyph() GlyphWord {
	switch o {
	case OutcomePush, OutcomeContinued, OutcomePassed:
		return GlyphDone
	case OutcomeAsked:
		return GlyphAttention
	case OutcomeFailed, OutcomeCutFailed, OutcomeUnknown:
		return GlyphFailed
	}
	return GlyphFailed
}
