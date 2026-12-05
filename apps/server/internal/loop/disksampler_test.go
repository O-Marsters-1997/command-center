package loop_test

import (
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/git/gittest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/loop"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/published"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/stream"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/stream/streamtest"
)

type failingDisk struct{ gittest.Disk }

func (d failingDisk) Bytes(ctx context.Context, path string) (int64, error) {
	if path == "/wt/slow" {
		return 0, errors.New("du timed out")
	}
	return d.Disk.Bytes(ctx, path)
}

func TestDiskSampler_SampleOnce(t *testing.T) {
	t.Parallel()
	at := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	readings := published.NewDiskReadings()
	pub := &streamtest.Fake{}
	s := &loop.DiskSampler{
		Logger: slog.New(slog.DiscardHandler), Readings: readings, Clock: fixedClock(at), Publisher: pub,
		Paths: func() []string { return []string{"/wt/a", "/wt/slow"} },
		Disk:  failingDisk{gittest.Disk{Sizes: map[string]int64{"/wt/a": 2048}}},
	}
	readings.Set("/wt/slow", published.DiskReading{Bytes: 7, At: at.Add(-time.Hour)})

	s.SampleOnce(t.Context())

	got, _ := readings.Get("/wt/a")
	if diff := cmp.Diff(published.DiskReading{Bytes: 2048, At: at}, got); diff != "" {
		t.Errorf("reading for /wt/a (-want +got):\n%s", diff)
	}
	kept, _ := readings.Get("/wt/slow")
	if diff := cmp.Diff(published.DiskReading{Bytes: 7, At: at.Add(-time.Hour)}, kept); diff != "" {
		t.Errorf("a failed measurement changed the last reading (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff([]stream.Topic{stream.Tick}, pub.Topics()); diff != "" {
		t.Errorf("topics published (-want +got):\n%s", diff)
	}
}
