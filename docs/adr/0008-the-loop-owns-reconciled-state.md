# 8. The loop is the only writer of reconciled state

**Date:** 2026-09-20 · **Status:** accepted

## Context

Racing writers, a half-made write showing on a page, and a tick deriving from a table that changes
beneath it are all hazards of state a tick reconciles against GitHub and the worktrees. Projects are
not that state: nothing in them can drift from GitHub or a worktree, and a project changes which
tickets a page shows, never what a ticket is.

## Decision

**The loop is the only writer of reconciled state**: state a tick observes or derives from, or a page
renders as ticket truth, such as `tickets`, `launches`, `runs` and their events. The loop writes
through service facades ([ADR 21](0021-services-around-a-reconcile-core.md)). Verbs, from the UI or
from `ccx`, queue intents for the loop and nudge it.

Projects, workflow bindings and other configuration sit outside. Their handlers write directly,
guarded by the table's own constraints.

## Consequences

A table moves behind an intent the moment a tick step derives from it. Writes to `tickets` or
`launches` outside the loop never qualify. A verb's effect is visible one tick after it is queued,
which is why a verb nudges the loop.
