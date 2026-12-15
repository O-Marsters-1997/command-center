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

**Factories are YAML, applied into revisioned tables.** A factory is a YAML document whose prompts
are Markdown files referenced by path. The user keeps the source and its history wherever they like:
their own repo with its own CI, a dotfiles repo, or no file at all when a builder writes it.
`ccx workflow apply` validates the document and its prompts against `ccx schema workflow` and stores
the rules and steps as rows in Postgres under a new revision, and only when the content hash
changed. `ccx workflow preview` stores nothing: it renders the validated result in the browser beside
a diff against the current revision. The built-in factories ship as YAML embedded in the binary and
are applied at startup. Rejected: reading a config repo directly, because it forces every user to
keep one; object storage, because a workflow is kilobytes that a launch must pin in one transaction;
and content-addressed bundles with drafts and a publish step, because they are more machinery than
pinning needs when history already lives in the user's git.

**A launch fixes its factory, and nothing re-resolves it.** A launch runs one workflow and pins its
revision ([ADR 11](0011-launches-fill-slots-oldest-first.md)). The launch modal shows it, as it shows
model and effort. Every run records the revision it ran under, and a pass's later steps, follow-ups,
feedback rounds and resumes use the revision of the pass's first run, so a new revision or a
rebinding affects only later launches. Re-run starts a pass on the current revision, because it is a
new authorisation. Every authorisation binds something: the launch binds its prompt hash and its
revision, and a raise binds its SHA. A revision's row is kept for good, so a trace can always name
it ([ADR 17](0017-history-is-kept-only-where-something-reads-it.md)).

## Consequences

Each extra step costs about one startup and buys a context that does not carry the steps before it.
One feature can hold two factories when its tickets live in repos bound differently, as two
launches. Changing a factory's prompt, steps or handoff shape makes a new revision, so runs always
say which factory they ran under, and Insights can compare revisions step by step. Spend is captured per run, and so per step
([ADR 19](0019-spend-is-a-share-of-the-subscription-windows.md)). A visual builder later writes
through the same apply path.
