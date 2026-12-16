package web

import (
	"context"
	"io/fs"
	"log/slog"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/gh"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/harness"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/published"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/factory"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/insights"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/memory"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/repos"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/review"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/transcripts"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/spend"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/stream"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/web/view"
)

type Nudger interface{ Nudge() }

type StatuslineRecorder interface {
	RecordStatusline(ctx context.Context, readings []spend.Reading) error
}

type Clock interface{ Now() time.Time }

type Deps struct {
	Logger           *slog.Logger
	Clock            Clock
	DataDir          string
	Build            string
	Nudger           Nudger
	SpendLimit5h     int
	BoardPollSeconds int
	AgentCommand     []string
	Hub              *stream.Hub
	Board            *published.Board
	Disk             *published.DiskReadings
	Insights         *insights.Module
	Usage            view.Spender
	Statusline       StatuslineRecorder
	Harness          harness.Harness
	Logs             harness.Logs
	Reconcile        *reconcile.Module
	Factory          *factory.Module
	Review           *review.Module
	Memory           *memory.Module
	Repos            *repos.Module
	Transcripts      *transcripts.Module
	Assets           fs.FS
}

type Option func(*Server)

func WithStreamHeartbeat(d time.Duration) Option { return func(s *Server) { s.heartbeat = d } }

func WithPushableSource(list func(context.Context) ([]gh.RepoSummary, error)) Option {
	return func(s *Server) { s.pushable.list = list }
}
