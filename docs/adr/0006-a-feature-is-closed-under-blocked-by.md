# 6. A feature is a ticket DAG closed under `blocked_by`, imported per repo

**Date:** 2026-09-20 · **Status:** accepted

## Context

A ticket blocked from outside its own feature has a blocker the derivation cannot see, so it parks
with nothing to clear it, and "launch this feature" has no closed answer.

The launch can open on a feature with no rows in `tickets`, yet it needs them to compute anything.
Only the loop writes reconciled state ([ADR 8](0008-the-loop-owns-reconciled-state.md)). A feature may
also span repos, and the same tracker label can appear in more than one of them.

## Decision

- **A feature contains every unmerged blocker of its tickets.** A merged blocker is exempt. An import
  that would break closure fails its whole transaction, naming the ticket and the outside blocker in
  an `import_refused` event and banner. Hand-edited `blocked_by` passes the same check. Enforcing at
  launch was rejected, because it yields a feature that looks fine and cannot launch.
- **Import is an intent per repo.** It carries the repo it imports from; the loop reads only that
  repo's tracker and withdraws only that repo's tickets the tracker no longer returns. An empty repo
  means every ready repo, for `ccx import <feature>` and the launch dialog's feature import. The
  closure check runs over the whole feature after each import, so a blocker in a repo not yet
  imported refuses the import until that repo is imported too.
- **Opening the launch dialog queues an import intent and nudges the loop.** The dialog shows a
  pending state, then the candidates or the refusal. Reading the tracker directly from the handler was
  rejected because it adds a second DAG derivation.
- A planner's output is checked by the same rules as an import
  ([ADR 3](0003-a-workflow-is-an-optional-planner-plus-a-factory.md)).

## Consequences

A chain split across features is illegal and the downstream import fails whole. The fix is in the
tracker, with no override. A cross-repo chain inside one feature stays legal. Cancelling the dialog
leaves the feature imported. An import costs one `gh issue list` plus one dependency call per issue,
serially. The nudge channel is buffered to one and a full buffer drops the nudge, since the running
tick picks up the intent anyway.
