# 2. A factory is a list of steps defined in code, fixed for a ticket at launch

**Date:** 2026-10-18 · **Status:** accepted

## Context

A ticket used to be one `claude -p "/implement <url>"` run. The skill decided its own order, lived
outside this repo and left one log, so nothing could say which part of an implementation was slow or
expensive, or whether a change to the procedure helped. About 80% of a long run's weight was the
agent re-reading its own transcript.

An LLM orchestrator was rejected because it pays for its own growing context on every delegation, and
its step boundaries hold only as well as the model obeys. A step that starts from a fresh context
with a handoff pays one harness startup and drops everything the earlier steps read.

Factories are authored as code and bound to a repo, project or feature
([ADR 3](0003-a-workflow-is-an-optional-planner-plus-a-factory.md)), so a new build or a rebinding
could otherwise change a ticket's factory while it is in flight.

## Decision

**A factory is data: a list of steps plus declarative rules, interpreted by one generic `Next`**
([ADR 1](0001-command-centre-dispatches-factories-implement.md)).

- A step is a command step or an agent step. An agent step names its model, its tools, its prompt
  (embedded from a Markdown file) and whether it writes a handoff. A command step runs a command in
  the worktree, such as the repo's `verify_command`.
- The rules are declarative fields: the step that runs on failure, the maximum number of fix rounds,
  and the step that takes owner messages. The factory owns fix rounds and parking, and evaluates
  each step's outcome from the evidence in `history`.
- A step starts from a fresh context: the ticket plus the handoffs before it. Handoffs are files at
  a path Command Centre names outside the git tree, and a handoff's shape is part of the factory.
- Factories are authored in code in this repo. A factory whose `Next` holds arbitrary logic is ruled
  out, because a stored copy could not carry it.

**A launch fixes each ticket's factory, and nothing re-resolves it.** At launch confirm each ticket
resolves its binding ([ADR 11](0011-launches-fill-slots-oldest-first.md)), and the launch stores the
factory's full definition and hash on the ticket's membership, deduped by hash. The launch modal shows
it, as it shows model and effort. Follow-ups, feedback rounds and resumes use the stored copy, so a
rebinding or a new build affects only later launches. Re-run re-resolves, because it is a new
authorisation. Every authorisation binds a hash: the launch binds its prompt and its factory, and a
raise binds its SHA.

## Consequences

Each extra step costs about one startup and buys a context that does not carry the steps before it.
One feature can hold two factories when its tickets live in repos bound differently. Changing a
factory's prompt, steps or handoff shape changes its hash, so runs always say which factory they ran
under. Spend is captured per run, and so per step
([ADR 19](0019-spend-is-a-share-of-the-subscription-windows.md)).
