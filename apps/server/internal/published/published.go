package published

import (
	"sync/atomic"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/stream"
)

type Frame struct {
	Seq   uint64
	Frame reconcile.Frame
}

type Board struct {
	pub    stream.Publisher
	seq    atomic.Uint64
	latest atomic.Pointer[Frame]
}

func New(pub stream.Publisher) *Board { return &Board{pub: pub} }

func (b *Board) Publish(f reconcile.Frame) {
	b.latest.Store(&Frame{Seq: b.seq.Add(1), Frame: f})
	b.pub.Publish(stream.Tick)
}

func (b *Board) Seq() uint64 { return b.seq.Load() }

func (b *Board) Latest() (Frame, bool) {
	f := b.latest.Load()
	if f == nil {
		return Frame{}, false
	}
	return *f, true
}
