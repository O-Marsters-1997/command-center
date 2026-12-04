# 32. `apps/web/src` is routes over one api seam

**Date:** 2026-12-04 · **Status:** accepted

## Context

`apps/web/src` is mostly flat, with half-done feature folders and files split by type
(`launch.ts`, `launch-page.tsx`, `launch-styles.ts`). There is no single seam between the client
and the API: ten raw `fetch` calls sit in eight files, there are two `postForm` (`changes-api.ts`,
`forms.ts`), `postUndo` is written twice (`verbs.ts`, `feature/page.tsx`), two sites open an
`EventSource`, and errors are handled three ways. A change to how the client talks to `/api`
touches every page.

## Decision

`src/` is organised by route, with one folder that talks to the server:

```
src/
  main.tsx  app.tsx     mount, <Router root={AppLayout}> and the route table
  api/                  the only place that calls fetch or opens an EventSource
    client.ts           getJson, postForm, error to message, 503 to connection state
    views.ts            useView (reads)
    actions.ts          verb, undo, launch, raise, request, expand (writes)
    stream.ts  stream.worker.ts  log-stream.ts
  routes/<route>/       page.tsx, its parts, its logic, its tests and its styles
  components/layout/    AppLayout, Rail, KeySheet, ActivityTray, Rightbar, TrayPanel
  primitives/           create* and use* reactive helpers
  lib/                  pure, non-reactive utilities
  test/                 shared setup, diagnostics matchers, fixtures
```

- **`api/` is the boundary.** Nothing else calls `fetch` or `new EventSource`. A lint rule in
  `.oxlintrc.json` (`no-restricted-globals` on `fetch` and `EventSource`, off inside `src/api/`)
  will enforce it once a ticket adds it. Error mapping lives once in `client.ts`, so a page never parses a failed response.
  Components import `useView` and the action functions, never a URL.
- **Routes own their files.** A route folder holds everything only that route uses, including
  styles and tests. Code moves out of it only when a second route imports it. Routes do not import
  each other; shared code goes to `components/`, `primitives/` or `lib/`.
- **`components/` is app-level UI built from several routes' concerns**, which today means the
  layout shell. Reusable presentational components belong in `packages/ui`, not here
  ([ADR 29](0029-the-ui-is-one-solid-app-over-a-pushed-stream.md)).
- **`primitives/` versus `lib/` is reactivity.** A file that creates a signal, memo, effect or
  context, or reads the DOM or browser state reactively, is a primitive (`persisted`, `clock`,
  `keys`, `selection`, `connection`). A file that is a pure function of its arguments is `lib/`
  (`elapsed`, `failure`, graph layout, formatting). `lib/` must run under `bun test` with no Solid
  import.
- **Pure helpers format, they never derive.** `lib/` holds layout and display plumbing only. Any
  value `view` could supply stays in `derive`
  ([ADR 13](0013-only-plan-derives.md)).
- **Tests sit beside the code, split by extension.** `*.test.ts` runs under `bun test` and covers
  pure logic. `*.test.tsx` runs under Vitest with the diagnostics matchers and covers components.
  `test/` holds only what several tests share.

Rejected:

- **Grouping by type** (`hooks/`, `utils/`, `pages/`). It scatters one route across the tree, which
  is the flatness this replaces.
- **Per-route `api.ts` files.** They would keep ten call sites and let each route pick its own
  error handling.
- **A client library** (TanStack Query and similar). The pushed stream already supplies
  freshness ([ADR 29](0029-the-ui-is-one-solid-app-over-a-pushed-stream.md)), so a cache layer
  would duplicate it.

## Consequences

The move is a series of mechanical renames, so each lands as its own PR with imports updated and
no behaviour change. Until the last one lands, old flat files and new folders coexist and the lint
rule must exempt the files not yet moved. A route that outgrows its folder is split by the same
rule rather than promoted to `components/`.
