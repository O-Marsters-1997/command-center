# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users

One developer, the owner. For their own work they start from a spec, a PRD, and break it into
tickets. At their employer, colleagues still write tickets by hand, so Command Centre takes either.
Mostly they work at a desk. They also check in from a phone to see what is running and to unblock
agents: answer a question, re-run, or arm a launch for when its blockers merge. Some tickets on the
board belong to other humans; the "yours" split exists for that, not for a team.

## Product Purpose

Command Centre is the control plane and orchestration layer for software factories. It takes a
feature's tickets as a dependency graph, dispatches each one in order to a factory, delivers what the
factory built as a pull request, and shows the owner where they are needed. A factory is the SDLC for
one ticket, written in code as a list of steps. Command Centre has firm opinions about dispatch and
none about implementation, so the owner can keep several factories and choose between them by repo,
project or feature. Success is the owner keeping several features moving across projects at once
without losing track of which one needs them.

## Positioning

Talk of "software factories" is about how one piece of work gets built. Command Centre sits above
them. Other parallel-agent tools treat sessions as independent chats; Command Centre knows the
dependency stack. It can say which ticket unlocks which, launch tickets the moment their blockers
merge, and show a whole feature's wave progress across repos, whichever factory builds each ticket.

## Scope

A feature belongs in Command Centre when it changes how work is ordered, launched, delivered,
observed or unblocked. A feature that changes how one ticket is implemented, checked or reviewed
belongs in a factory, and one that changes how an agent writes code belongs in a skill or the
harness. Command Centre is not a tracker, a CI system, a code review tool or an agent harness. It
reads each of them. It never merges: a human always does. See
`docs/adr/0001-command-centre-dispatches-factories-implement.md`.

## Operating Context

- On a heavy day: 2–3 projects, 2–4 features running, under 10 live agents.
- Each ticket runs in its own git worktree. Command Centre opens draft PRs and reads required
  checks. The repos are squash-merge only, so GitHub's PR state is the merge test.
- Every agent step runs through Claude Code today, behind a seam that keeps a second harness cheap.
- Usage is bounded by five-hour and weekly subscription windows, shown as meters. Launching pauses
  when the five-hour limit is spent.
- It is reached at the desk and from a phone over a tailnet through Caddy, with no login. No page
  makes a third-party request.
- The stack is one Go binary, `ccx`, kept alive by launchd, serving one Solid 2 app over JSON view
  models and a pushed event stream. See `AGENTS.md` § Frontend.

## Capabilities and Constraints

- **States.** Derive works out a ticket's lifecycle state each tick. The surface knows each state
  only through one of eight glyph words: blocked, ready, running, pending, checking, attention, done
  and failed. Attention covers review me, needs you and awaiting input. Failed covers every state a
  human must repair, such as failed runs, failing checks, conflicts with main and a gone base.
- **Talking to an agent.** An agent can ask the owner a question mid-run. The ticket then awaits
  input and holds its worktree. The rail card shows the question with Reply. A reply or any
  follow-up goes to the factory, which resumes the right step's session, and the session reads as
  one transcript across turns.
- **Verbs:** launch (now, or armed to launch on unlock), kill, re-run, retry push, cancel,
  refresh, abort, follow-up, raise and settle. Verbs queue intents; the loop is the only writer of
  reconciled state. Everything the UI can do, `ccx` can do.
- **Destinations:** the session view (transcript, raw log, feature stack), the feature graph and
  board, the launch dialog, all tickets, insights (limits, spend per merged ticket), and the
  tracked repos and repo pages. Every page is a client route beside a rail that never remounts.
- **Projects.** A project is a named set of repos that the owner groups on the Repos page
  (ADR 7). It is the third scope axis after feature and repo, chosen from the rail's scope
  menu or with `G 0`–`G 9`. It is not the tracker's `project:` label, which marks a feature.
- **Terminology** follows `CONTEXT.md`.
- **Not built yet**: the planner that turns a spec into tickets and the binding of workflows to a
  repo, project or feature (ADR 3). In `DESIGN.md` as target UI: the composer's model, effort and
  worktree pickers; Undo on every verb; the peek panel; the merged-tickets table on Insights; and
  graph nodes that open their session.

## Evidence on Hand

- The live data is the owner's own tracked repos and tickets. `ccx demo` simulates a fleet for
  screenshots, and `e2e/` drives the binary against a fake `gh`.
- The running app is the reference for what is built. Where it differs from `DESIGN.md`, the
  app wins and `DESIGN.md` is corrected; the "Not built yet" items are specified only by
  `DESIGN.md`.

## UI Direction

The design system in `DESIGN.md` is **Paper**, shared with the Open Design prototype through one
token file and the same component names. A changed page is judged against `DESIGN.md` with an
`/impeccable audit` that finds no P0 or P1 issues.

## Product Principles

1. Attention first: what needs the owner outranks what is merely running.
2. The feature is the unit of launch; the ticket run is the unit of work.
3. Dependencies are shown, never hidden. Blocked work says what it waits on.
4. Every unblocking action works from a phone.
5. Quiet while agents work; loud only on state changes that need a human.
6. Opinionated about dispatch, neutral about implementation.
