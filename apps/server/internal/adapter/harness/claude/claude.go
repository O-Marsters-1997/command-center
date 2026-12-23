package claude

import (
	"bytes"
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/harness"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/harness/claude/agentlog"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/runner"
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
	alive, err := h.Runner.Liveness(pgid, wantStart, now)
	if err != nil {
		return false, fmt.Errorf("check claude liveness: %w", err)
	}
	return alive, nil
}

func (h Harness) Cancel(pgid int) error {
	if err := h.Runner.Cancel(pgid); err != nil {
		return fmt.Errorf("cancel claude: %w", err)
	}
	return nil
}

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
	last, err := agentlog.ParseLastMessage(run.LogPath)
	if err != nil {
		return harness.Outcome{}, fmt.Errorf("read claude outcome: %w", err)
	}
	out := harness.Outcome{Requests: requests(usage), Asked: option.None[string]()}
	out.Handoff, out.Verdict = splitVerdict(last)
	out.Readings = readings
	return out, nil
}

func splitVerdict(last option.Option[string]) (handoff, verdict option.Option[string]) {
	body := strings.TrimSpace(last.UnwrapOr(""))
	cut := strings.LastIndexByte(body, '\n')
	name, ok := strings.CutPrefix(strings.TrimSpace(body[cut+1:]), "VERDICT:")
	if name = strings.TrimSpace(name); !ok || name == "" {
		return last, option.None[string]()
	}
	handoff = option.None[string]()
	if rest := strings.TrimSpace(body[:max(cut, 0)]); rest != "" {
		handoff = option.Some(rest)
	}
	return handoff, option.Some(name)
}

func (h Harness) LocalRequests(from, to time.Time) ([]spend.Request, error) {
	usage, err := agentlog.LoadRequests(h.ProjectsDir, from)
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
	return readings, nil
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
