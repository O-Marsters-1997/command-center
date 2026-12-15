# 17. History is kept only where something reads it

**Date:** 2026-10-13 · **Status:** accepted

## Context

`events`, `intents`, `pushes`, `runs` and the utilization tables are append-only. Some of that history
is load-bearing: a ticket's spend and Insights join every run to its ticket's merge with no date bound
([ADR 19](0019-spend-is-a-share-of-the-subscription-windows.md)). The rest is never read again.

## Decision

- Delete consumed `intents` 30 days after `consumed_at`, and `tick_error` events after 30 days.
- Delete `utilization_readings` after 90 days, and `utilization_intervals` once `end_at` is 14 days
  old, twice the factor fit's trailing window.
- Keep `runs`, `pushes`, `settled_tickets`, `workflow_revisions`, `plans` and every other event kind
  forever. They are the audit trail that spend, Insights, workflow traces and the settled views read
  ([ADR 16](0016-a-merged-ticket-settles.md)).
- Delete a workflow revision's `workflow_steps` once no launch, run or plan has referenced the
  revision for 90 days. The revision row stays, so a trace can still name it.
- Delete a run's files under the runs directory (transcript, prompt, handoff, system prompt and
  attachments) 90 days after its ticket settles, and mark the run pruned. The loop's pruning is the
  only thing that deletes run files.
- The loop deletes in batches, each filtering on an indexed column.
- A new append-only table states its retention in the migration that creates it.

## Consequences

`runs` and `events` grow with the work done rather than with time. After 90 days a settled ticket
keeps its snapshot and spend but not its transcript. Widening the fit window means widening interval
retention in the same change.
