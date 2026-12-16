# 2. A factory is a list of steps applied as YAML, fixed for a ticket at launch

**Date:** 2026-12-15 · **Status:** accepted

## Context

A ticket used to be one `claude -p "/implement <url>"` run. The skill decided its own order, lived
outside this repo and left one log, so nothing could say which part of an implementation was slow or
expensive, or whether a change to the procedure helped. About 80% of a long run's weight was the
agent re-reading its own transcript.

An LLM orchestrator was rejected because it pays for its own growing context on every delegation, and
its step boundaries hold only as well as the model obeys. A step that starts from a fresh context
with a handoff pays one harness startup and drops everything the earlier steps read.

Factories change far more often than Command Centre does, and an owner or an agent should be able to
write one, preview it and use it without a release. They are bound to a repo, project or feature
([ADR 3](0003-a-workflow-is-an-optional-planner-plus-a-factory.md)), so a publish or a rebinding
could otherwise change a ticket's factory while it is in flight.

## Decision

**A factory is data: a list of steps plus declarative rules, interpreted by one generic `Next`**
([ADR 1](0001-command-centre-dispatches-factories-implement.md)).

- A step is a command step or an agent step. An agent step names its model, its tools, its prompt and
  whether it writes a handoff. A command step runs a command in the worktree, such as the repo's
  `verify_command`. A command step whose command is unset records a skipped run with exit 0, so the
  step list never changes with repo settings.
- The rules are declarative fields: the step that runs on failure, the maximum number of fix rounds,
  the step that takes owner messages and the step whose output is the pull request. The factory owns
  fix rounds and parking, and evaluates each step's outcome from the evidence in `history`.
- A step starts from a fresh context: the ticket plus the handoffs before it. Handoffs are files at
  a path Command Centre names outside the git tree, and a handoff's shape is part of the factory.
- A factory whose `Next` holds arbitrary logic is ruled out, because a stored copy could not carry it.

**Factories are YAML, applied into a registry.** A factory is a YAML document whose prompts are
Markdown files referenced by path. The user keeps the source wherever they like: their own repo with
its own CI, a dotfiles repo, or no file at all when a builder writes it. `ccx workflow apply`
validates a bundle (the YAML plus every prompt it references) against `ccx schema workflow` and stores
it in Postgres, content-addressed by hash. `ccx workflow preview` stores a draft and renders it in the
browser beside a diff against the published version, and `publish` moves the workflow name's pointer
to it. The built-in factories ship as YAML embedded in the binary and are seeded as published
versions. The default, `v0`, is a real factory of two steps: an `implement` agent step with its own
prompt, then a `check` command step that runs the repo's `verify_command`, or records a skipped run
when none is set. A failing check parks the ticket. Reading a config repo directly and storing
bundles in object storage were rejected: the first forces every user to keep one, and a bundle is
kilobytes that a launch must pin in the same transaction.

**A launch fixes each ticket's factory, and nothing re-resolves it.** At launch confirm each ticket
resolves its binding ([ADR 11](0011-launches-fill-slots-oldest-first.md)) to a published version, and
the ticket's membership stores that bundle's hash. The launch modal shows it, as it shows model and
effort. Follow-ups, feedback rounds and resumes use the pinned bundle, so a publish or a rebinding
affects only later launches. Re-run re-resolves, because it is a new authorisation. Every
authorisation binds a hash: the launch binds its prompt and its factory, and a raise binds its SHA.

## Consequences

Each extra step costs about one startup and buys a context that does not carry the steps before it.
One feature can hold two factories when its tickets live in repos bound differently. Changing a
factory's prompt, steps or handoff shape changes its hash, so runs always say which factory they ran
under. Spend is captured per run, and so per step
([ADR 19](0019-spend-is-a-share-of-the-subscription-windows.md)). A visual builder later writes
through the same apply path.
