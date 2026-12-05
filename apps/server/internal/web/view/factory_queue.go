package view

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/viewkit"
)

const (
	queueNextLine   = "Takes the free slot next"
	queueWaitLine   = "Waits for a free slot"
	queuePausedLine = "Held while launching is paused"
)

func (f *Factory) fillQueue(snap derive.Snapshot, all, scoped []Row) {
	load, caps := snap.Concurrency()
	pause := snap.Pause()
	f.Slots = buildSlots(all, load, caps)
	f.Queue = buildQueue(snap.LaunchQueue(), scoped, f.Slots.Free, pause.IsSome())
	f.Waiting = waitingRows(scoped)
	f.Waves = factoryWaves(snap, scoped)
	if pause.IsSome() {
		f.Paused = option.Some(f.Pause)
	}

	needsYou := 0
	for _, r := range scoped {
		if r.Glyph == derive.GlyphFailed || r.Glyph == derive.GlyphAttention {
			needsYou++
		}
	}
	f.KPIs = []viewkit.Figure{
		{Label: "Agents", Value: f.Slots.Aside},
		{Label: "Up next", Value: strconv.Itoa(len(f.Queue))},
		{Label: "Waiting", Value: strconv.Itoa(len(f.Waiting))},
		{Label: "Needs you", Value: strconv.Itoa(needsYou)},
	}
	f.Sub = fmt.Sprintf("%d working · %d up next · %d waiting", f.Counts.Working, len(f.Queue), len(f.Waiting))
}

func buildSlots(rows []Row, load derive.Load, caps derive.Caps) Slots {
	slots := Slots{
		Aside: fmt.Sprintf("%d of %d in use", load.Agents, caps.Agents),
		Free:  max(caps.Agents-load.Agents, 0),
	}
	if caps.Agents > 0 {
		slots.Pct = min(load.Agents*100/caps.Agents, 100)
	}
	for _, r := range rows {
		if r.Alive {
			slots.Refs = append(slots.Refs, r.Ticket())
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

func factoryWaves(snap derive.Snapshot, rows []Row) []WaveView {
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
	waves := []WaveView{}
	for _, feature := range features {
		for _, w := range waveViews(feature, snap, rows) {
			if w.Glyph == derive.GlyphDone {
				continue
			}
			w.Name = titles[feature] + " · " + w.Name
			waves = append(waves, w)
		}
	}
	return waves
}
