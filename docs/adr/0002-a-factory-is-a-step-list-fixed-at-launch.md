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
([ADR 3](0003-factories-and-planners-are-applied-apart.md)), so an apply or a rebinding
could otherwise change a ticket's factory while it is in flight.

## Decision

**A factory is data: a list of steps plus declarative rules, interpreted by one generic `Next`**
([ADR 1](0001-command-centre-dispatches-factories-implement.md)).

- A step is a command step or an agent step. An agent step names its model, its tools and its prompt.
  A command step runs a command in the worktree, such as the repo's `verify_command`. A command step
  whose command is unset records a skipped run with exit 0, so the step list never changes with repo
  settings.
- Each step lists the verdicts it can end with and where each one leads: another step, Done or Park.
  `Next` is the only reader of routes; the loop passes it facts. An agent reports its verdict as the
  last line of its last message, `VERDICT: <name>`, and dispatch adds that instruction and the step's
  names to its prompt. The Claude adapter parses the line and leaves it out of the handoff. A
  command's verdict is `passed` or `failed` from its exit code, and a skipped command follows its
  `passed` route.
- A missing or unlisted verdict parks the ticket, and so does a verdict marked `commits` when the
  step made no commit.
- A fix round is a route from a judging step to a step that can commit, one that lists a `commits`
  verdict. `maxFixRounds` counts every fix round in the pass, and reaching it parks. `Next` sets the
  cause on each run it asks for.
- A step starts from a fresh context: the ticket plus the handoffs before it. A handoff is the step's
  last message, or the output of a failed command, and its shape is part of the factory.
- A `ccx/v1` revision has no routes. A step passes on a commit, a handoff or exit 0, `onFailure`
  names the step that fixes and `messages` the step that takes owner messages.
- A factory whose `Next` holds arbitrary logic is ruled out, because a stored copy could not carry it.

**Factories are YAML, applied into a registry.** A factory is a YAML document whose prompts are
Markdown files referenced by path. The user keeps the source wherever they like: their own repo with
its own CI, a dotfiles repo, or no file at all when a builder writes it. `ccx apply`
validates a bundle (the YAML plus every prompt it references) against `ccx schema workflow` and stores
it in Postgres, and the new version is live at once. Each apply whose content hash differs from the
current one adds a numbered revision and moves the workflow name to it; an apply with the same hash
changes nothing, and no revision is ever edited. `ccx preview` applies nothing: the daemon
validates the bundle, holds the rendered page in memory behind a random token for 15 minutes, and
prints its URL, where the steps show beside a diff against the current revision. The built-in
factories ship as YAML embedded in the binary and are applied at startup like any other. The
default, `v0`, is a real factory of two steps: an `implement` agent step with its own prompt, then a `check` command step that runs the repo's `verify_command`, or records a skipped run
when none is set. A failing check parks the ticket. Reading a config repo directly and storing
bundles in object storage were rejected: the first forces every user to keep one, and a bundle is
kilobytes that a launch must pin in the same transaction.

**A launch fixes each ticket's factory, and nothing re-resolves it.** At launch confirm each ticket
resolves its binding ([ADR 11](0011-launches-fill-slots-oldest-first.md)) to a workflow's current
revision, and the launch row stores the workflow and that revision. Each run records the revision it
ran under. The launch modal shows the factory, as it shows model and effort. Follow-ups, feedback
rounds and resumes use the pinned revision, so an apply or a rebinding affects only later launches.
Re-run re-resolves, because it is a new authorisation. Every authorisation binds something that
cannot change under it: the launch binds its prompt's hash and an immutable revision, and a raise
binds its SHA.

## Consequences

Each extra step costs about one startup and buys a context that does not carry the steps before it.
One feature can hold two factories when its tickets live in repos bound differently. Changing a
factory's prompt, steps or handoff shape changes its hash and so adds a revision, and runs always say
which revision they ran under. A preview lives only as long as the daemon process, so a restart loses
an open preview link. Spend is captured per run, and so per step
([ADR 19](0019-spend-is-a-share-of-the-subscription-windows.md)). A visual builder later writes
through the same apply path.
