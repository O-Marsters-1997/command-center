package stream_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/stream"
)

func TestHub(t *testing.T) {
	t.Parallel()

	t.Run("subscribers see events in order with rising seq", func(t *testing.T) {
		t.Parallel()
		hub := stream.NewHub()
		events, cancel := hub.Subscribe()
		defer cancel()

		hub.Publish(stream.Tick)
		hub.Publish(stream.Projects)

		want := []stream.Event{{Seq: 1, Topic: stream.Tick}, {Seq: 2, Topic: stream.Projects}}
		got := []stream.Event{<-events, <-events}
		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("events (-want +got):\n%s", diff)
		}
	})

	t.Run("a subscriber that falls behind is closed", func(t *testing.T) {
		t.Parallel()
		hub := stream.NewHub()
		events, cancel := hub.Subscribe()
		defer cancel()

		for range 100 {
			hub.Publish(stream.Tick)
		}

		count := 0
		for range events {
			count++
		}
		if count == 0 || count >= 100 {
			t.Errorf("events delivered before close = %d, want a buffer's worth", count)
		}
	})
}
