package view

import (
	"bytes"
	_ "embed"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"slices"

	"github.com/O-Marsters-1997/command-center/internal/plan/agentlog"
	"github.com/O-Marsters-1997/command-center/internal/plan/option"
	"github.com/O-Marsters-1997/command-center/internal/services/transcripts"
	"github.com/O-Marsters-1997/command-center/internal/store"
)

type PhaseView struct {
	Skill string    `json:"skill"`
	Note  string    `json:"note"`
	At    string    `json:"at"`
	Items []LogItem `json:"items"`
}

type LogItem struct {
	Kind      string              `json:"kind"`
	Line      transcripts.LogLine `json:"line"`
	Group     CallGroup           `json:"group"`
	Folded    bool                `json:"folded"`
	FirstFail bool                `json:"first_fail"`
}

type CallGroup struct {
	Calls  int                   `json:"calls"`
	Failed int                   `json:"failed"`
	Mix    string                `json:"mix"` // tool-mix summary, shown on hover and when open
	Lines  []transcripts.LogLine `json:"lines"`
}

type LogDetail struct {
	Path       string                             `json:"path"`
	Streaming  bool                               `json:"streaming"`
	Lines      int                                `json:"lines"`
	PhaseCount int                                `json:"phase_count"`
	Phases     []PhaseView                        `json:"phases"`
	StreamPath string                             `json:"stream_path"`
	Worked     WorkedLine                         `json:"worked"`
	Summary    WorkedSummary                      `json:"summary"`
	Final      option.Option[transcripts.LogLine] `json:"final"`
}

type LogSource struct {
	Path      string              `json:"path"`
	Streaming bool                `json:"streaming"`
	TicketURL string              `json:"ticket_url"`
	Records   []store.Event       `json:"records"`
	Checks    []transcripts.Check `json:"checks"`
}

func BuildLogDetail(src LogSource, params Params) LogDetail {
	path, streaming, ticketURL, records := src.Path, src.Streaming, src.TicketURL, src.Records
	detail := LogDetail{Path: path, Streaming: streaming}
	records = slices.DeleteFunc(slices.Clone(records), func(e store.Event) bool { return !transcripts.RecordShown(e) })

	whole, resumeAt, err := wholeLines(path)
	if err != nil {
		return detail
	}
	detail.StreamPath = logStreamPath(ticketURL, resumeAt, lastRecordID(records), params.Log)
	if whole == nil && len(records) == 0 {
		return detail
	}

	var run agentlog.Run
	if whole != nil {
		if run, err = agentlog.Parse(bytes.NewReader(whole)); err != nil {
			return detail
		}
	}
	final := takeFinalAnswer(&run)
	stats := measure(run)
	mode := params.Log

	detail.Lines = run.Lines
	detail.PhaseCount = len(run.Phases)
	detail.Worked = stats.worked()
	detail.Summary = WorkedSummary{Wall: formatShort(stats.wall), Turns: stats.turns}
	mergeRecords(&run, records)
	detail.Phases = buildPhases(run.Phases, mode)
	gridChecks(detail.Phases, src.Checks)
	if final != "" {
		line := transcripts.SayLine(final)
		detail.Final = option.Some(line)
	}
	return detail
}

func gridChecks(phases []PhaseView, checks []transcripts.Check) {
	if len(checks) == 0 {
		return
	}
	var last *transcripts.LogLine
	for i := range phases {
		for j := range phases[i].Items {
			if line := &phases[i].Items[j].Line; line.Record == store.EventChecksLanded {
				last = line
			}
		}
	}
	if last == nil {
		return
	}
	last.Verb, last.Arg, last.Checks = "checks", "", checks
	for i := range phases {
		phases[i].Items = slices.DeleteFunc(phases[i].Items, func(it LogItem) bool {
			return it.Line.Record == store.EventChecksLanded && it.Line.Checks == nil
		})
	}
}

func lastRecordID(records []store.Event) int64 {
	var last int64
	for _, r := range records {
		last = max(last, r.ID)
	}
	return last
}

func mergeRecords(run *agentlog.Run, records []store.Event) {
	for _, r := range records {
		if len(run.Phases) == 0 {
			run.Phases = append(run.Phases, agentlog.Phase{})
		}
		record := transcripts.RecordOf(r)
		if !run.Start.IsZero() {
			record.At = r.At.Sub(run.Start)
		}
		phaseIdx := 0
		for i, p := range run.Phases {
			if p.At <= record.At {
				phaseIdx = i
			}
		}
		phase := &run.Phases[phaseIdx]
		at := slices.IndexFunc(phase.Events, func(e agentlog.Event) bool { return e.At > record.At })
		if at < 0 {
			at = len(phase.Events)
		}
		phase.Events = slices.Insert(phase.Events, at, record)
	}
}

func wholeLines(path string) ([]byte, int64, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, 0, nil
	}
	if err != nil {
		return nil, 0, fmt.Errorf("read agent log %s: %w", path, err)
	}
	// External agent log writers may leave a partial line; the SSE tail must receive it instead.
	end := bytes.LastIndexByte(data, '\n')
	if end < 0 {
		return nil, 0, nil
	}
	return data[:end+1], int64(end + 1), nil
}

func takeFinalAnswer(run *agentlog.Run) string {
	if run.Result.IsNone() || len(run.Phases) == 0 {
		return ""
	}
	last := &run.Phases[len(run.Phases)-1]
	if len(last.Events) == 0 || last.Events[len(last.Events)-1].Kind != agentlog.Say {
		return ""
	}
	final := last.Events[len(last.Events)-1].Detail
	last.Events = last.Events[:len(last.Events)-1]
	return final
}

func buildPhases(phases []agentlog.Phase, mode transcripts.LogFilter) []PhaseView {
	firstFail := firstFailureIndex(phases)
	idx := 0
	var views []PhaseView
	for _, phase := range phases {
		b := phaseBuilder{mode: mode}
		for _, event := range phase.Events {
			b.add(event, idx == firstFail)
			idx++
		}
		b.flush()
		at := transcripts.FormatOffset(phase.At)
		views = append(views, PhaseView{Skill: phase.Skill, Note: phase.Note, At: at, Items: b.items})
	}
	return views
}

type phaseBuilder struct {
	mode    transcripts.LogFilter
	items   []LogItem
	pending transcripts.Pending
}

func (b *phaseBuilder) add(event agentlog.Event, anchor bool) {
	switch event.Kind {
	case agentlog.Say:
		b.flush()
		if transcripts.KindShown(b.mode, event.Kind) {
			b.items = append(b.items, LogItem{Kind: "say", Line: transcripts.SayLine(event.Detail)})
		}
	case agentlog.Record, agentlog.Commit:
		b.flush()
		if transcripts.KindShown(b.mode, event.Kind) {
			b.items = append(b.items, LogItem{Kind: event.Kind.String(), Line: transcripts.LineOf(event)})
		}
	case agentlog.Pass, agentlog.Fail:
		b.pending.Answer(event, anchor)
	case agentlog.Cmd:
		b.pending.Cmd(event, anchor)
	case agentlog.Skill, agentlog.File, agentlog.Tool:
		b.pending.Call(event)
	}
}

func (b *phaseBuilder) flush() {
	flushed := b.pending.Flush(b.mode)
	if len(flushed.Lines) > 0 {
		group := CallGroup{Calls: len(flushed.Lines), Failed: flushed.Failed, Mix: flushed.Mix, Lines: flushed.Lines}
		b.items = append(b.items, LogItem{Kind: "calls", Group: group, Folded: true})
	}
	if flushed.HiddenAnchor {
		b.items = append(b.items, LogItem{Kind: "anchor", FirstFail: true})
	}
}

func firstFailureIndex(phases []agentlog.Phase) int {
	idx := 0
	for _, phase := range phases {
		for _, e := range phase.Events {
			if transcripts.FailedEvent(e) {
				return idx
			}
			idx++
		}
	}
	return -1
}

func logStreamPath(ticketURL string, from, afterRecord int64, mode transcripts.LogFilter) string {
	path := fmt.Sprintf("/ticket/%s/log?from=%d&records=%d", url.PathEscape(ticketURL), from, afterRecord)
	if mode != transcripts.LogFilterUnknown && mode != transcripts.LogAll {
		path += "&log=" + url.QueryEscape(string(mode))
	}
	return path
}
