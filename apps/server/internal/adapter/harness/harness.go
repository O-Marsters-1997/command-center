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

type Logs interface {
	Metrics(path string) (RunMetrics, error)
	Run(path string) (Run, error)
	Raw(path string) ([]RawLine, error)
	Tail() LineReader
	LastContext(requests []RequestUsage) option.Option[ContextUse]
}

type LineReader interface {
	Read(line []byte) []Event
}

type Kind int

const (
	EventSkill Kind = iota
	EventFile
	EventTool
	EventFail
	EventPass
	EventSay
	EventCmd
	EventRecord
	EventCommit
)

var kindNames = [...]string{"skill", "file", "tool", "fail", "pass", "say", "cmd", "record", "commit"}

func (k Kind) String() string {
	if k < 0 || int(k) >= len(kindNames) {
		return "unknown"
	}
	return kindNames[k]
}

type Event struct {
	At          time.Duration
	Kind        Kind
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

type Phase struct {
	Skill  string
	Note   string
	At     time.Duration
	Events []Event
	Turns  int
	Spend  float64
}

type Result struct {
	Outcome  string
	Duration time.Duration
	Turns    int
	CostUSD  float64
}

type Run struct {
	Phases []Phase
	Result option.Option[Result]
	Lines  int
	Start  time.Time
	End    time.Duration
}

type RawLine struct {
	N       int
	At      time.Time
	Type    string
	Tool    string
	Summary string
	Failed  bool
	JSON    string
}

type RequestUsage struct {
	At                                    time.Time
	Model                                 string
	Input, Output, CacheRead, CacheCreate int64
	CacheCreate1h                         int64
}

type ContextUse struct {
	Used   int64 `json:"used_tokens"`
	Window int64 `json:"window_tokens"`
}

type PhaseTokens struct {
	Skill     string  `json:"skill"`
	Tokens    int64   `json:"tokens"`
	WeightUSD float64 `json:"weight"`
}

type RunMetrics struct {
	Weight     float64                      `json:"-"`
	Requests   []RequestUsage               `json:"-"`
	Wall       option.Option[time.Duration] `json:"wall"`
	Turns      int                          `json:"turns"`
	Input      int64                        `json:"input"`
	CacheWrite int64                        `json:"cache_write"`
	CacheRead  int64                        `json:"cache_read"`
	Output     int64                        `json:"output"`
	Tools      map[string]int               `json:"tools"`
	Skills     []string                     `json:"skills,omitempty"`
	Phases     []PhaseTokens                `json:"phases,omitempty"`
	InFlight   []string                     `json:"in_flight,omitempty"`
}
