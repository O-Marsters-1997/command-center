# 16. Built assets are generated, not committed

**Date:** 2026-10-11 · **Status:** accepted

## Context

Everything in `apps/web/dist` and its copy in `cmd/cc/dist` is derived: the stylesheet from the
components plus `packages/ui/app.css`, the scripts from `apps/web/src`. A committed copy is a second source of truth that conflicts
in every stacked PR and drifts with the toolchain: the same source builds differently under a
different bun or `solid-js` resolution.

Logic that runs on every page (the keyboard dispatcher's platform detection, chord timing and field
guards) belongs inside Biome, `tsc` and `bun test`, not in hand-written JavaScript.

## Decision

- Client code is strict TypeScript in `apps/web/src`, with pure logic separate from the DOM listener
  and unit-tested. The keyboard dispatcher is `apps/web/src/keys.ts`, mounted once at the Solid app
  root (`apps/web/src/app.tsx`).
- Vite builds the scripts and their shared chunk, and Tailwind builds `app.css`, all into
  `apps/web/dist` with hash-free names. `just assets` copies that directory to `cmd/cc/dist`, and git
  ignores everything in either except `.gitkeep`.
- `cmd/cc` embeds `cmd/cc/dist` and hands the server an `fs.FS`, so `apps/server` never embeds
  assets and Go never depends on Node.
- `just build`, `just run` and `just demo` depend on `assets`. Go tests that read a built file skip
  when it is absent, so `test`, `e2e` and `lint` stay Go-only.
- CI's `assets` job builds the directory, so a type error or a broken Tailwind scan fails CI.
- `data-key` is the only contract between components and the dispatcher: a component renders it,
  from a view-model value, on the control the key activates (one binding per element, `mod+` for
  the platform modifier, a space for a chord). The help sheet (`?`) renders `view.Keymap` from
  `/api/keymap`, so verb keys and help text stay single-sourced in Go.

## Consequences

A binary built with plain `go build` and no `just assets` embeds an empty `cmd/cc/dist`: it renders
unstyled and has no app. Release builds run `just assets` first.
`apps/web/src` edits touch no committed build output. Single-character shortcuts still owe
WCAG 2.1.4 a way to switch them off.
