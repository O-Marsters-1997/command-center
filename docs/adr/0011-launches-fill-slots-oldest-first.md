# 11. Launches fill slots oldest first and finish when every ticket has a PR

**Date:** 2026-09-13 · **Status:** accepted

## Context

A launch is the owner's consent to run a set of tickets, the slice. Running several launches needs a
notion of a launch having nothing left to start, and that is a fact about pull requests the tick
already reads. A launch is also where a ticket's factory is chosen
([ADR 2](0002-a-factory-is-a-step-list-fixed-at-launch.md)).

## Decision

- **A launch is the Ready to Building arrow**
  ([ADR 1](0001-command-centre-dispatches-factories-implement.md)). It authorises a slice closed
  under blockers, with its context, model, effort and prompt hash.
- **A launch runs one workflow and pins its revision**
  ([ADR 2](0002-a-factory-is-a-step-list-fixed-at-launch.md)). At confirm each ticket resolves its
  binding: feature, then project, then repo, then the default
  ([ADR 3](0003-a-workflow-is-an-optional-planner-plus-a-factory.md)). A slice whose tickets resolve
  to different workflows confirms as one launch per workflow. The modal shows the workflow and
  revision each ticket will run. `launch_tickets` records which tickets a launch covers.
- **In-flight tickets take slots first, then fresh tickets from the oldest launch not exhausted.**
  A ticket already Building whose factory wants another step holds a worktree and its handoffs, so
  finishing it comes first. Fresh tickets then fill by `launches.id`. `max_agents` caps live steps
  across every launch, and launching pauses when the five-hour spend limit is reached or the owner
  pauses it.
- **A slice is exhausted once every ticket it covers has a pull request**, derived fresh each tick.
  `launches.state` is `active` or `cancelled`: cancelling is a human decision nothing else records, so
  it is stored, and exhaustion is a fact about PRs, so it is derived.
- A launch may be armed: a ticket launches the moment its blockers' PRs open.

## Consequences

Exhausted means the factories are finished, not that anything has merged, because Command Centre
never merges. The next feature starts while the previous one sits in review. A PR closed unmerged at
03:00 reclaims its slots next tick. There is no rearrangeable queue; adding one means storing a
position, because a priority you set is a decision.
