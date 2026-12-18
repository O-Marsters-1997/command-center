# 17. History is kept only where something reads it

**Date:** 2026-10-13 · **Status:** accepted

## Context

`events`, `intents`, `pushes`, `runs`, the utilization tables and the memory samples are
append-only. Some of that history
is load-bearing: a ticket's spend and Insights join every run to its ticket's merge with no date bound
([ADR 19](0019-spend-is-a-share-of-the-subscription-windows.md)). The rest is never read again.

## Decision

- Delete consumed `intents` 30 days after `consumed_at`, and `tick_error` events after 30 days.
- Delete `utilization_readings` after 90 days, and `utilization_intervals` once `end_at` is 14 days
  old, twice the factor fit's trailing window.
- Delete `memory_samples` after 7 days; each sample's `memory_processes` rows go with it by cascade.
- Keep `runs`, `pushes`, `settled_tickets` and every other event kind forever. They are the audit
  trail that spend, Insights and the settled views read
  ([ADR 16](0016-a-merged-ticket-settles.md)). That includes a run's `round` and `verdict` and the
  `step_queued`, `factory_done`, `factory_parked` and `input_received` events, which traces and
  Insights read.
- Delete a run's files under the runs directory (transcript, prompt, handoff, system prompt and
  attachments) 90 days after its ticket settles. The loop claims those tickets by setting
  `settled_tickets.logs_pruned_at`, then deletes the files of each of their runs. The loop's pruning is the
  only thing that deletes run files.
- The loop deletes in batches, each filtering on an indexed column.
- A new append-only table states its retention in the migration that creates it.

## Consequences

`runs` and `events` grow with the work done rather than with time. After 90 days a settled ticket
keeps its snapshot and spend but not its transcript. Widening the fit window means widening interval
retention in the same change.
