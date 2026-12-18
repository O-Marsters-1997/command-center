# 12. Conflicts are resolved once, and one conflicting peer at a time

**Date:** 2026-08-28 · **Status:** accepted

## Context

A restack with `rebase --onto` drops the merge commit a resolution ends with, so without help a branch
stops on the same conflict at every restack, and every child unlocked onto a conflicted blocker
inherits it. Two unrelated `main`-based branches that conflict share no blocker edge, so nothing else
compares them, and the second merge fights the first's conflict by hand.

## Decision

- **Checkouts enable `rerere`** with `autoupdate`, and worktrees share `rr-cache`, so a resolution
  replays at every restack.
- **A launch never cuts from a conflicted base.** Observe records `ConflictsWithBase` from
  `git merge-tree --write-tree` against `origin/main`. Launch, preview and status refuse on it, and
  the ticket reads blocked, naming the base. It stays out of unlock, because refreshing is how the
  conflict gets resolved.
- **One conflicting peer proceeds at a time.** Observe records each ordered pair of open `main`-based
  tips that do not merge cleanly, cached by tip. Derive holds a ticket when an earlier one in branch
  order conflicts with it. The lower ref is never held, a held peer does not hold others, and stacked
  branches are out of scope.
- **A conflict `rerere` cannot replay goes to the factory.** It is input to `Next`
  ([ADR 1](0001-command-centre-dispatches-factories-implement.md)) with the conflicted paths and both
  tips, at most once per `(branchTip, baseTip)` pair. The factory decides how to resolve it. Command
  Centre composes no resolve agent of its own.

## Consequences

Conflicts still stop the line: `rerere` removes the thinking, not the stop. Only one of a conflicting
pair reaches review, so the second is resolved once and not at a surprise merge. A resolution the
factory produces is delivered like any other commit
([ADR 13](0013-command-centre-owns-delivery.md)).
