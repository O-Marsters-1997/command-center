# 21. Services around a reconcile core, with generated code

**Date:** 2026-12-02 · **Status:** accepted

## Context

Business logic, queries and page builders spread across flat tiers meant one feature edited all of
them, and nothing but convention kept one feature's SQL away from another's. Hand-written SQL is
checked against the schema only when a tick runs it. A committed build of the web app is a second
source of truth that conflicts in every stacked PR and drifts with the toolchain.

## Decision

The repo is `cmd/ccx`, `apps/server`, `apps/web`, `packages/ui` and `packages/wire`. `cmd/ccx` is the
entrypoint and sees only the exported API of `apps/server`.

- **A service owns its tables.** Business logic lives in `apps/server/internal/services/<ctx>`, with
  its queries, its pure rules in `derive/` and its routes. Its interface is its root package. The rest
  of `internal/` is the kernel, the adapters and two shells: `loop` runs the tick and `web` serves
  `/api`, `/stream` and the app shell.
- **Reconcile is one service.** It holds the ticket lifecycle and everything that writes ticket state.
  Other services read its tables with joins and never write them. Splitting it was rejected, because
  the tick derives from all of it in one Frame.
- **View-model builders stay in the `web` shell**, because the shared view types carry reconcile
  vocabulary.
- **The kernel never imports a service.** Vocabulary that more than one service speaks, such as
  `kernel/workflow` and `kernel/delivery`, lives in the kernel, not in the service that wrote it
  first. Store privacy is enforced by depguard: only a service's own
  `store` imports its generated sqlc package, and no service imports another's `store`.
- **One module, one binary, one database**, with migrations in one goose directory. Multiple Go
  modules were rejected because `go.mod` is denied to agent pushes.
- **Generated code is committed and checked.** sqlc generates each service's queries from the shared
  migrations (`just sqlc`), and `just wire` generates `packages/wire` from the `web/view` structs. CI
  fails when either is stale. Neither is hand-edited.
- **Built assets are generated and never committed.** Vite builds `apps/web/dist`, `just assets`
  copies it to `cmd/ccx/dist`, and `cmd/ccx` embeds it. Go never depends on Node: Go tests that read a
  built file skip when it is absent, and `just build` and `just run` depend on `assets`.

## Consequences

A bad column fails `go build`, not a tick. Store privacy fails in `just lint`, not the compiler, and
the depguard file is the boundary map. A binary built with plain `go build` embeds an empty `dist` and
has no app.
