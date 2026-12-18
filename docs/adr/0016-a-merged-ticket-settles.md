# 16. A merged ticket settles

**Date:** 2026-11-20 · **Status:** accepted

## Context

A merged ticket has nothing left to decide, yet it held its worktree, its branch and a place on the
rail until someone pressed a verb. Removing a worktree must never lose work, and after a squash merge
GitHub deletes the branch and a fetch prunes it, so treepad's own check cannot tell a squashed branch
from one that was never pushed. Once removed, a ticket also has to stay findable: finished work should
be one disclosure away on every live view.

## Decision

**Settling is the arrow into Settled** ([ADR 1](0001-command-centre-dispatches-factories-implement.md)).
The loop queues it on its own for every finished ticket, and the operator can press it too.

- **The loop queues a settle for a merged, closed or withdrawn ticket** with a worktree present, no
  pending or held intent and no recorded refusal. It goes through the same intent as the verb, so the
  rail shows it coming ([ADR 8](0008-the-loop-owns-reconciled-state.md)). A merged ticket's verbs
  carry no Undo, because the next tick would queue the removal again.
- **Command Centre proves what treepad cannot.** With the branch ref present, treepad checks the
  upstream. With the ref gone and the branch at Command Centre's last pushed tip or at the merged PR's
  head, removal is forced, and that proof is recorded on the `worktree_removed` event. A branch that
  has moved on refuses, naming the unpushed commits. Both paths call treepad with `Force`, which skips
  only the ancestor check, so a dirty worktree still refuses.
- **Teardown runs before the issue closes.** A missing worktree counts as removed. Every refusal is a
  persisted `remove_worktree_refused` event with its reason, and a recorded refusal stops automatic
  settling for that ticket; the operator's verb is the only retry.
- **A settled ticket is a frozen snapshot in `settled_tickets`**: its outcome (merged or closed
  without merging) and the facts the ledger shows, which are the PR number, launch-to-merge time,
  pushes to green, run count and `cost_usd`. The ticket row itself stays for its title, repo and
  feature. The loop writes the snapshot inside the withdraw transaction. Re-import deletes the snapshot and is the only way a settled ticket returns.
- Derive covers live tickets only. Recent snapshots join the Frame for display, and history pages read
  `settled_tickets` directly.

Re-deriving settled tickets from `events` and `runs` was rejected: run files expire, so the answer
would change as history was pruned.

## Consequences

Finished tickets leave the live views a tick or two after the merge or close is observed, and stay
in the app under Done. A snapshot is a copy, so a fact recorded wrongly at settling stays wrong until re-import.
A repo whose `.treepad.toml` configures an interactive hook cannot be cut or removed by Command Centre.
