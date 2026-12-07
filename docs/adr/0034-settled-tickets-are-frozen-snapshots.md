# 34. Settled tickets are frozen snapshots

**Date:** 2026-12-07 · **Status:** accepted

## Context

Settling withdrew a ticket (`withdrawn_at`) and every live query then filtered it out, so a merged
ticket vanished from every page except Insights' aggregates. The loop settles every merged, closed or
withdrawn ticket on its own ([ADR 25](0025-merged-work-removes-its-worktree.md)), so in practice
nearly every ticket disappeared a tick or two after it merged, and the operator could not get back
to it. The settled-and-empty-states PRD (`docs/prds/settled-and-empty-states.md`) wants finished work
one disclosure away on every live surface.

## Decision

**A settled ticket is a frozen snapshot in `settled_tickets`.** It holds the ticket's last derived
state, its outcome (merged or closed without merging) and the facts the ledger and the settled page
show.

- **Only the loop writes it**, inside `Withdraw`'s transaction, so the ticket's `withdrawn_at` and
  its snapshot land together or not at all ([ADR 9](0009-the-loop-owns-reconciled-state.md)). The
  loop builds the snapshot from insights' `TicketReport` and the observed pull request.
- **`ImportTickets` deletes the snapshot** when it clears `withdrawn_at`. Re-import is the only way
  a settled ticket comes back.
- **Derive still covers live tickets only** ([ADR 13](0013-only-plan-derives.md)). `ListTickets`
  excludes withdrawn rows, so a tick pays nothing for settled history. The snapshot exists for
  display.
- **Recent snapshots join the Frame**, which changes what it holds
  ([ADR 29](0029-the-ui-is-one-solid-app-over-a-pushed-stream.md)). History pages read
  `settled_tickets` directly, and its aggregates are computed in SQL.
- **The table is kept forever** ([ADR 20](0020-history-is-kept-only-where-something-reads-it.md)).

Re-deriving settled tickets from `events` and `runs` on demand was rejected: those facts are spread
over several tables and a run file's lifetime is bounded, so the answer would change as history was
pruned. Keeping withdrawn tickets in the live queries and filtering them in the view was rejected
because every tick would then load and derive every settled ticket, and nearly all tickets are
settled.

## Consequences

A merged ticket leaves the live views, not the app. The snapshot is a copy: a fact recorded
wrongly at settling stays wrong until the ticket is re-imported. Adding a fact to the ledger means a
migration that backfills it for existing rows.
