package transcripts

import "github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/harness/claude/agentlog"

type Pending struct{ pairs []callPair }

type Flushed struct {
	Lines        []LogLine
	Failed       int
	Mix          string
	HiddenAnchor bool
}

func (p *Pending) Cmd(e agentlog.Event, anchor bool) { p.pairs = append(p.pairs, cmdPair(e, anchor)) }

func (p *Pending) Call(e agentlog.Event) { p.pairs = append(p.pairs, callPair{call: e, called: true}) }

func (p *Pending) Answer(result agentlog.Event, anchor bool) {
	for i := range p.pairs {
		pair := &p.pairs[i]
		if pair.called && !pair.answered && (result.CallID == "" || pair.call.CallID == result.CallID) {
			pair.result, pair.answered, pair.anchor = result, true, anchor
			return
		}
	}
	p.pairs = append(p.pairs, callPair{result: result, answered: true, anchor: anchor})
}

func (p *Pending) Flush(mode LogFilter) Flushed {
	defer func() { p.pairs = nil }()

	var shown []callPair
	var out Flushed
	for _, pair := range p.pairs {
		if pair.shown(mode) {
			shown = append(shown, pair)
		} else if pair.anchor {
			out.HiddenAnchor = true
		}
	}
	if len(shown) == 0 {
		return out
	}
	out.Mix = mixOf(shown).summary()
	for _, pair := range shown {
		out.Lines = append(out.Lines, flattenLine(pair.line()))
		if pair.failed() {
			out.Failed++
		}
	}
	return out
}
