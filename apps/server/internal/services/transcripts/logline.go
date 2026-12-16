package transcripts

import (
	"fmt"
	"strings"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/harness"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/workflow"
)

type LineShape string

const (
	LineSay    LineShape = "say"
	LineSkill  LineShape = "skill"
	LineRecord LineShape = "record"
	LineCall   LineShape = "call"
)

type LogLine struct {
	Kind    string              `json:"kind"`
	Shape   LineShape           `json:"shape"`
	Blocks  []ProseBlock        `json:"blocks"`
	Verb    string              `json:"verb"`
	Arg     string              `json:"arg"`
	Href    string              `json:"href"`
	Result  string              `json:"result"`
	Failed  bool                `json:"failed"`
	Output  string              `json:"output"`
	Diff    []DiffRow           `json:"diff"`
	Added   int                 `json:"added"`
	Removed int                 `json:"removed"`
	Anchor  bool                `json:"anchor"`
	CallID  string              `json:"call_id"`
	Replace bool                `json:"replace"`
	Record  reconcile.EventKind `json:"record"`
	Checks  []Check             `json:"checks"`
}

type Check struct {
	reconcile.CheckState `tstype:",extends"`
	Elapsed              string             `json:"elapsed"`
	Glyph                workflow.GlyphWord `json:"glyph"`
	Word                 string             `json:"word"`
	AttemptLabel         string             `json:"attempt_label"`
}

type ProseBlock struct {
	List  bool          `json:"list"`
	Items [][]ProseSpan `json:"items"`
}

type ProseSpan struct {
	Text   string `json:"text"`
	Code   bool   `json:"code"`
	Strong bool   `json:"strong"`
}

type DiffRow struct {
	Op   string `json:"op"`
	Text string `json:"text"`
}

func LineOf(e harness.Event) LogLine {
	return flattenLine(lineOf(e))
}

func flattenLine(l LogLine) LogLine {
	l.Verb = strings.ReplaceAll(l.Verb, "\n", " ")
	l.Arg = strings.ReplaceAll(l.Arg, "\n", " ")
	return l
}

func lineOf(e harness.Event) LogLine {
	switch e.Kind {
	case harness.EventSay:
		return SayLine(e.Detail)
	case harness.EventSkill:
		return LogLine{Kind: e.Kind.String(), Shape: LineSkill, Verb: e.Tool, Arg: e.Detail}
	case harness.EventRecord:
		line := recordLine(e.Tool, e.Detail)
		if e.At > 0 {
			line.Result = FormatOffset(e.At)
		}
		return line
	case harness.EventCommit:
		result := "✓" + elapsedSuffix(e.Elapsed)
		return LogLine{
			Kind: e.Kind.String(), Shape: LineCall, Verb: "commit", Arg: e.Detail, Result: result, CallID: e.CallID,
		}
	case harness.EventPass, harness.EventFail:
		return callPair{result: e, answered: true}.line()
	case harness.EventCmd:
		return cmdPair(e, false).line()
	case harness.EventFile, harness.EventTool:
	}
	return callPair{call: e, called: true}.line()
}

func recordLine(kind, detail string) LogLine {
	line := LogLine{
		Kind: harness.EventRecord.String(), Shape: LineRecord, Verb: kind, Arg: detail, Record: reconcile.EventKind(kind),
	}
	switch kind {
	case string(reconcile.EventRunLaunched):
		line.Verb = "launched"
		if _, where, ok := strings.Cut(detail, " in "); ok {
			line.Arg = "in " + where
			if path, sha, ok := strings.Cut(where, " from "); ok {
				line.Arg = "in " + path + " from base @ " + sha[:min(len(sha), 7)]
			}
		}
	case string(reconcile.EventPushed):
		line.Verb = "pushed"
		line.Arg = strings.TrimPrefix(detail, "pushed ")
	case string(reconcile.EventRunDisposed):
		line.Verb = "agent run finished"
	case string(reconcile.EventPROpened):
		line.Verb = "opened"
		if number, href, _ := strings.Cut(detail, " https://"); href != "" {
			line.Arg, line.Href = number, "https://"+href
		}
	case string(reconcile.EventChecksLanded):
		line.Verb = "check"
		if i := strings.LastIndexByte(detail, ' '); i >= 0 {
			line.Verb, line.Arg = detail[i+1:], detail[:i]
		}
	case string(reconcile.EventPRMerged):
		line.Verb = "merged"
	}
	return line
}

type callPair struct {
	call, result     harness.Event
	called, answered bool
	anchor           bool
}

func cmdPair(e harness.Event, anchor bool) callPair {
	return callPair{call: e, result: e, called: true, answered: e.Done, anchor: anchor}
}

func cmdFailed(e harness.Event) bool {
	return e.Kind == harness.EventCmd && e.Done && (e.ExitCode != 0 || e.Interrupted)
}

func FailedEvent(e harness.Event) bool { return e.Kind == harness.EventFail || cmdFailed(e) }

func (p callPair) failed() bool { return p.answered && FailedEvent(p.result) }

func (p callPair) shown(mode LogFilter) bool {
	return (p.called && EventShown(mode, p.call)) || (p.answered && EventShown(mode, p.result))
}

func (p callPair) cmdWord() string {
	switch {
	case !p.answered:
		return "running"
	case p.result.Interrupted:
		return "interrupted" + elapsedSuffix(p.result.Elapsed)
	case p.result.ExitCode != 0:
		return fmt.Sprintf("exit %d%s", p.result.ExitCode, elapsedSuffix(p.result.Elapsed))
	default:
		return "✓" + elapsedSuffix(p.result.Elapsed)
	}
}

func elapsedSuffix(d time.Duration) string {
	if d <= 0 {
		return ""
	}
	if d < time.Second {
		return " " + d.Round(time.Millisecond).String()
	}
	return " " + d.Round(100*time.Millisecond).String()
}

func (p callPair) line() LogLine {
	line := LogLine{
		Kind: p.kind(), Shape: LineCall, Failed: p.failed(), Anchor: p.anchor, Verb: "Result", Arg: p.result.Detail,
	}
	if p.called {
		line.Verb = verbOf(p.call.Tool)
		line.Arg = p.call.Detail
		line.Added, line.Removed = p.call.Diff.Added, p.call.Diff.Removed
		for _, row := range p.call.Diff.Lines {
			line.Diff = append(line.Diff, DiffRow{Op: string(row.Op), Text: row.Text})
		}
	}
	if p.called && p.call.Kind == harness.EventCmd {
		line.CallID = p.call.CallID
		line.Result = p.cmdWord()
		line.Output = p.result.Output
		return line
	}
	if p.called && p.answered {
		if counted := p.result.Diff; counted.Added+counted.Removed > 0 {
			line.Added, line.Removed = counted.Added, counted.Removed
		}
	}
	if p.answered {
		line.Result = p.resultWord()
		if line.Failed || categoryOf(p.call.Tool) == running {
			line.Output = p.result.Output
		}
	}
	return line
}

func (p callPair) kind() string {
	switch {
	case p.failed():
		return harness.EventFail.String()
	case p.called:
		return p.call.Kind.String()
	default:
		return harness.EventPass.String()
	}
}

func (p callPair) resultWord() string {
	if p.failed() {
		return "failed"
	}
	switch categoryOf(p.call.Tool) {
	case reading:
		return Plural(p.result.OutputLines, "line", "lines")
	case searching:
		return Plural(p.result.OutputLines, "match", "matches")
	case editing:
		return ""
	case running:
		return "ok"
	case other:
	}
	return "done"
}

func FormatOffset(d time.Duration) string {
	d = d.Round(time.Second)
	m := d / time.Minute
	s := d % time.Minute / time.Second
	return fmt.Sprintf("+%02d:%02d", m, s)
}

type toolCategory int

const (
	other toolCategory = iota
	reading
	searching
	editing
	running
)

func categoryOf(tool string) toolCategory {
	switch tool {
	case "Read":
		return reading
	case "Grep", "Glob", "WebSearch":
		return searching
	case "Edit", "MultiEdit", "Write", "NotebookEdit":
		return editing
	case "Bash":
		return running
	default:
		return other
	}
}

func verbOf(tool string) string {
	switch categoryOf(tool) {
	case searching:
		return "Search"
	case running:
		return "Ran"
	case other, reading, editing:
	}
	return tool
}

type toolMix [running + 1]int

func mixOf(pairs []callPair) toolMix {
	var mix toolMix
	for _, p := range pairs {
		if p.called {
			mix[categoryOf(p.call.Tool)]++
		}
	}
	return mix
}

func (m toolMix) summary() string {
	var parts []string
	if n := m[reading]; n > 0 {
		parts = append(parts, "read "+Plural(n, "file", "files"))
	}
	if n := m[searching]; n > 0 {
		parts = append(parts, "searched "+times(n))
	}
	if n := m[editing]; n > 0 {
		parts = append(parts, "edited "+Plural(n, "file", "files"))
	}
	if n := m[running]; n > 0 {
		parts = append(parts, "ran "+Plural(n, "command", "commands"))
	}
	if n := m[other]; n > 0 {
		noun := Plural(n, "tool", "tools")
		if len(parts) > 0 {
			noun = Plural(n, "other tool", "other tools")
		}
		parts = append(parts, "used "+noun)
	}
	if len(parts) == 0 {
		return "Tool results"
	}
	summary := strings.Join(parts, ", ")
	return strings.ToUpper(summary[:1]) + summary[1:]
}

func Plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}

func times(n int) string {
	switch n {
	case 1:
		return "once"
	case 2:
		return "twice"
	default:
		return fmt.Sprintf("%d times", n)
	}
}

func SayLine(text string) LogLine {
	return LogLine{
		Kind: harness.EventSay.String(), Shape: LineSay, Blocks: proseBlocks(text),
		Diff: []DiffRow{}, Checks: []Check{},
	}
}

func proseBlocks(text string) []ProseBlock {
	var blocks []ProseBlock
	var paragraph []string
	var list [][]ProseSpan
	flushParagraph := func() {
		if len(paragraph) > 0 {
			blocks = append(blocks, ProseBlock{Items: [][]ProseSpan{spans(strings.Join(paragraph, " "))}})
			paragraph = nil
		}
	}
	flushList := func() {
		if len(list) > 0 {
			blocks = append(blocks, ProseBlock{List: true, Items: list})
			list = nil
		}
	}

	for _, raw := range strings.Split(text, "\n") {
		line := strings.TrimSpace(raw)
		switch {
		case line == "":
			flushParagraph()
			flushList()
		case strings.HasPrefix(line, "- "), strings.HasPrefix(line, "* "):
			flushParagraph()
			list = append(list, spans(line[2:]))
		case strings.HasPrefix(line, "#"):
			flushParagraph()
			flushList()
			heading := strings.TrimSpace(strings.TrimLeft(line, "#"))
			blocks = append(blocks, ProseBlock{Items: [][]ProseSpan{{{Text: heading, Strong: true}}}})
		default:
			flushList()
			paragraph = append(paragraph, line)
		}
	}
	flushParagraph()
	flushList()
	return blocks
}

func spans(s string) []ProseSpan {
	var out []ProseSpan
	for s != "" {
		at, delim := nextDelimiter(s)
		if at < 0 {
			return append(out, ProseSpan{Text: s})
		}
		rest := s[at+len(delim):]
		end := strings.Index(rest, delim)
		if end <= 0 {
			out = append(out, ProseSpan{Text: s[:at+len(delim)]})
			s = rest
			continue
		}
		if at > 0 {
			out = append(out, ProseSpan{Text: s[:at]})
		}
		out = append(out, ProseSpan{Text: rest[:end], Code: delim == "`", Strong: delim == "**"})
		s = rest[end+len(delim):]
	}
	return out
}

func nextDelimiter(s string) (int, string) {
	tick := strings.Index(s, "`")
	bold := strings.Index(s, "**")
	switch {
	case tick < 0 && bold < 0:
		return -1, ""
	case bold < 0 || (tick >= 0 && tick < bold):
		return tick, "`"
	default:
		return bold, "**"
	}
}
