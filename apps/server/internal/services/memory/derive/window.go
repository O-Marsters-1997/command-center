package memory

import (
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
)

const (
	MinSpan    = 30 * time.Minute
	MaxSpan    = 7 * 24 * time.Hour
	ZoomFactor = 4
)

func (w Window) ZoomIn(at time.Time) option.Option[Window] {
	return w.rescaled(at, w.To.Sub(w.From)/ZoomFactor)
}

func (w Window) ZoomOut(at time.Time) option.Option[Window] {
	return w.rescaled(at, w.To.Sub(w.From)*ZoomFactor)
}

func (w Window) rescaled(at time.Time, span time.Duration) option.Option[Window] {
	if span < MinSpan || span > MaxSpan {
		return option.None[Window]()
	}
	from := at.Add(-span / 2)
	return option.Some(Window{From: from, To: from.Add(span)})
}

func (w Window) Pan(buckets int, now time.Time) Window {
	shift := time.Duration(buckets) * w.Step()
	w = Window{From: w.From.Add(shift), To: w.To.Add(shift)}
	if over := w.To.Sub(now); over > 0 {
		w = Window{From: w.From.Add(-over), To: now}
	}
	return w
}
