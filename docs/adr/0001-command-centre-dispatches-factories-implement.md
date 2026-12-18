# 1. Command Centre dispatches, factories implement

**Date:** 2026-12-15 · **Status:** accepted

## Context

A software factory turns a unit of work into a change: it plans the change, writes it, checks it and
reviews it. Factories differ by team, repo and taste, and the tooling inside them changes every few
months. What stays the same is the work around them: which ticket can start, what it waits on, when
its blockers have merged, how its branch reaches a pull request and when a human has to step in.

Command Centre is that surrounding work. It is the control plane and orchestration layer for
factories, and it is not itself a factory.

## Decision

**Command Centre has firm opinions about dispatch and none about implementation.** It orders tickets
over their `blocked_by` graph, launches each one in a worktree as its blockers merge, delivers each
one as a pull request and shows the owner where they are needed. How a ticket gets implemented is
the factory's business ([ADR 2](0002-a-factory-is-a-step-list-fixed-at-launch.md)). A human always
merges, and Command Centre never does.

### The ticket lifecycle

Dispatch owns the lifecycle. The factory is one opaque state inside it, Building.

```
Blocked → Ready → Building ⟲ → Built ─┬─ auto repo ───→ In review → Settled
                     │                 └─ manual repo → Awaiting raise ─┘
                     └→ Parked ⇄ (re-run, message)
          In review → Building   (feedback: red CI, review comments, a conflict)
```

Dispatch owns every arrow and the factory owns what happens inside Building. Other ADRs each own one
arrow: Ready to Building is the launch ([ADR 11](0011-launches-fill-slots-oldest-first.md)), Built to
In review is delivery ([ADR 13](0013-command-centre-owns-delivery.md)), the manual branch is raise
([ADR 15](0015-a-pr-opens-on-raise-in-a-manual-repo.md)) and the arrow into Settled is settling
([ADR 16](0016-a-merged-ticket-settles.md)).

Derive keeps finer states, such as Verifying, Awaiting input or CI failed, and each one refines
exactly one lifecycle state, mapped in derive's state table beside its glyph. Views and `ccx` show
the lifecycle state, with the finer state as its reason.

### The factory interface

```
Next(history, input?) → Run(step) | Done(title, body) | Park(reason)
```

- `history` is the ticket's step runs with the raw evidence Command Centre recorded: exit code,
  commits and handoff text. Command Centre records evidence and never interprets it.
- `input` is none, an owner message, review comments, a red CI log or a conflict. Dispatch decides
  when to call with input, and the factory decides what to do with it. A message to a live step
  cancels the run first ([ADR 18](0018-a-conversation-continues-by-resume.md)).
- `Run(step)` is a command step or an agent step, with its harness, model, tools, prompt and whether
  it resumes a session.
- `Done(title, body)` hands the ticket to delivery and moves it to Built. The title and body come
  from the step the factory declares as its pull request step. A factory with none, or an empty
  body, gets delivery's default ([ADR 13](0013-command-centre-owns-delivery.md)).
- `Park(reason)` shows the ticket under attention, with the re-run and message verbs.

Rules that hold for every factory:

- `Next` is pure and deterministic over its arguments, so derive calls it each tick and no current
  step is stored ([ADR 10](0010-only-derive-derives.md)).
- The factory decides whether a step passed, command and verify steps included. Command Centre
  never reruns CI, composes a fix or resolve prompt, or picks the step that takes a message.
- Command Centre guarantees the factory one worktree per ticket on its base branch, at most one live
  step per ticket, runs that survive a restart, and handoffs passed forward.
- A factory never pushes, opens a pull request or calls the forge. That is delivery.
- Feedback after a pull request opens re-enters the factory as input to `Next`.

### What Command Centre is not

A feature belongs in Command Centre when it changes how work is ordered, launched, delivered,
observed or unblocked. It belongs in a factory when it changes how one ticket is implemented, checked
or reviewed, and in a skill or the harness when it changes how an agent writes code. Command Centre
is not a tracker, a CI system, a code review tool or an agent harness, and it reads each of those
instead of replacing them.

## Consequences

A new way of implementing work is a new factory and leaves dispatch unchanged. Every arrow of the
lifecycle has one owning ADR, so a change to dispatch names the arrow it moves. A factory can be
command-only. Rules about fix rounds, parking and which step takes a message live in the factory,
never in dispatch.
