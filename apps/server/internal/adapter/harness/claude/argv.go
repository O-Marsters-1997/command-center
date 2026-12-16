package claude

import (
	"strings"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/runner"
)

var RequiredCommandParts = []string{"--permission-mode", "{system_prompt}", "{model}"}

func Argv(cfg runner.SpawnConfig) []string {
	omitWhenEmpty := map[string]string{
		"{system_prompt}": cfg.SystemPromptPath,
		"{effort}":        string(cfg.Effort.UnwrapOr("")),
		"{mcp_config}":    cfg.MCPConfigPath,
	}
	argv := make([]string, 0, len(cfg.AgentCommand))
	for _, a := range cfg.AgentCommand {
		switch a {
		case "{session}":
			argv = append(argv, sessionArgs(cfg)...)
			continue
		case "{tools}":
			if len(cfg.Tools) > 0 {
				argv = append(append(argv, "--tools"), cfg.Tools...)
			}
			continue
		}
		if path, ok := omitWhenEmpty[a]; ok && path == "" {
			if len(argv) > 0 {
				argv = argv[:len(argv)-1]
			}
			continue
		}
		argv = append(argv, substitute(a, cfg))
	}
	return argv
}

func Environ(environ []string) []string {
	out := make([]string, 0, len(environ))
	for _, kv := range environ {
		if strings.HasPrefix(kv, "ANTHROPIC_API_KEY=") {
			continue
		}
		out = append(out, kv)
	}
	return out
}

func sessionArgs(cfg runner.SpawnConfig) []string {
	switch {
	case cfg.SessionID == "":
		return nil
	case cfg.Resume:
		return []string{"--resume", cfg.SessionID}
	default:
		return []string{"--session-id", cfg.SessionID}
	}
}

func substitute(arg string, cfg runner.SpawnConfig) string {
	arg = strings.ReplaceAll(arg, "{worktree}", cfg.WorktreePath)
	arg = strings.ReplaceAll(arg, "{settings}", cfg.SettingsPath)
	arg = strings.ReplaceAll(arg, "{system_prompt}", cfg.SystemPromptPath)
	arg = strings.ReplaceAll(arg, "{mcp_config}", cfg.MCPConfigPath)
	arg = strings.ReplaceAll(arg, "{model}", cfg.Model)
	arg = strings.ReplaceAll(arg, "{effort}", string(cfg.Effort.UnwrapOr("")))
	arg = strings.ReplaceAll(arg, "{prompt_file}", cfg.PromptPath)
	arg = strings.ReplaceAll(arg, "{prompt}", cfg.Prompt)
	return arg
}
