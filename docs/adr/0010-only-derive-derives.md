# 10. Only derive derives

**Date:** 2026-10-06 · **Status:** accepted

## Context

The board, the launch preview, the CLI and the loop all need a ticket's state. If each composes it
from the store and the observation, a caller can reach a different answer from the one the loop acts
on.

## Decision

Only `reconcile/derive` derives ticket state; each service derives its own facts in a pure `derive/`
([ADR 21](0021-services-around-a-reconcile-core.md)). `Rules.Derive(Input)` returns a `Snapshot`
holding every ticket's lifecycle state, reason, attention, offered verbs, the next factory outcome and
the tick's launch, push and draft decisions.

- `derive` calls each ticket's factory `Next` with its history and pending input
  ([ADR 1](0001-command-centre-dispatches-factories-implement.md)). No current step is stored.
- `derive` owns `Observation` and the fact types it reads. The store converts its columns to them at
  the boundary. A fact that may be absent is an `option.Option[T]`, never a `*T`.
- `derive` imports only `delivery`, `workflow` and the stdlib-only leaves `spend`, `verdict` and
  `kernel`, enforced by depguard.
- Only the loop derives, through `reconcile.Frame`: one load, the held-intent split and one `Derive`
  under the daemon's limits. The loop publishes each Frame, and the web, the CLI and the verb check
  read the published Frame from memory, so every client shows exactly what the loop acts on. Before
  the first publish, frame-backed views answer 503.
- **Every client formats what it is given.** A view model formats facts and does arithmetic on them,
  such as spend divided by merges. It never decides which ticket or wave is current or whether a
  ticket is done. TypeScript that recomputes a derived value is a bug.
- A verb against a row whose state does not offer it is refused with the row's state. The loop checks
  again when it handles the intent, so an answer from a slightly old Frame is safe.
- The gates are tested through `Derive` as table tests.

## Consequences

A new rule is a change in `reconcile/derive` and nowhere else. A handler that composes state from
store reads, or calls `Derive` itself, is a bug. Every view reflects the loop's last pass, up to one
tick behind the store.
