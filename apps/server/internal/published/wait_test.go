package published_test

import (
	"context"
	"testing"
	"testing/synctest"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/published"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/stream"
)

func TestBoard_Wait(t *testing.T) {
	t.Parallel()

	t.Run("returns at once when the frame is already newer", func(t *testing.T) {
		t.Parallel()
		b := published.New(stream.Discard{})
		if err := b.Publish(t.Context(), reconcile.Frame{}); err != nil {
			t.Fatalf("Publish: %v", err)
		}
		if f := b.Wait(t.Context(), 0); f == nil || f.Seq != 1 {
			t.Errorf("Wait(0) = %+v, want seq 1", f)
		}
	})

	t.Run("returns the latest frame when after is beyond the current seq", func(t *testing.T) {
		t.Parallel()
		b := published.New(stream.Discard{})
		if err := b.Publish(t.Context(), reconcile.Frame{}); err != nil {
			t.Fatalf("Publish: %v", err)
		}
		if f := b.Wait(t.Context(), 9); f == nil || f.Seq != 1 {
			t.Errorf("Wait(9) = %+v, want seq 1", f)
		}
	})

	t.Run("blocks while after equals the current seq", func(t *testing.T) {
		t.Parallel()
		synctest.Test(t, func(t *testing.T) {
			b := published.New(stream.Discard{})
			if err := b.Publish(t.Context(), reconcile.Frame{}); err != nil {
				t.Fatalf("Publish: %v", err)
			}
			got := make(chan *published.Frame)
			go func() { got <- b.Wait(context.Background(), 1) }()
			synctest.Wait()
			if err := b.Publish(t.Context(), reconcile.Frame{}); err != nil {
				t.Fatalf("Publish: %v", err)
			}
			if f := <-got; f == nil || f.Seq != 2 {
				t.Errorf("Wait(1) = %+v, want seq 2", f)
			}
		})
	})

	t.Run("blocks until the next publish", func(t *testing.T) {
		t.Parallel()
		synctest.Test(t, func(t *testing.T) {
			b := published.New(stream.Discard{})
			got := make(chan *published.Frame)
			go func() { got <- b.Wait(context.Background(), 0) }()
			synctest.Wait()
			if err := b.Publish(t.Context(), reconcile.Frame{}); err != nil {
				t.Fatalf("Publish: %v", err)
			}
			if f := <-got; f == nil || f.Seq != 1 {
				t.Errorf("Wait(0) = %+v, want seq 1", f)
			}
		})
	})

	t.Run("returns the current frame when ctx is done", func(t *testing.T) {
		t.Parallel()
		b := published.New(stream.Discard{})
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		if f := b.Wait(ctx, 0); f != nil {
			t.Errorf("Wait on an unpublished board = %+v, want nil", f)
		}
	})
}
