package loop_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/stream"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/stream/streamtest"
)

func TestLoop_RunOncePublishes(t *testing.T) {
	t.Parallel()
	published := &streamtest.Fake{}
	f := newLoopFixture(t, withPublisher(published))

	f.Tick(t)

	want := []stream.Topic{stream.Tick, stream.Tick, stream.Tick}
	if diff := cmp.Diff(want, published.Topics()); diff != "" {
		t.Errorf("topics published by one tick (-want +got):\n%s", diff)
	}
}
