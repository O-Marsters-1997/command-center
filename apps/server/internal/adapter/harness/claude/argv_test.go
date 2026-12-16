package claude_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/harness/claude"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/runner"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
)

func TestArgv(t *testing.T) {
	t.Parallel()
	const session = "4e1c0a52-0000-4000-8000-000000000001"
	const prompt = "/implement sandbox://CC-1\n\n## Ticket\n\nMake it work."

	tests := []struct {
		name      string
		command   []string
		configure func(cfg *runner.SpawnConfig)
		want      []string
	}{
		{
			name:      "substitutes the prompt text",
			command:   []string{"{prompt}"},
			configure: func(cfg *runner.SpawnConfig) { cfg.Prompt = prompt },
			want:      []string{prompt},
		},
		{
			name:      "substitutes the model",
			command:   []string{"{model}"},
			configure: func(cfg *runner.SpawnConfig) { cfg.Model = "claude-haiku-5-5" },
			want:      []string{"claude-haiku-5-5"},
		},
		{
			name:    "substitutes worktree, settings and prompt file",
			command: []string{"{worktree}", "{settings}", "{prompt_file}"},
			configure: func(cfg *runner.SpawnConfig) {
				cfg.WorktreePath, cfg.SettingsPath, cfg.PromptPath = "/wt", "/settings.json", "/p.prompt"
			},
			want: []string{"/wt", "/settings.json", "/p.prompt"},
		},
		{
			name:      "substitutes the effort",
			command:   []string{"before", "--effort", "{effort}", "after"},
			configure: func(cfg *runner.SpawnConfig) { cfg.Effort = option.Some(runner.Effort("high")) },
			want:      []string{"before", "--effort", "high", "after"},
		},
		{
			name:    "drops the effort flag when no effort is chosen",
			command: []string{"before", "--effort", "{effort}", "after"},
			want:    []string{"before", "after"},
		},
		{
			name:      "expands the tools element to --tools and each tool",
			command:   []string{"before", "{tools}", "after"},
			configure: func(cfg *runner.SpawnConfig) { cfg.Tools = []string{"Read", "Bash"} },
			want:      []string{"before", "--tools", "Read", "Bash", "after"},
		},
		{
			name:    "drops the tools element when no tools are chosen",
			command: []string{"before", "{tools}", "after"},
			want:    []string{"before", "after"},
		},
		{
			name:      "substitutes the system prompt path",
			command:   []string{"--append-system-prompt-file", "{system_prompt}"},
			configure: func(cfg *runner.SpawnConfig) { cfg.SystemPromptPath = "/sys.md" },
			want:      []string{"--append-system-prompt-file", "/sys.md"},
		},
		{
			name:    "drops the system prompt flag when the path is empty",
			command: []string{"before", "--append-system-prompt-file", "{system_prompt}", "after"},
			want:    []string{"before", "after"},
		},
		{
			name:      "substitutes the mcp config path",
			command:   []string{"--mcp-config", "{mcp_config}"},
			configure: func(cfg *runner.SpawnConfig) { cfg.MCPConfigPath = "/mcp.json" },
			want:      []string{"--mcp-config", "/mcp.json"},
		},
		{
			name:    "drops the mcp config flag when the path is empty",
			command: []string{"before", "--mcp-config", "{mcp_config}", "after"},
			want:    []string{"before", "after"},
		},
		{
			name:      "expands the session element to --session-id for a new session",
			command:   []string{"before", "{session}", "after"},
			configure: func(cfg *runner.SpawnConfig) { cfg.SessionID = session },
			want:      []string{"before", "--session-id", session, "after"},
		},
		{
			name:    "expands the session element to --resume for a resumed session",
			command: []string{"before", "{session}", "after"},
			configure: func(cfg *runner.SpawnConfig) {
				cfg.SessionID = session
				cfg.Resume = true
			},
			want: []string{"before", "--resume", session, "after"},
		},
		{
			name:    "drops the session element when there is no session",
			command: []string{"before", "{session}", "after"},
			want:    []string{"before", "after"},
		},
		{
			name:    "a command step with no placeholders passes through",
			command: []string{"false"},
			want:    []string{"false"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			cfg := runner.SpawnConfig{AgentCommand: tt.command}
			if tt.configure != nil {
				tt.configure(&cfg)
			}
			if diff := cmp.Diff(tt.want, claude.Argv(cfg)); diff != "" {
				t.Errorf("Argv(%q) (-want +got):\n%s", tt.command, diff)
			}
		})
	}
}

func TestEnviron(t *testing.T) {
	t.Parallel()
	got := claude.Environ([]string{"PATH=/bin", "ANTHROPIC_API_KEY=secret", "HOME=/h"})
	if diff := cmp.Diff([]string{"PATH=/bin", "HOME=/h"}, got); diff != "" {
		t.Errorf("Environ() (-want +got):\n%s", diff)
	}
}
