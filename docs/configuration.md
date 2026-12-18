# Configuration

Command Centre reads two kinds of config: the daemon's own `config.toml` in the data directory, and a
`.command-centre.toml` in each tracked repo. Repos themselves are not configured: track one from
the page at `/repos`.

## The daemon config

The daemon reads `<data dir>/config.toml`, where the data dir is `CC_DATA_DIR`, else
`$UserConfigDir/command-centre`. A missing file means every default. `data_dir` is not a key: the
file lives in the data dir, so it cannot name it, and the daemon refuses one. `cc/config.toml` is a
sample to copy there; `docs/command-centre.sample.toml` is a read-only variant that spawns nothing.

| Key | Default | What |
|---|---|---|
| `database_url` | `CC_DATABASE_URL`, else the `compose.yaml` server | The Postgres the store runs on. |
| `claude_projects_dir` | `~/.claude/projects` | Where the Claude CLI writes session transcripts, read to weigh actual spend. |
| `max_agents` | 1 | How many agents may run at once. The owner's Settings value, 1 to 12, overrides it. |
| `max_commands` | 1 | How many command steps may run at once. The owner's Settings value, 1 to 6, overrides it. |
| `port` | 7777 | The page's port. It always binds `127.0.0.1`. |
| `agent_command` | the `claude` argv below | The argv each run spawns. `[]` disables spawning. |
| `max_turns` | no cap | Appended to `agent_command` as `--max-turns`. |
| `spend_limit_5h` | 0 (off) | A five-hour usage percentage, 0 to 100, above which no new agent spawns. |
| `domain` | `CC_DOMAIN`, else none | The Caddy site name. The daemon answers only this `Host` and loopback, and refuses others with 421. |

### Environment variables

| Variable | What |
|---|---|
| `CC_DATA_DIR` | The data directory, which holds `config.toml`, state and repo checkouts. |
| `CC_DATABASE_URL` | Fallback for `database_url`. |
| `CC_AGENT_COMMAND` | A JSON array that replaces `agent_command` wholesale, for a machine-local wrapper. |
| `CC_DOMAIN` | Fallback for `domain`; the `Caddyfile` reads it too. |

```sh
CC_AGENT_COMMAND='["caffeinate","-i","claude","-p","{prompt}","--permission-mode","auto","--append-system-prompt-file","{system_prompt}","--model","{model}"]' ccx serve
```

Under launchd (`ccx service install`), set it in the LaunchAgent's environment instead.

### `agent_command`

The default:

```toml
agent_command = [
  "claude", "-p", "{prompt}",
  "--output-format", "stream-json", "--verbose",
  "--settings", "{settings}",
  "--append-system-prompt-file", "{system_prompt}",
  "--permission-mode", "auto",
  "--model", "{model}",
  "--effort", "{effort}",
  "{session}",
]
```

A non-empty argv must contain `--permission-mode`, `{system_prompt}` and `{model}`, or startup
refuses it. The runner substitutes these placeholders into every element:

| Placeholder | Becomes |
|---|---|
| `{prompt}` | The composed prompt, as text. |
| `{prompt_file}` | A path to the same prompt. |
| `{worktree}` | The ticket's worktree path. |
| `{settings}` | The app-owned deny settings file. |
| `{system_prompt}` | The system prompt file. Dropped, with the flag before it, when there is none. |
| `{model}` | The ticket's model: `claude-sonnet-5-5` unless the ticket picks `opus`, `sonnet` or `haiku`. |
| `{effort}` | The ticket's effort. Dropped, with the flag before it, when the ticket sets none. |
| `{session}` | A whole element: `--session-id <id>`, `--resume <id>`, or nothing. |

Give Claude Code `{prompt}`, not `{prompt_file}`. It expands a slash command only when the prompt
arrives as argv text, so a path is read as inert text and `/implement` never fires.

### Where state lives

```text
state/command-centre.lock         flock, one instance per data dir
state/runs/<id>.jsonl             one per run: agent stdout and stderr
state/runs/<id>.prompt            the prompt that run was given
state/settings/agent.json         the deny settings passed to every spawn
state/settings/system-prompt.md   the system prompt passed to every spawn
repos/<owner>/<name>/             a repo's checkout, with the worktrees tp cuts beside it
```

Startup clones a tracked repo's checkout when it is absent, and refuses to start when the directory
holds a different repository. The app never resets, pulls or checks out a checkout: it fetches,
reads remote-tracking refs, and leaves the work to the worktrees.

## Per-repo `.command-centre.toml`

Read from the repo's `origin/main` on every tick, never from a branch. A missing file means
defaults. A malformed file, or one with an unknown key, skips that repo for the tick and shows the
error with its line. The file's own path is always denied to agent pushes.

| Key | Default | What |
|---|---|---|
| `tracker` | `"github"` | Where features and tickets come from. GitHub issues are the only tracker. |
| `stacking` | `false` | When a ticket's one same-repo blocker has an open PR, branch from that PR's branch instead of `main`. |
| `raise` | `"auto"` | `"manual"` holds a finished ticket's first push: it reads `awaiting PR` and the loop opens no PR until you raise it. Later pushes are unchanged. Any other value skips the repo. |
| `deny` | none | Path patterns added to the push policy's default refusals. A pattern is an exact path, `dir/**`, `**/name` or a name prefix ending in `*`; any other shape is a parse error. Every commit on the branch is checked, so a file added then deleted is still refused. |
| `checks` | none | The predicate over CI checks that makes a PR green. |
| `mergify_sha` | none | The `sha256` of `.mergify.yml` that `checks` was written against. On a mismatch, rows hold at `checking` rather than claim green. |
| `compat_check` | none | The check reporting whether a consumer still builds against its producer. Holds a cross-repo consumer's PR in draft until it passes. |
| `verify_command` | none | An argv run after a clean merge-forward or restack, before the row counts as sound. No shell: chain steps with `["sh", "-c", "..."]`. |

A repo with neither `checks` nor `mergify_sha` stops at `checking` and never derives a verdict.

`checks` composes `success`, `skipped`, `absent_ok` and `author` leaves with `all_of`, `any_of`
and `not`. This repo's own file:

```toml
stacking = true
deny     = ["go.mod", "go.sum"]

[[checks.all_of]]
success = "test"
[[checks.all_of]]
success = "lint"
[[checks.all_of]]
success = "build (ubuntu-latest)"
```
