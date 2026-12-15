package agentlog

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
)

// Kind identifies a rendered stream-json event category.
type Kind int

const (
	Skill Kind = iota
	File
	Tool
	Fail
	Pass
	Say
	Cmd
	Record
	Commit
)

func (k Kind) String() string {
	switch k {
	case Skill:
		return "skill"
	case File:
		return "file"
	case Tool:
		return "tool"
	case Fail:
		return "fail"
	case Pass:
		return "pass"
	case Say:
		return "say"
	case Cmd:
		return "cmd"
	case Record:
		return "record"
	case Commit:
		return "commit"
	default:
		return "unknown"
	}
}

type Event struct {
	At          time.Duration
	Kind        Kind
	Tool        string
	Detail      string
	CallID      string
	Output      string
	OutputLines int
	Diff        Diff
	Done        bool
	ExitCode    int
	Interrupted bool
	Elapsed     time.Duration
}

// Phase groups events between Skill tool uses.
type Phase struct {
	Skill  string
	Note   string
	At     time.Duration
	Events []Event
	Turns  int
	Spend  float64
}

type Result struct {
	Outcome  string
	Duration time.Duration
	Turns    int
	CostUSD  float64
}

type Run struct {
	Phases []Phase
	Result option.Option[Result]
	Lines  int
	Start  time.Time
	End    time.Duration
}

// Parse reads the complete lines of a stream-json log into phases.
func Parse(r io.Reader) (Run, error) {
	var run Run
	var base time.Time
	requests := newRequestReader()
	type phaseUsage struct {
		phase int
		main  bool
		usage RequestUsage
	}
	var byRequest []phaseUsage
	var tail Tail
	callPhase := map[string]int{}

	err := eachLine(r, func(line []byte) {
		run.Lines++

		parsed, decodeErr := decode(line)
		if decodeErr != nil {
			return
		}
		if parsed.Type == "result" {
			run.Result = option.Some(parsed.result())
			return
		}
		for _, event := range tail.feed(parsed) {
			if !parsed.Timestamp.IsZero() {
				if base.IsZero() {
					base = parsed.Timestamp
				}
				event.At = parsed.Timestamp.Sub(base)
				run.End = max(run.End, event.At)
			}
			if event.Done && (event.Kind == Cmd || event.Kind == Commit) {
				phase, ok := callPhase[event.CallID]
				if !ok {
					phase = len(run.Phases) - 1
				}
				if phase >= 0 && run.Phases[phase].answerCmd(event) {
					continue
				}
			}
			if phase, ok := callPhase[event.CallID]; ok && (event.Kind == Pass || event.Kind == Fail) {
				run.Phases[phase].Events = append(run.Phases[phase].Events, event)
				continue
			}
			run.append(event)
			if event.CallID != "" && event.Kind != Skill {
				callPhase[event.CallID] = len(run.Phases) - 1
			}
		}
		if parsed.Type == "assistant" && parsed.RequestID != "" {
			index, first := requests.add(parsed)
			if first {
				byRequest = append(byRequest, phaseUsage{phase: len(run.Phases) - 1, main: parsed.ParentToolUseID == ""})
			} else if byRequest[index].phase < 0 {
				byRequest[index].phase = len(run.Phases) - 1
			}
			if parsed.Message.Usage != (usage{}) {
				byRequest[index].usage = requestUsage(parsed.Message.Model, parsed.Timestamp, parsed.Message.Usage)
			}
		}
	})
	for _, recorded := range byRequest {
		if len(run.Phases) == 0 {
			break
		}
		phase := &run.Phases[max(0, recorded.phase)]
		if recorded.main {
			phase.Turns++
		}
		phase.Spend += Weight(recorded.usage)
	}
	run.Start = base
	if err != nil {
		return run, fmt.Errorf("read agent log: %w", err)
	}
	return run, nil
}

// ParseLine returns the renderable events from one stream-json line.
func ParseLine(line []byte) []Event {
	parsed, err := decode(line)
	if err != nil {
		return nil
	}
	return parsed.events()
}

func (p *Phase) answerCmd(done Event) bool {
	for i, e := range p.Events {
		if e.Kind == Cmd && !e.Done && e.CallID == done.CallID {
			done.At = e.At
			p.Events[i] = done
			return true
		}
	}
	return false
}

func (run *Run) append(event Event) {
	if event.Kind == Skill {
		run.Phases = append(run.Phases, Phase{Skill: event.Tool, Note: event.Detail, At: event.At})
		return
	}
	if len(run.Phases) == 0 {
		run.Phases = append(run.Phases, Phase{})
	}
	phase := &run.Phases[len(run.Phases)-1]
	phase.Events = append(phase.Events, event)
}

type logLine struct {
	Type            string    `json:"type"`
	Timestamp       time.Time `json:"timestamp"`
	RequestID       string    `json:"request_id"`
	ClaudeRequestID string    `json:"requestId"`
	ParentToolUseID string    `json:"parent_tool_use_id"`
	Message         struct {
		Model   string         `json:"model"`
		Content []contentBlock `json:"content"`
		Usage   usage          `json:"usage"`
	} `json:"message"`
	ToolUseResult json.RawMessage        `json:"tool_use_result"`
	Subtype       string                 `json:"subtype"`
	ResultText    string                 `json:"result"`
	DurationMS    int64                  `json:"duration_ms"`
	TaskID        string                 `json:"task_id"`
	TaskType      string                 `json:"task_type"`
	SubagentType  string                 `json:"subagent_type"`
	Status        string                 `json:"status"`
	NumTurns      int                    `json:"num_turns"`
	CostUSD       option.Option[float64] `json:"total_cost_usd"`
	Usage         usage                  `json:"usage"`
	RateLimitInfo *rateLimitInfo         `json:"rate_limit_info"`
}

type rateLimitInfo struct {
	UnifiedWindows map[string]struct {
		Utilization float64 `json:"utilization"`
		ResetsAt    int64   `json:"resetsAt"`
	} `json:"unifiedWindows"`
}

type usage struct {
	Input       int `json:"input_tokens"`
	CacheCreate int `json:"cache_creation_input_tokens"`
	CacheRead   int `json:"cache_read_input_tokens"`
	Output      int `json:"output_tokens"`
	CacheSplit  struct {
		OneHour int `json:"ephemeral_1h_input_tokens"`
	} `json:"cache_creation"`
}

type contentBlock struct {
	Type      string          `json:"type"`
	ID        string          `json:"id"`
	ToolUseID string          `json:"tool_use_id"`
	Name      string          `json:"name"`
	Text      string          `json:"text"`
	Input     json.RawMessage `json:"input"`
	Content   json.RawMessage `json:"content"`
	IsError   bool            `json:"is_error"`
}

func decode(line []byte) (logLine, error) {
	var parsed logLine
	if err := json.Unmarshal(line, &parsed); err != nil {
		return parsed, fmt.Errorf("decode agent log line: %w", err)
	}
	if parsed.RequestID == "" {
		parsed.RequestID = parsed.ClaudeRequestID
	}
	return parsed, nil
}

func forEachLine(logPath string, fn func(logLine, time.Time)) (err error) {
	f, err := os.Open(logPath)
	if err != nil {
		return fmt.Errorf("open agent log %s: %w", logPath, err)
	}
	defer func() {
		if closeErr := f.Close(); closeErr != nil {
			err = errors.Join(err, fmt.Errorf("close agent log %s: %w", logPath, closeErr))
		}
	}()

	var last time.Time
	err = eachLine(f, func(line []byte) {
		parsed, decodeErr := decode(line)
		if decodeErr != nil {
			return
		}
		if !parsed.Timestamp.IsZero() {
			last = parsed.Timestamp
		}
		fn(parsed, last)
	})
	if err != nil {
		return fmt.Errorf("read agent log %s: %w", logPath, err)
	}
	return nil
}

func eachLine(r io.Reader, fn func([]byte)) error {
	reader := bufio.NewReader(r)
	for {
		line, err := reader.ReadBytes('\n')
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("read log line: %w", err)
		}
		fn(line)
	}
}

func (l logLine) result() Result {
	return Result{
		Outcome:  l.Subtype,
		Duration: time.Duration(l.DurationMS) * time.Millisecond,
		Turns:    l.NumTurns,
		CostUSD:  l.CostUSD.UnwrapOr(0),
	}
}

// Tail reads live log lines into renderable events.
type Tail struct {
	skillCalls map[string]bool
	cmdCalls   map[string]cmdCall
}

type cmdCall struct {
	command string
	at      time.Time
}

func (t *Tail) Read(line []byte) []Event {
	parsed, err := decode(line)
	if err != nil {
		return nil
	}
	return t.feed(parsed)
}

func (t *Tail) feed(l logLine) []Event {
	events := l.events()
	for i, e := range events {
		switch e.Kind {
		case Cmd:
			if t.cmdCalls == nil {
				t.cmdCalls = make(map[string]cmdCall)
			}
			t.cmdCalls[e.CallID] = cmdCall{command: e.Detail, at: l.Timestamp}
		case Pass, Fail:
			if call, ok := t.cmdCalls[e.CallID]; ok {
				events[i] = l.cmdDone(call, e.CallID)
				delete(t.cmdCalls, e.CallID)
			}
		case Skill, File, Tool, Say, Record, Commit:
		}
	}
	return t.keep(events)
}

func (t *Tail) keep(events []Event) []Event {
	return slices.DeleteFunc(events, func(e Event) bool {
		if e.Kind == Skill && e.CallID != "" {
			if t.skillCalls == nil {
				t.skillCalls = make(map[string]bool)
			}
			t.skillCalls[e.CallID] = true
		}
		return e.Kind == Pass && t.skillCalls[e.CallID]
	})
}

func (l logLine) events() []Event {
	var events []Event
	for _, block := range l.Message.Content {
		switch {
		case l.Type == "assistant" && block.Type == "tool_use":
			events = append(events, block.toolEvent())
		case l.Type == "assistant" && block.Type == "text" && l.ParentToolUseID == "":
			if say := strings.TrimSpace(block.Text); say != "" {
				events = append(events, Event{Kind: Say, Detail: say})
			}
		case l.Type == "user" && block.Type == "tool_result":
			event := block.resultEvent()
			if l.toolResults() == 1 {
				event.Diff = changeCounts(l.ToolUseResult)
			}
			events = append(events, event)
		}
	}
	return events
}

var fileTools = []string{"Read", "Write", "Edit", "NotebookEdit"}

func (b contentBlock) toolEvent() Event {
	var input map[string]any
	if err := json.Unmarshal(b.Input, &input); err != nil {
		input = nil
	}

	if b.Name == "Skill" {
		return Event{Kind: Skill, Tool: text(input["skill"]), Detail: text(input["args"]), CallID: b.ID}
	}
	kind := Tool
	switch {
	case b.Name == "Bash":
		kind = Cmd
	case slices.Contains(fileTools, b.Name):
		kind = File
	}
	event := Event{Kind: kind, Tool: b.Name, Detail: primaryInput(input), CallID: b.ID}
	switch b.Name {
	case "Edit":
		event.Diff = lineDiff(text(input["old_string"]), text(input["new_string"]))
	case "Write":
		event.Diff = Diff{Added: countLines(text(input["content"]))}
	}
	return event
}

func (l logLine) toolResults() int {
	n := 0
	for _, b := range l.Message.Content {
		if b.Type == "tool_result" {
			n++
		}
	}
	return n
}

func changeCounts(raw json.RawMessage) Diff {
	if !bytes.Contains(raw, []byte(`"structuredPatch"`)) {
		return Diff{}
	}
	var result struct {
		Type            string `json:"type"`
		Content         string `json:"content"`
		StructuredPatch []struct {
			Lines []string `json:"lines"`
		} `json:"structuredPatch"`
	}
	if json.Unmarshal(raw, &result) != nil {
		return Diff{}
	}
	if result.Type == "create" {
		return Diff{Added: countLines(result.Content)}
	}
	var counts Diff
	for _, hunk := range result.StructuredPatch {
		for _, line := range hunk.Lines {
			switch {
			case strings.HasPrefix(line, "+"):
				counts.Added++
			case strings.HasPrefix(line, "-"):
				counts.Removed++
			}
		}
	}
	return counts
}

func countLines(s string) int {
	if s == "" {
		return 0
	}
	return strings.Count(strings.TrimSuffix(s, "\n"), "\n") + 1
}

func (b contentBlock) resultEvent() Event {
	kind := Pass
	if b.IsError {
		kind = Fail
	}
	whole := strings.TrimRight(b.resultText(), "\n")
	output, lines := boundOutput(whole)
	return Event{Kind: kind, Detail: firstLine(whole), CallID: b.ToolUseID, Output: output, OutputLines: lines}
}

var exitCodePrefix = regexp.MustCompile(`^(?:Error: )?Exit code (\d+)\n?`)

func (l logLine) cmdDone(call cmdCall, callID string) Event {
	var block contentBlock
	results := 0
	for _, b := range l.Message.Content {
		if b.Type != "tool_result" {
			continue
		}
		results++
		if b.ToolUseID == callID {
			block = b
		}
	}

	done := Event{Kind: Cmd, Tool: "Bash", Detail: call.command, CallID: callID, Done: true}
	var output string
	if results == 1 {
		var failure string
		var bash struct {
			Stdout      string `json:"stdout"`
			Stderr      string `json:"stderr"`
			Interrupted bool   `json:"interrupted"`
		}
		switch {
		case json.Unmarshal(l.ToolUseResult, &failure) == nil:
			output = failure
		case json.Unmarshal(l.ToolUseResult, &bash) == nil:
			output = joinNonEmpty(bash.Stdout, bash.Stderr)
			done.Interrupted = bash.Interrupted
		}
	}
	if output == "" {
		output = block.resultText()
	}
	if block.IsError {
		done.ExitCode = 1
		if match := exitCodePrefix.FindStringSubmatch(output); match != nil {
			if code, err := strconv.Atoi(match[1]); err == nil {
				done.ExitCode = code
			}
			output = output[len(match[0]):]
		}
	}
	if !l.Timestamp.IsZero() && !call.at.IsZero() {
		done.Elapsed = max(0, l.Timestamp.Sub(call.at))
	}
	done.Output, done.OutputLines = boundOutput(strings.TrimRight(output, "\n"))
	if done.ExitCode == 0 && !done.Interrupted && gitCommit.MatchString(call.command) &&
		!strings.Contains(call.command, "--dry-run") {
		done.Kind = Commit
		done.Detail = commitMessage(call.command)
		done.Output, done.OutputLines = "", 0
	}
	return done
}

var (
	gitCommit     = regexp.MustCompile(`(?:^|[;&|(]\s*|\s)git\s+(?:(?:-[Cc]\s+\S+|-\S+)\s+)*commit(?:\s|$)`)
	commitFlagM   = regexp.MustCompile(`(?:^|\s)(?:-[a-zA-Z]*m|--message)(?:\s+|=)(?:"((?:[^"\\]|\\.)*)"|'([^']*)')`)
	commitHeredoc = regexp.MustCompile(`<<|\s(?:-F|--file)\b`)
)

func commitMessage(command string) string {
	if commitHeredoc.MatchString(command) {
		return ""
	}
	match := commitFlagM.FindStringSubmatch(command)
	if match == nil {
		return ""
	}
	return firstLine(match[1] + match[2])
}

func joinNonEmpty(parts ...string) string {
	return strings.Join(slices.DeleteFunc(slices.Clone(parts), func(p string) bool { return p == "" }), "\n")
}

// The CLI emits tool results as either strings or Messages API blocks.
func (b contentBlock) resultText() string {
	var whole string
	if json.Unmarshal(b.Content, &whole) == nil {
		return whole
	}
	var blocks []struct {
		Text string `json:"text"`
	}
	if json.Unmarshal(b.Content, &blocks) != nil {
		return ""
	}
	texts := make([]string, 0, len(blocks))
	for _, block := range blocks {
		texts = append(texts, block.Text)
	}
	return strings.Join(texts, "\n")
}

const (
	maxOutputLines = 40
	maxOutputBytes = 4000
)

func boundOutput(whole string) (string, int) {
	if whole == "" {
		return "", 0
	}
	lines := strings.Split(whole, "\n")
	kept := strings.Join(lines[:min(len(lines), maxOutputLines)], "\n")
	if len(kept) > maxOutputBytes {
		kept = strings.ToValidUTF8(kept[:maxOutputBytes], "")
	}
	if kept != whole {
		kept += "\n… output cut short"
		if len(lines) > maxOutputLines {
			kept += fmt.Sprintf(", %d more lines", len(lines)-maxOutputLines)
		}
	}
	return kept, len(lines)
}

var primaryInputKeys = []string{"command", "file_path", "pattern", "path", "url", "query", "description", "prompt"}

func primaryInput(input map[string]any) string {
	for _, key := range primaryInputKeys {
		if value := text(input[key]); value != "" {
			return value
		}
	}
	return ""
}

func text(value any) string {
	s, _ := value.(string)
	return s
}

func firstLine(s string) string {
	line, _, _ := strings.Cut(s, "\n")
	return strings.TrimRight(line, "\r")
}
