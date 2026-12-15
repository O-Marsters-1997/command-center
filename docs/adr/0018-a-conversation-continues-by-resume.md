# 18. A conversation with an agent continues by resume

**Date:** 2026-10-11 · **Status:** accepted

## Context

A follow-up, a steer, a reply to an agent's question and a request for changes each need the agent's
own context back. Checked against `claude` 2.1.296:

- `--session-id <uuid>` names a new session up front, so Command Centre assigns the id.
- `-p --resume <id>` continues the session under the same id, and its stdout carries only new turns.
- SIGTERM mid-tool leaves a resumable session.
- `--input-format stream-json` can inject a message mid-turn, but needs a held pipe per run, which a
  restart would close.

Quoting review comments, with their hunks, into a prompt made a prompt the owner could not read back
and the agent could not tell apart from the owner's words.

## Decision

**Every message to an agent is input to the factory, and continues by resume, never by pipe.**

- Steers, replies, follow-ups and requests for changes reach `Next` as input
  ([ADR 1](0001-command-centre-dispatches-factories-implement.md)). The factory decides which step
  takes the message and whether it resumes a session; a live run is cancelled first.
- A session is the set of runs sharing `runs.session_id`. A new step run gets a fresh id; a resume run
  copies the id it continues. A session is resumable when its transcript still exists under the
  harness's projects directory; otherwise the message starts a fresh run.
- `{session}` in `agent_command` expands to `--session-id <id>`, `--resume <id>` or nothing. The
  harness adapter owns the expansion ([ADR 4](0004-claude-code-is-the-one-harness-behind-a-seam.md)).
- **Review comments travel as a run attachment**, `<runs dir>/<run id>.review-comments.json`, each
  entry holding `tip`, `path`, `line`, `side`, `hunk` and `body`. The prompt names the file and carries
  one standard paragraph asking the agent to address every entry. The owner's note is the message.
  The loop writes the file before it records the prompt.

## Consequences

The runner keeps its invariants, and agents survive a restart. A custom `agent_command` that omits
`{session}` never resumes. Each process ends with its turn, so background subagents stay banned: they
would have no later turn to report to. A follow-up with no comments composes exactly as before.
