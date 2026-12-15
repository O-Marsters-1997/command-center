package harness

import (
	"context"
	"os"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/runner"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/spend"
)

type Session struct {
	ID     string
	Resume bool
}

type Spec struct {
	WorktreePath     string
	SettingsPath     string
	SystemPromptPath string
	MCPConfigPath    string
	Model            string
	Effort           option.Option[runner.Effort]
	Tools            []string
	Prompt           string
	PromptPath       string
	Session          Session
	LogFile          *os.File
	Env              []string
	OnExit           func()
}

type RunFiles struct {
	LogPath   string
	SessionID string
}

type Outcome struct {
	Requests []spend.Request
	Readings []spend.Reading
	Asked    option.Option[string]
	Handoff  option.Option[string]
}

type Harness interface {
	Spawn(ctx context.Context, spec Spec) (runner.SpawnResult, error)
	Liveness(pgid int, wantStart, now time.Time) (bool, error)
	Cancel(pgid int) error
	Reap(pid int) (exitCode int, ok bool)
	Resumable(sessionID string) bool
	Outcome(run RunFiles) (Outcome, error)
	Transcript(run RunFiles) (Transcript, error)
	LocalRequests(from, to time.Time) ([]spend.Request, error)
	Statusline(payload []byte) ([]spend.Reading, error)
}

type Transcript struct {
	Events []TranscriptEvent
}

type TranscriptKind string

const (
	KindSkill  TranscriptKind = "skill"
	KindFile   TranscriptKind = "file"
	KindTool   TranscriptKind = "tool"
	KindFail   TranscriptKind = "fail"
	KindPass   TranscriptKind = "pass"
	KindSay    TranscriptKind = "say"
	KindCmd    TranscriptKind = "cmd"
	KindRecord TranscriptKind = "record"
	KindCommit TranscriptKind = "commit"
)

type DiffOp string

const (
	DiffKeep   DiffOp = "ctx"
	DiffAdd    DiffOp = "add"
	DiffRemove DiffOp = "del"
)

type DiffLine struct {
	Op   DiffOp
	Text string
}

type Diff struct {
	Lines          []DiffLine
	Added, Removed int
}

type TranscriptEvent struct {
	At          time.Duration
	Kind        TranscriptKind
	Tool        string
	Detail      string
	CallID      string
	Output      string
	OutputLines int
	Diff        Diff
	Done        bool
	ExitCode    int
	Interrupted bool
	Elapsed     time.Duration
}
