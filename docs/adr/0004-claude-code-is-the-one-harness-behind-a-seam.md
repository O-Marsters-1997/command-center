# 4. Claude Code is the one harness, behind a seam

**Date:** 2026-12-15 · **Status:** accepted

## Context

Every agent step runs through the `claude` CLI, on the owner's subscription. Resume
([ADR 18](0018-a-conversation-continues-by-resume.md)) and spend
([ADR 19](0019-spend-is-a-share-of-the-subscription-windows.md)) rely on what it offers: session
ids, resumable transcripts and per-request rate-limit events.

Checked on 2026-10-18: the Agent SDK and `claude -p` draw on the subscription windows. The Go
Messages API client bills a separate, capped credit pool and has no file, shell or subagent tools. If
`claude -p` ever leaves subscription billing, or another harness such as Codex becomes the better
fit, the cost of switching should be one adapter.

## Decision

- **Claude Code is the only harness.** An agent step spawns through the configured `agent_command`,
  a JSON argv that must name `--permission-mode`, `{system_prompt}` and `{model}`.
- **The harness sits behind one interface.** It spawns a step with a model, tools and prompt,
  resumes a session, reports liveness, and yields the run's transcript and usage. Nothing outside
  that interface parses Claude's output or names its flags.
- A configurable model per step comes through the same interface later, as the set of models each
  harness approves. That is not yet decided in detail.

The Go SDK was rejected because it moves spend to a capped credit pool and means rebuilding the
tools, permissions and compaction Claude Code already has. A TypeScript Agent SDK worker was rejected
because it runs the same harness and adds Node to the runtime path.

## Consequences

The runner's invariants hold for any harness: one process per run, stdout is a file, no goroutine per
run, and runs outlive a Command Centre restart. A second harness that cannot resume or report usage
needs its own decision about follow-ups and spend before it is added.
