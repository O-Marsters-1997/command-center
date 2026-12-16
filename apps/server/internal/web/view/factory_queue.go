package view

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
)

const (
	queueNextLine   = "Takes the free slot next"
	queueWaitLine   = "Waits for a free slot"
	queuePausedLine = "Held while launching is paused"
	queueNote       = "What the loop launches next, in order. " +
		"Ready tickets take a free slot; armed ones launch when their blockers merge."
	queueEmpty    = "Nothing ready or armed in this scope. Arm a blocked ticket below, or launch a feature."
	waitingNote   = "Not armed. Each needs a launch from you once its blockers merge, or arm it now."
	waitingEmpty  = "Nothing else waits on a blocker in this scope."
	freeSlotLabel = "Free slot"
)

func (f *Factory) fillQueue(snap derive.Snapshot, fiveHour Limit, all, scoped []Row) {
	load, caps := snap.Concurrency()
	pause := snap.Pause()
	f.Slots = buildSlots(all, load, caps)
	f.Queue = buildQueue(snap.LaunchQueue(), scoped, f.Slots.Free, pause.IsSome())
	f.Waiting = waitingRows(scoped)
	f.QueueNote, f.QueueEmpty = queueNote, queueEmpty
	f.WaitingNote, f.WaitingEmpty = waitingNote, waitingEmpty
	f.Waves = factoryWaves(snap, scoped)
	if pause.IsSome() {
		f.Paused = option.Some(f.Pause)
	}

	if len(f.Queue) > 0 && f.Queue[0].Line == queueNextLine {
		f.Slots.FreeNote = f.Queue[0].Row.Ticket() + " takes it next"
	}
	f.KPIs = factoryKPIs(f.Slots, f.Queue, load, caps, fiveHour, scoped)
	f.Sub = fmt.Sprintf("%d %s working · %d up next · %d of %d slots in use",
		f.Counts.Working, plural(f.Counts.Working, "agent", "agents"), len(f.Queue), load.Agents, caps.Agents)
}

func factoryKPIs(
	slots Slots,
	queue []QueueRow,
	load derive.Load,
	caps derive.Caps,
	fiveHour Limit,
	rows []Row,
) []FactoryKPI {
	var ready, armed, running int
	projects := map[string]bool{}
	for _, r := range rows {
		switch {
		case r.Alive:
			running++
			projects[r.Project] = true
		case r.Glyph == derive.GlyphReady:
			ready++
		}
	}
	for _, q := range queue {
		if q.Row.Glyph == derive.GlyphBlocked {
			armed++
		}
	}
	working := FactoryKPI{Label: "Agents working", Value: strconv.Itoa(running)}
	if n := len(projects); n > 0 {
		working.Sub = fmt.Sprintf("across %d %s", n, plural(n, "project", "projects"))
	} else {
		working.Sub = "nothing running"
	}
	readyKPI := FactoryKPI{Label: "Ready", Value: strconv.Itoa(ready), Sub: "nothing ready"}
	if ready > 0 {
		readyKPI.Sub = fmt.Sprintf("%d fit now", min(ready, slots.Free))
	}
	armedKPI := FactoryKPI{Label: "Armed", Value: strconv.Itoa(armed), Sub: "none armed"}
	if armed > 0 {
		armedKPI.Sub = "launches on unlock"
	}
	return []FactoryKPI{
		{
			Label: "Slots in use",
			Value: fmt.Sprintf("%d of %d", load.Agents, caps.Agents),
			Sub:   fmt.Sprintf("%d free", slots.Free),
		},
		working,
		readyKPI,
		armedKPI,
		{Label: "Five-hour", Value: fiveHour.Value, Sub: fiveHour.Reset},
	}
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

func buildSlots(rows []Row, load derive.Load, caps derive.Caps) Slots {
	slots := Slots{
		Aside:     fmt.Sprintf("%d of %d in use", load.Agents, caps.Agents),
		Free:      max(caps.Agents-load.Agents, 0),
		FreeLabel: freeSlotLabel,
		Running:   []Row{},
	}
	if caps.Agents > 0 {
		slots.Pct = min(load.Agents*100/caps.Agents, 100)
	}
	for _, r := range rows {
		if r.Alive {
			slots.Running = append(slots.Running, r)
		}
	}
	return slots
}

func buildQueue(order []derive.TicketURL, rows []Row, free int, paused bool) []QueueRow {
	byURL := make(map[string]Row, len(rows))
	for _, r := range rows {
		byURL[r.URL] = r
	}
	var queue []QueueRow
	for _, url := range order {
		r, ok := byURL[string(url)]
		if !ok || r.Alive {
			continue
		}
		line := queueWaitLine
		switch {
		case paused:
			line = queuePausedLine
		case len(queue) < free:
			line = queueNextLine
		}
		queue = append(queue, QueueRow{Pos: len(queue) + 1, Row: r, Line: line})
	}
	return queue
}

func waitingRows(rows []Row) []Row {
	waiting := []Row{}
	for _, r := range rows {
		if r.Stage == derive.StageBlocked {
			waiting = append(waiting, r)
		}
	}
	return waiting
}

func factoryWaves(snap derive.Snapshot, rows []Row) []FeatureWaves {
	titles := map[string]string{}
	for _, r := range rows {
		if r.Feature != "" {
			titles[r.Feature] = featureTitle(r)
		}
	}
	features := make([]string, 0, len(titles))
	for feature := range titles {
		features = append(features, feature)
	}
	slices.SortFunc(features, func(a, b string) int { return cmp.Compare(titles[a], titles[b]) })
	out := []FeatureWaves{}
	for _, feature := range features {
		derived := derive.Waves(feature, snap)
		waves := waveViews(derived, rows)
		fw := FeatureWaves{Name: titles[feature], Path: FeaturePath(feature), Waves: waves}
		merged, total := 0, 0
		for _, w := range waves {
			total += len(w.Tickets)
			for _, r := range w.Tickets {
				if r.State == derive.PRMerged {
					merged++
				}
			}
		}
		if total == 0 || merged == total {
			continue
		}
		fw.Pct = merged * 100 / total
		current := slices.IndexFunc(waves, func(w WaveView) bool { return w.Glyph != derive.GlyphDone })
		fw.Line = fmt.Sprintf("Wave %d of %d · %d of %d merged", current+1, len(waves), merged, total)
		fw.Next = unlockLine(derived, current)
		for i := range waves {
			waves[i].Glyph, waves[i].Line = waveChip(waves[i])
		}
		out = append(out, fw)
	}
	return out
}

func unlockLine(waves []derive.Wave, current int) string {
	for _, w := range waves[current:] {
		if len(w.Waits) > 0 {
			return fmt.Sprintf("Wave %d unlocks %s.", w.N, whenMerged(w.Waits))
		}
	}
	return "Nothing left waiting; merging the rest finishes the feature."
}

type waveTally struct {
	word string
	has  func(Row) bool
}

var waveTallies = []waveTally{
	{"failed", func(r Row) bool { return r.Glyph == derive.GlyphFailed }},
	{"needs you", func(r Row) bool { return r.Glyph == derive.GlyphAttention && r.Stage != derive.StageReview }},
	{"to review", func(r Row) bool { return r.Stage == derive.StageReview }},
	{"running", func(r Row) bool { return r.Alive }},
	{"ready", func(r Row) bool { return r.Glyph == derive.GlyphReady }},
	{"blocked", func(r Row) bool { return r.Glyph == derive.GlyphBlocked }},
	{"merged", func(r Row) bool { return r.State == derive.PRMerged }},
}

func waveChip(w WaveView) (derive.GlyphWord, string) {
	if w.Glyph == derive.GlyphDone {
		return w.Glyph, "merged"
	}
	glyph := w.Glyph
	counts := make([]int, len(waveTallies))
	for _, r := range w.Tickets {
		glyph = louder(glyph, r.Glyph)
		if i := slices.IndexFunc(waveTallies, func(t waveTally) bool { return t.has(r) }); i >= 0 {
			counts[i]++
		}
	}
	var parts []string
	for i, n := range counts {
		if n > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", n, waveTallies[i].word))
		}
	}
	if len(parts) == 0 {
		return glyph, w.Line
	}
	return glyph, strings.Join(parts, ", ")
}
