# 13. Command Centre owns delivery

**Date:** 2026-12-15 · **Status:** accepted

## Context

Dispatch depends on pull requests existing. Unlock treats an open PR, draft included, as enough for a
ticket's children to start; exhaustion is every ticket having a PR
([ADR 11](0011-launches-fill-slots-oldest-first.md)); restacking follows the parent's PR; and merge is
read from GitHub's PR state. If opening the PR were a step a factory could leave out, the DAG would
stall behind it.

## Decision

**Delivery is the Built to In review arrow, and it sits outside every factory**
([ADR 1](0001-command-centre-dispatches-factories-implement.md)).

- A factory's `Done(title, body)` hands the ticket to delivery. The factory supplies the PR title and
  body. An empty body is legal: delivery then writes the ticket title and the commit list.
- Delivery pushes the branch with its upstream set, opens the PR as a draft and applies the draft gate
  that decides between draft and ready. Every push passes the path policy
  ([ADR 14](0014-protected-paths-push-and-are-shown-loudly.md)), and a manual repo waits for a raise
  ([ADR 15](0015-a-pr-opens-on-raise-in-a-manual-repo.md)).
- Delivery records every push's tip, reads checks and review state, and restacks children when a
  parent moves or merges.
- Feedback after the PR opens, red CI, review comments or a conflict, goes back to the factory as
  input, and the ticket returns to Building.
- **A human merges.** Command Centre never merges, and GitHub's PR state is the only merge test.

## Consequences

Every factory gets pushing, PR hygiene, path policy and restacking for free, and none can bypass them.
A factory never needs forge credentials. A factory that writes no body still produces a reviewable PR.
