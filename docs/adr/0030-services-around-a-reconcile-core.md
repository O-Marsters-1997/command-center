# 30. Services around a reconcile core

**Date:** 2026-12-02 · **Status:** accepted

## Context

Business logic, queries and page builders are spread across flat tiers (`plan`, `store`, `loop`,
`web`), so one feature edits all of them and a PR often spans several. Nothing but convention keeps
one feature's SQL away from another's.

## Decision

The repo is `cmd/cc`, `apps/server`, `apps/web`, `packages/ui` and `packages/wire`. `cmd/cc` is the
entrypoint and sees only the exported API of `apps/server`, because Go's `internal` rule hides the
rest. Business logic lives in `apps/server/internal/services/<ctx>`. The rest of
`apps/server/internal` holds the kernel, the adapters and two shells: `loop` runs the tick and `web`
serves `/api`, `/stream` and the app shell. The loop writes reconciled state through service facades, so
[ADR 9](0009-the-loop-owns-reconciled-state.md) still holds.

- **A service owns its tables.** It holds its queries, its pure rules in `derive/` and its routes.
  Its interface is its root package.
- **View-model builders stay in the `web` shell.** The `web/view` structs are the wire, and the
  shared ones (`Row`, `Banner`, `ActivityParams`, `SessionRef`) carry `reconcile` vocabulary, so a
  service cannot import them without breaking `services-no-shells`. A service builds its own page
  only when it needs none of them, as `transcripts` does.
- **Reconcile is one service.** It holds the ticket state machine and everything that writes
  ticket state. Other services read its tables with joins and never write them. Its module is the
  Frame plus its store: `Module` embeds `*store.Store`, so every store method is promoted, and the
  module adds only `Load`, `Frame` and `Absorb`.
- **The kernel never imports a service.** Kernel packages are importable from every layer.
- **Store privacy is enforced by depguard.** Only a service's own `store` imports its generated
  sqlc package ([ADR 4](0004-sql-is-generated-from-the-schema.md)), and no service imports another's
  `store`.
- **One module, one binary, one database.** Migrations stay in one goose directory.
- **`enforceLayerRelationships` stays off.** Go `internal` and the workspace package
  dependencies carry the boundaries, so Moon's layer map would restate them.

Rejected:

- **Nested `internal/<ctx>/internal/store`.** The compiler would enforce privacy, but the doubled
  `internal` is hard to read and depguard already fences `derive`.
- **Multiple Go modules.** `go.mod` and `go.sum` are deny-listed for agent pushes, so every
  dependency change would become human work.
- **Splitting the reconcile core** into delivery, workflow and state services. The tick derives from
  all of them in one frame, and a split would put that frame behind several facades.

## Consequences

Store privacy fails in `just lint`, not `go build`, so an agent learns of a cross-service import
after the compile rather than during it. The depguard file is the boundary map and must stay
readable as services are added.
