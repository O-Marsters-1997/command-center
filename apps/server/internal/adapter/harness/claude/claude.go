package claude

import (
	"bytes"
	"context"
	"fmt"
	"path/filepath"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/harness"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/runner"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/agentlog"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/spend"
)

var DefaultCommand = []string{
	"claude", "-p", "{prompt}",
	"--output-format", "stream-json", "--verbose",
	"--settings", "{settings}",
	"--append-system-prompt-file", "{system_prompt}",
	"--permission-mode", "auto",
	"--strict-mcp-config",
	"--mcp-config", "{mcp_config}",
	"--model", "{model}",
	"--effort", "{effort}",
	"{tools}",
	"{session}",
}

type Harness struct {
	Runner      runner.Runner
	Command     []string
	ProjectsDir string
	Now         func() time.Time
}

var _ harness.Harness = Harness{}

func (h Harness) Spawn(ctx context.Context, spec harness.Spec) (runner.SpawnResult, error) {
	command := h.Command
	if len(command) == 0 {
		command = DefaultCommand
	}
	res, err := h.Runner.Spawn(ctx, runner.SpawnConfig{
		AgentCommand: command, WorktreePath: spec.WorktreePath, SettingsPath: spec.SettingsPath,
		SystemPromptPath: spec.SystemPromptPath, MCPConfigPath: spec.MCPConfigPath, Model: spec.Model,
		Effort: spec.Effort, Tools: spec.Tools, Prompt: spec.Prompt, PromptPath: spec.PromptPath,
		SessionID: spec.Session.ID, Resume: spec.Session.Resume, LogFile: spec.LogFile,
		Env: spec.Env, OnExit: spec.OnExit,
	})
	if err != nil {
		return res, fmt.Errorf("spawn claude: %w", err)
	}
	return res, nil
}

func (h Harness) Liveness(pgid int, wantStart, now time.Time) (bool, error) {
	return h.Runner.Liveness(pgid, wantStart, now)
}

func (h Harness) Cancel(pgid int) error { return h.Runner.Cancel(pgid) }

func (h Harness) Reap(pid int) (int, bool) { return h.Runner.Reap(pid) }

func (h Harness) Resumable(sessionID string) bool {
	if sessionID == "" {
		return false
	}
	matches, err := filepath.Glob(filepath.Join(h.ProjectsDir, "*", sessionID+".jsonl"))
	return err == nil && len(matches) > 0
}

func (h Harness) Outcome(run harness.RunFiles) (harness.Outcome, error) {
	usage, err := agentlog.ParseTranscriptUsage(run.LogPath)
	if err != nil {
		return harness.Outcome{}, fmt.Errorf("read claude outcome: %w", err)
	}
	readings, err := agentlog.ParseReadings(run.LogPath)
	if err != nil {
		return harness.Outcome{}, fmt.Errorf("read claude outcome: %w", err)
	}
	out := harness.Outcome{
		Requests: requests(usage), Asked: option.None[string](), Handoff: option.None[string](),
	}
	for _, r := range readings {
		out.Readings = append(out.Readings, reading(r))
	}
	return out, nil
}

func (h Harness) Transcript(run harness.RunFiles) (harness.Transcript, error) {
	f, err := openLog(run.LogPath)
	if err != nil {
		return harness.Transcript{}, err
	}
	parsed, err := agentlog.Parse(f)
	if closeErr := f.Close(); err == nil && closeErr != nil {
		err = fmt.Errorf("close claude log: %w", closeErr)
	}
	if err != nil {
		return harness.Transcript{}, fmt.Errorf("parse claude transcript: %w", err)
	}
	var t harness.Transcript
	for _, phase := range parsed.Phases {
		if phase.Skill != "" {
			t.Events = append(t.Events, harness.TranscriptEvent{
				At: phase.At, Kind: harness.KindSkill, Tool: phase.Skill, Detail: phase.Note,
			})
		}
		for _, e := range phase.Events {
			t.Events = append(t.Events, event(e))
		}
	}
	return t, nil
}

func (h Harness) LocalRequests(from, to time.Time) ([]spend.Request, error) {
	usage, err := agentlog.LoadRequests(h.ProjectsDir)
	if err != nil {
		return nil, fmt.Errorf("load claude requests: %w", err)
	}
	var out []spend.Request
	for _, r := range requests(usage) {
		if !r.At.Before(from) && r.At.Before(to) {
			out = append(out, r)
		}
	}
	return out, nil
}

func (h Harness) Statusline(payload []byte) ([]spend.Reading, error) {
	readings, err := agentlog.ParseStatusline(bytes.NewReader(payload), h.Now())
	if err != nil {
		return nil, fmt.Errorf("parse claude statusline: %w", err)
	}
	out := make([]spend.Reading, len(readings))
	for i, r := range readings {
		out[i] = reading(r)
	}
	return out, nil
}

func requests(usage []agentlog.RequestUsage) []spend.Request {
	out := make([]spend.Request, len(usage))
	for i, u := range usage {
		out[i] = spend.Request{
			At: u.At, Model: u.Model, Input: u.Input, CacheRead: u.CacheRead, Output: u.Output,
			CacheWrite5m: u.CacheCreate - u.CacheCreate1h, CacheWrite1h: u.CacheCreate1h,
		}
	}
	return out
}

func event(e agentlog.Event) harness.TranscriptEvent {
	d := harness.Diff{Added: e.Diff.Added, Removed: e.Diff.Removed}
	for _, l := range e.Diff.Lines {
		d.Lines = append(d.Lines, harness.DiffLine{Op: harness.DiffOp(l.Op.String()), Text: l.Text})
	}
	return harness.TranscriptEvent{
		At: e.At, Kind: harness.TranscriptKind(e.Kind.String()), Tool: e.Tool, Detail: e.Detail,
		CallID: e.CallID, Output: e.Output, OutputLines: e.OutputLines, Diff: d, Done: e.Done,
		ExitCode: e.ExitCode, Interrupted: e.Interrupted, Elapsed: e.Elapsed,
	}
}
