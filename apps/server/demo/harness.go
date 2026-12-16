package demo

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/harness"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/runner"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/spend"
)

const (
	entryInit    = "init"
	entryTurn    = "turn"
	entryReading = "reading"
	entryResult  = "result"

	demoModel         = "claude-sonnet-5"
	demoContextWindow = 200_000
)

type call struct {
	ID   string `json:"id"`
	Tool string `json:"tool"`
	File string `json:"file"`
}

type entry struct {
	At      time.Time       `json:"at"`
	Kind    string          `json:"kind"`
	Text    string          `json:"text,omitempty"`
	Calls   []call          `json:"calls,omitempty"`
	Input   int64           `json:"input,omitempty"`
	Output  int64           `json:"output,omitempty"`
	Reading []spend.Reading `json:"reading,omitempty"`
	Outcome string          `json:"outcome,omitempty"`
	Turns   int             `json:"turns,omitempty"`
	WallMS  int64           `json:"wall_ms,omitempty"`
	CostUSD float64         `json:"cost_usd,omitempty"`
}

func (e entry) request() spend.Request {
	return spend.Request{At: e.At, Model: demoModel, Input: e.Input, Output: e.Output}
}

func (e entry) events(start time.Time) []harness.Event {
	at := e.At.Sub(start)
	var out []harness.Event
	if e.Text != "" {
		out = append(out, harness.Event{At: at, Kind: harness.EventSay, Detail: e.Text})
	}
	for _, c := range e.Calls {
		out = append(out, harness.Event{At: at, Kind: harness.EventFile, Tool: c.Tool, Detail: c.File, CallID: c.ID})
	}
	return out
}

func readEntries(r io.Reader) ([]entry, error) {
	var out []entry
	scanner := bufio.NewScanner(r)
	scanner.Buffer(nil, 1<<20)
	for scanner.Scan() {
		var e entry
		if err := json.Unmarshal(scanner.Bytes(), &e); err != nil {
			return nil, fmt.Errorf("decode demo log line: %w", err)
		}
		out = append(out, e)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read demo log: %w", err)
	}
	return out, nil
}

func readEntriesAt(path string) ([]entry, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open demo log: %w", err)
	}
	entries, err := readEntries(f)
	return entries, errors.Join(err, f.Close())
}

type Harness struct{ *Agent }

var _ harness.Harness = Harness{}

func (h Harness) Spawn(ctx context.Context, spec harness.Spec) (runner.SpawnResult, error) {
	return h.Agent.Spawn(ctx, runner.SpawnConfig{
		WorktreePath: spec.WorktreePath, LogFile: spec.LogFile, OnExit: spec.OnExit,
	})
}

func (Harness) Resumable(string) bool { return false }

func (Harness) Outcome(run harness.RunFiles) (harness.Outcome, error) {
	entries, err := readEntriesAt(run.LogPath)
	if err != nil {
		return harness.Outcome{}, err
	}
	out := harness.Outcome{Asked: option.None[string](), Handoff: option.None[string]()}
	for _, e := range entries {
		switch e.Kind {
		case entryTurn:
			out.Requests = append(out.Requests, e.request())
		case entryReading:
			out.Readings = append(out.Readings, e.Reading...)
		}
	}
	return out, nil
}

func (Harness) Transcript(run harness.RunFiles) (harness.Transcript, error) {
	entries, err := readEntriesAt(run.LogPath)
	if err != nil || len(entries) == 0 {
		return harness.Transcript{}, err
	}
	var t harness.Transcript
	for _, e := range entries {
		for _, ev := range e.events(entries[0].At) {
			kind := harness.KindFile
			if ev.Kind == harness.EventSay {
				kind = harness.KindSay
			}
			t.Events = append(t.Events, harness.TranscriptEvent{
				At: ev.At, Kind: kind, Tool: ev.Tool, Detail: ev.Detail, CallID: ev.CallID,
			})
		}
	}
	return t, nil
}

func (Harness) LocalRequests(time.Time, time.Time) ([]spend.Request, error) { return nil, nil }

func (Harness) Statusline([]byte) ([]spend.Reading, error) { return nil, nil }

type Logs struct{}

var _ harness.Logs = Logs{}

func (Logs) Metrics(path string) (harness.RunMetrics, error) {
	entries, err := readEntriesAt(path)
	if err != nil {
		return harness.RunMetrics{}, err
	}
	if len(entries) == 0 {
		return harness.RunMetrics{}, fmt.Errorf("demo log %s: %w", path, harness.ErrNoParseableLines)
	}
	m := harness.RunMetrics{Tools: map[string]int{}}
	for _, e := range entries {
		switch e.Kind {
		case entryTurn:
			m.Turns++
			m.Input += e.Input
			m.Output += e.Output
			m.Requests = append(m.Requests, harness.RequestUsage{At: e.At, Model: demoModel, Input: e.Input, Output: e.Output})
			m.Weight += spend.WeightOf(e.request())
			for _, c := range e.Calls {
				m.Tools[c.Tool]++
			}
		case entryResult:
			m.Wall = option.Some(time.Duration(e.WallMS) * time.Millisecond)
		}
	}
	return m, nil
}

func (Logs) Run(r io.Reader) (harness.Run, error) {
	entries, err := readEntries(r)
	if err != nil {
		return harness.Run{}, err
	}
	if len(entries) == 0 {
		return harness.Run{}, harness.ErrNoParseableLines
	}
	run := harness.Run{Start: entries[0].At, Lines: len(entries), Result: option.None[harness.Result]()}
	phase := harness.Phase{}
	for _, e := range entries {
		run.End = e.At.Sub(run.Start)
		phase.Events = append(phase.Events, e.events(run.Start)...)
		switch e.Kind {
		case entryTurn:
			phase.Turns++
		case entryResult:
			run.Result = option.Some(harness.Result{
				Outcome: e.Outcome, Duration: time.Duration(e.WallMS) * time.Millisecond, Turns: e.Turns, CostUSD: e.CostUSD,
			})
		}
	}
	run.Phases = []harness.Phase{phase}
	return run, nil
}

func (Logs) Raw(r io.Reader) ([]harness.RawLine, error) {
	entries, err := readEntries(r)
	if err != nil {
		return nil, err
	}
	lines := make([]harness.RawLine, len(entries))
	for i, e := range entries {
		encoded, err := json.Marshal(e)
		if err != nil {
			return nil, fmt.Errorf("encode demo log line: %w", err)
		}
		lines[i] = harness.RawLine{N: i + 1, At: e.At, Type: e.Kind, Summary: e.Text, JSON: string(encoded)}
	}
	return lines, nil
}

type tail struct{ start time.Time }

func (t *tail) Read(line []byte) []harness.Event {
	entries, err := readEntries(bytes.NewReader(line))
	if err != nil || len(entries) == 0 {
		return nil
	}
	if t.start.IsZero() {
		t.start = entries[0].At
	}
	return entries[0].events(t.start)
}

func (Logs) Tail() harness.LineReader { return &tail{} }

func (Logs) LastContext(requests []harness.RequestUsage) option.Option[harness.ContextUse] {
	if len(requests) == 0 {
		return option.None[harness.ContextUse]()
	}
	return option.Some(harness.ContextUse{Used: requests[len(requests)-1].Input, Window: demoContextWindow})
}
