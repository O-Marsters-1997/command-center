package view

import (
	"cmp"
	"context"
	"fmt"
	"net/url"
	"strconv"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/memory"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
)

const memoryMaxSpan = 31 * 24 * time.Hour

var memoryPresets = []memory.Preset{memory.Preset1h, memory.Preset6h, memory.Preset24h, memory.Preset7d}

type RangeLink struct {
	Label   string `json:"label"`
	Path    string `json:"path"`
	Current bool   `json:"current"`
}

type Tick struct {
	Left  float64 `json:"left"`
	Label string  `json:"label"`
}

type ProcRow struct {
	Args string `json:"args"`
	GB   string `json:"gb"`
}

type BreakdownRun struct {
	Ref   string    `json:"ref"`
	Title string    `json:"title"`
	GB    string    `json:"gb"`
	Procs []ProcRow `json:"procs"`
}

type BreakdownView struct {
	Runs    []BreakdownRun `json:"runs"`
	OtherGB string         `json:"other_gb"`
}

type MemoryCaption struct {
	Label     string                        `json:"label"`
	GB        string                        `json:"gb"`
	Spike     bool                          `json:"spike"`
	Culprit   option.Option[memory.Culprit] `json:"culprit"`
	Breakdown option.Option[BreakdownView]  `json:"breakdown"`
}

func breakdownView(b memory.Breakdown, rows map[int64]Row) option.Option[BreakdownView] {
	if len(b.Runs) == 0 {
		return option.None[BreakdownView]()
	}
	v := BreakdownView{Runs: make([]BreakdownRun, len(b.Runs)), OtherGB: gigabytes(b.Other)}
	for i, r := range b.Runs {
		row, known := rows[r.RunID]
		ref := "run " + strconv.FormatInt(r.RunID, 10)
		if known {
			ref = row.Repo + row.Ticket()
		}
		v.Runs[i] = BreakdownRun{Ref: ref, Title: row.Title, GB: gigabytes(r.RSS), Procs: make([]ProcRow, len(r.Procs))}
		for j, p := range r.Procs {
			v.Runs[i].Procs[j] = ProcRow{Args: cmp.Or(p.Args, p.Name), GB: gigabytes(p.RSS)}
		}
	}
	return option.Some(v)
}

type MemoryBar struct {
	Start    time.Time `json:"start"`
	End      time.Time `json:"end"`
	Pct      int       `json:"pct"`
	Title    string    `json:"title"`
	Spike    bool      `json:"spike"`
	Path     string    `json:"path"`
	Selected bool      `json:"selected"`
}

type MemoryChart struct {
	Presets   []RangeLink                  `json:"presets"`
	Bars      []MemoryBar                  `json:"bars"`
	Ticks     []Tick                       `json:"ticks"`
	Threshold int                          `json:"threshold"`
	Caption   option.Option[MemoryCaption] `json:"caption"`
	ReadError string                       `json:"read_error"`

	Title      string `json:"title"`
	Note       string `json:"note"`
	LimitLabel string `json:"limit_label"`

	PrevPath    string                `json:"prev_path"`
	NextPath    string                `json:"next_path"`
	PanPrevPath string                `json:"pan_prev_path"`
	PanNextPath string                `json:"pan_next_path"`
	ZoomInPath  option.Option[string] `json:"zoom_in_path"`
	ZoomOutPath option.Option[string] `json:"zoom_out_path"`

	buckets  []memory.Bucket
	selected int
}

const memorySpikePct = int(memory.SpikeRatio * 100)

func bucketPct(b memory.Bucket) int {
	p, ok := b.Peak.Get()
	if !ok || p.Total <= 0 {
		return 0
	}
	return int(min(100, max(0, p.Used*100/p.Total)))
}

func limitLabel(buckets []memory.Bucket) string {
	for _, b := range buckets {
		if p, ok := b.Peak.Get(); ok && p.Total > 0 {
			return fmt.Sprintf("%d%% of %.0f GB", memorySpikePct, float64(p.Total)/(1<<30))
		}
	}
	return ""
}

func bucketTitle(b memory.Bucket) string {
	p, ok := b.Peak.Get()
	if !ok {
		return bucketLabel(b) + ", no samples"
	}
	title := bucketLabel(b) + ", " + gigabytes(p.Used)
	if b.Spike {
		title += fmt.Sprintf(", over %d%%", memorySpikePct)
	}
	return title
}

func (c MemoryChart) withLinks(p ActivityParams, w memory.Window, now time.Time) MemoryChart {
	sel := c.buckets[c.selected]

	prev := w.Pan(-1, now)
	c.PanPrevPath = memoryPath(p, prev.From, prev.To, option.Some(prev.From))
	if w.To.Before(now) {
		next := w.Pan(1, now)
		c.PanNextPath = memoryPath(p, next.From, next.To, option.Some(next.To.Add(-time.Second)))
	}
	c.PrevPath, c.NextPath = c.PanPrevPath, c.PanNextPath
	if c.selected > 0 {
		c.PrevPath = memoryPath(p, w.From, w.To, option.Some(c.buckets[c.selected-1].Start))
	}
	if c.selected < len(c.buckets)-1 {
		c.NextPath = memoryPath(p, w.From, w.To, option.Some(c.buckets[c.selected+1].Start))
	}
	c.Bars = make([]MemoryBar, len(c.buckets))
	for i, b := range c.buckets {
		c.Bars[i] = MemoryBar{
			Start: b.Start, End: b.End, Pct: bucketPct(b), Title: bucketTitle(b), Spike: b.Spike,
			Path: memoryPath(p, w.From, w.To, option.Some(b.Start)), Selected: i == c.selected,
		}
	}

	centre := sel.Start.Add(w.Step() / 2)
	zoomPath := func(z option.Option[memory.Window]) option.Option[string] {
		zw, ok := z.Get()
		if !ok {
			return option.None[string]()
		}
		zw = zw.Pan(0, now)
		return option.Some(memoryPath(p, zw.From, zw.To, option.Some(sel.Start)))
	}
	c.ZoomInPath, c.ZoomOutPath = zoomPath(w.ZoomIn(centre)), zoomPath(w.ZoomOut(centre))
	return c
}

func memoryPath(p ActivityParams, from, to time.Time, at option.Option[time.Time]) string {
	q, _ := url.ParseQuery(p.Encode())
	q.Set("from", strconv.FormatInt(from.Unix(), 10))
	q.Set("to", strconv.FormatInt(to.Unix(), 10))
	if t, ok := at.Get(); ok {
		q.Set("at", strconv.FormatInt(t.Unix(), 10))
	}
	return withQuery("/activity", q.Encode())
}

func bucketLabel(b memory.Bucket) string {
	return b.Start.Format("Mon 15:04") + "–" + b.End.Format("15:04")
}

func gigabytes(n int64) string { return fmt.Sprintf("%.1f GB", float64(n)/(1<<30)) }

func parseMemoryQuery(q url.Values, now time.Time) (memory.Window, option.Option[time.Time]) {
	unix := func(key string) (time.Time, bool) {
		n, err := strconv.ParseInt(q.Get(key), 10, 64)
		return time.Unix(n, 0).In(now.Location()), err == nil
	}
	w := memory.PresetWindow(memory.Preset24h, now)
	from, okFrom := unix("from")
	to, okTo := unix("to")
	if okFrom && okTo && from.Before(to) && to.Sub(from) <= memoryMaxSpan {
		w = memory.Window{From: from, To: to}
	}
	at := option.None[time.Time]()
	if t, ok := unix("at"); ok {
		at = option.Some(t)
	}
	return w, at
}

func slideToNow(w memory.Window, now time.Time) memory.Window {
	to := floorLocal(now, w.Step()).Add(w.Step())
	return memory.Window{From: to.Add(-w.To.Sub(w.From)), To: to}
}

func floorLocal(t time.Time, step time.Duration) time.Time {
	midnight := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
	return midnight.Add(t.Sub(midnight) / step * step)
}

func memoryTicks(w memory.Window) []Tick {
	span := w.To.Sub(w.From)
	var at []time.Time
	layout := "15:04"
	if span > 36*time.Hour {
		layout = "Mon 2"
		d := w.From
		for t := time.Date(d.Year(), d.Month(), d.Day()+1, 0, 0, 0, 0, d.Location()); t.Before(w.To); t = t.AddDate(0, 0, 1) {
			at = append(at, t)
		}
	} else {
		step := time.Hour
		switch {
		case span <= 2*time.Hour:
			step = 15 * time.Minute
		case span > 12*time.Hour:
			step = 3 * time.Hour
		}
		for t := floorLocal(w.From, step).Add(step); t.Before(w.To); t = t.Add(step) {
			at = append(at, t)
		}
	}
	ticks := make([]Tick, len(at))
	for i, t := range at {
		ticks[i] = Tick{Left: float64(t.Sub(w.From)) / float64(span) * 100, Label: t.Format(layout)}
	}
	return ticks
}

func memoryPresetLinks(p ActivityParams, current memory.Window, now time.Time) []RangeLink {
	links := make([]RangeLink, len(memoryPresets))
	for i, preset := range memoryPresets {
		w := slideToNow(memory.PresetWindow(preset, now), now)
		links[i] = RangeLink{
			Label: string(preset), Path: memoryPath(p, w.From, w.To, option.None[time.Time]()),
			Current: w.To.Sub(w.From) == current.To.Sub(current.From),
		}
	}
	return links
}

func (r *Reader) MemoryChart(ctx context.Context, now time.Time, q url.Values) (MemoryChart, error) {
	params := ParseActivityParams(q, ParseParams(q))
	f, err := r.loadFrame(ctx, now, Params{Project: params.Project, Feature: params.Feature})
	if err != nil {
		return MemoryChart{}, fmt.Errorf("load frame: %w", err)
	}
	params.Project, params.Feature = f.params.Project, f.params.Feature
	return r.memoryChart(ctx, params, q, now, runRows(f.rows, f.in.Runs)), nil
}

func runRows(rows []Row, runs map[derive.TicketURL]derive.RunSummary) map[int64]Row {
	byRun := map[int64]Row{}
	for _, row := range rows {
		if run, ok := runs[derive.TicketURL(row.URL)]; ok {
			byRun[int64(run.ID)] = row
		}
	}
	return byRun
}

func (r *Reader) memoryChart(
	ctx context.Context, p ActivityParams, q url.Values, now time.Time, runRows map[int64]Row,
) MemoryChart {
	w, at := parseMemoryQuery(q, now)
	live := w.Live(now)
	if live {
		w = slideToNow(w, now)
	}
	chart := MemoryChart{
		Title: "Memory", Note: "Peak memory on this machine. Not scoped to a project.",
		Presets: memoryPresetLinks(p, w, now), Ticks: memoryTicks(w), Threshold: memorySpikePct,
		Caption: option.None[MemoryCaption](), ZoomInPath: option.None[string](), ZoomOutPath: option.None[string](),
	}
	failed := func(err error) MemoryChart {
		return MemoryChart{
			Title: chart.Title, Note: chart.Note,
			Presets: chart.Presets, Bars: []MemoryBar{}, Ticks: []Tick{}, Threshold: memorySpikePct,
			Caption: chart.Caption, ZoomInPath: chart.ZoomInPath, ZoomOutPath: chart.ZoomOutPath,
			ReadError: fmt.Sprintf("Could not load memory: %v", err),
		}
	}
	peaks, err := r.memory.Peaks(ctx, w)
	if err != nil {
		return failed(err)
	}
	chart.buckets = memory.Buckets(w, peaks)
	chart.LimitLabel = limitLabel(chart.buckets)
	chart.selected = memory.Select(chart.buckets, at)
	b := chart.buckets[chart.selected]
	caption := MemoryCaption{
		Label: bucketLabel(b), Spike: b.Spike,
		Culprit: option.None[memory.Culprit](), Breakdown: option.None[BreakdownView](),
	}
	if peak, ok := b.Peak.Get(); ok {
		procs, err := r.memory.Processes(ctx, peak.Sample)
		if err != nil {
			return failed(err)
		}
		caption.GB = gigabytes(peak.Used)
		caption.Culprit = memory.CulpritOf(procs)
		caption.Breakdown = breakdownView(memory.BreakdownOf(peak, procs), runRows)
	}
	chart.Caption = option.Some(caption)
	return chart.withLinks(p, w, now)
}
