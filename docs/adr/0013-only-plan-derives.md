# 13. Only reconcile/derive derives

**Date:** 2026-10-06 · **Status:** accepted

## Context

The board, the launch preview and the loop all need a ticket's state. If each composes it from the
store and the observation, a caller can reach a different answer than the board.

## Decision

Only `reconcile/derive` derives ticket state; each service derives its own facts in a pure `derive/`
([ADR 30](0030-services-around-a-reconcile-core.md)). `Rules.Derive(Input)` returns a `Snapshot` holding every ticket's
unlock, state, reason, run fact, conflicted base and draft reason, and `Snapshot.Offers` answers
whether a row's state offers a verb.

- The reconcile facade returns `derive.Input` (`Load`). There is one adapter, with no store
  interface and no fake.
- `derive` owns `Observation`, the fact types a derivation reads and the value sets they carry, such
  as `RepoPhase`. The store converts its columns to them at the boundary, through `Parse…`.
- `derive` imports only `delivery`, `workflow` and the stdlib-only leaves `spend`, `verdict` and
  `kernel`, enforced by depguard. A fact that may be absent is an `option.Option[T]`, never a `*T`.
- Only the loop derives, through `reconcile.Frame`: one load of the store, the held-intent split and
  one `Derive` under the daemon's limits, returned as a `Frame{Input, Snapshot}`. The loop publishes
  each Frame it builds, and the web, the rail and the verb check read the published Frame from memory.
  The board therefore shows exactly the state and launch plan the loop acts on, with the same
  `max_agents`, spend limit and held intents. Before the first publish, frame-backed views answer 503
  "cc is starting". External reads such as pushable repository listings and settled log metrics may
  be cached; neither cache holds its mutex during I/O.
- A view formats facts and does arithmetic on them, such as spend divided by merges for "per merge".
  It never decides which ticket or wave is current, or whether a ticket is done: the wave a feature
  is in is `derive.CurrentWave`.
- `POST /verb` reads the published snapshot and answers 409 with the row's state when it does not
  offer the verb. The loop checks again when it handles the intent, so an answer from a slightly old
  Frame is safe.
- The gates are tested through `Derive` as table tests, not layered under it.

## Consequences

A new rule is a change in `reconcile/derive` and nowhere else. A handler that wants a ticket's state asks the
published Frame; one that composes it from store reads, or calls `Derive` itself, is a bug. A page
reflects the loop's last pass, up to one tick behind the store.
