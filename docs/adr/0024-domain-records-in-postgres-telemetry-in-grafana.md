# 24. Domain records live in Postgres, infrastructure telemetry in Grafana

**Date:** 2026-12-15 · **Status:** accepted

## Context

The owner needs to trace a ticket through its workflow: which step ran, what triggered it, what the
factory judged, why it parked, and whether a change to a workflow helped. They also need to debug the
daemon itself: a slow tick, a hung `gh` call, a harness spawn that failed. The two questions have
different readers, lifetimes and failure tolerance, and one store for both would either bloat
Postgres with spans or make the product depend on an observability stack being up.

## Decision

- **Postgres holds domain records**: facts about the work that pages, `ccx` and Insights read. A run
  records its launch, workflow revision, round, triggering input and the factory's verdict. The loop
  writes an event when it acts on `Next`: a step queued, the factory done or parked, an input
  received ([ADR 1](0001-command-centre-dispatches-factories-implement.md)). They are kept as
  [ADR 17](0017-history-is-kept-only-where-something-reads-it.md) says, and need nothing but the
  daemon and its database.
- **Grafana holds infrastructure telemetry**: spans for ticks, harness spawns, `gh` and git calls
  and HTTP, logs and daemon metrics. It may be sampled or dropped, and nothing in the product reads
  it.
- **They join on shared IDs.** Every ticket-scoped log line and span carries `ticket`, `run_id` and
  `launch_id`. Neither side copies the other.

## Consequences

The session timeline, `ccx trace` and the per-revision Insights work on a laptop with no collector
running. Adding a domain fact is a migration and a reader, and adding telemetry is instrumentation
only. Exporting telemetry is its own piece of work, planned separately.
