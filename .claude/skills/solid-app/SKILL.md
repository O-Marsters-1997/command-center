---
name: solid-app
description: >
  How command-center's Solid 2 app is written: view models as the wire, useView and the pushed
  stream, no derivation in TS (ADR 10), the `packages/ui/src` components and Storybook, the design manifest,
  and the definition of done. TRIGGER — load BEFORE editing anything under web/src/, adding a
  route, component, story or wire type, or touching useView or the stream client. Plain requests
  count: "make the board show X", "add a button", "fix the rail". Load alongside
  frontend-best-practices. SKIP for Go-only work and CSS-only edits outside web/src.
---

# Solid app

Solid mechanics are not written here. Read the installed files before the first edit, because they
match the version in `node_modules`:

- `node_modules/solid-js/CHEATSHEET.md`
- `node_modules/solid-js/skills/solid-2.0/SKILL.md`
- `node_modules/solid-js/skills/reactivity-diagnostics/SKILL.md` when a bracketed code appears
- `node_modules/@solidjs/diagnostics/skills/agent-loops/SKILL.md` to verify a reactive change

This file holds what is specific to this repo. The rest is in AGENTS.md Frontend and
`docs/adr/0022-the-ui-is-one-solid-app-over-a-pushed-stream.md`.

## Rules

1. **View models are the wire.** Go's `internal/web/view` structs are the JSON. `just wire`
   generates `packages/wire/src/*.ts`; never hand-edit it. Change the struct, run `just wire`, commit both.
   An `option.Option[T]` is `T | null`, and a `view` or `plan` string type is a TS union.
2. **Exhaust every union.** A `switch` over a wire union ends in a `never` check, so a new Go word
   fails the build.
3. **No derivation in TS** ([ADR 10](../../../docs/adr/0010-only-derive-derives.md)). Map a glyph word
   to `glyph glyph-{word}`, and render the labels, keys and booleans `view` supplies. If you are
   comparing states, counting or deciding a verb is allowed, the value belongs in `plan` and `view`.
   Thresholds that carry meaning stay server-computed booleans.
4. **Times are RFC3339 stamps.** Format them only with `shortAge` against the one app clock signal.
5. **`useView(path)` is the one data hook.** It is an async memo keyed on the stream's seq, read
   inside `<Errored>` and `<Loading>`, reconciled into a store keyed per row (ticket URL, file path,
   log seq). Model loading, error, empty and success. A 304 is a no-op. Stale content stays visible
   during a refetch; a view never blanks.
6. **The stream is pushed, never polled.** Components do not open `EventSource` or timers. They read
   `useView`. A log stream is open only while a log is on screen.
7. **Verbs post to `POST /verb`.** On 2xx refetch the affected view. On 409 show the row's state from
   the body. Invent no optimistic label; `plan` derives the pending one. Errors show inline on the
   control, with wording from `failureText`.
8. **Shared components live in `packages/ui/src`** with a `*.stories.tsx` in CSF shape (default-export
   meta, named story exports), shown in Storybook (`just storybook`). No component library: `<dialog>` for
   dialogs, the `popover` attribute for menus.
9. **Keys are `data-key={...}`** on the control the key activates, from a view-model value. Logic
   lives in `keys.ts`.
10. **Style by AGENTS.md Frontend.** Utilities for layout; the named state grammar for state; colour
    only from `@theme` tokens.
11. **Name every signal, memo and effect** with `{ name }`. A bracketed diagnostic code is a defect
    fixed through its repair-guide anchor, never silenced with `untrack()` or a lint disable.
12. **Pure logic lives in `.ts`** and is tested with `bun test`; components are tested with Vitest and
    the diagnostics matchers (see `testing-policy`).

## Design

`DESIGN.md` (Signal) is the visual target, and the prototype is the source of truth for new design.
The prototype lives in its own git repo, edited in Open Design; `design/prototype` is a gitignored
symlink to it (`just prototype-link` makes one in any worktree) and DESIGN.md's `prototype:` names
it. `design/manifest.toml` maps each route or story to a prototype screen.

- Building a new design: `just prototype-diff` (or `just prototype-diff --stat`) shows what the
  prototype changed since `design/prototype-ref`, the last design the app built. Implement that, then
  run `just prototype-done` in the same PR to move the ref.
- Designing in the app (`/impeccable`, `/prototype`): once the change is in, run `just web-dev` and
  `just prototype-capture`. It writes a static snapshot of each manifest route into the prototype's
  `snapshots/`. Port that into the prototype in Open Design, commit it in the prototype repo, then
  `just prototype-done` so the diff does not hand the same change back.
- Components: with `just storybook` running, `just prototype-capture` also writes every story to
  the prototype's `snapshots/components.html` (one page, each story labelled with its `why()`) and
  `snapshots/components/<story-id>.html`. Prototype screens build from that markup, so a designed
  element maps to a `packages/ui/src` component and story id. Recapture after any change there. Something in a
  design with no matching story is a new component, and gets a story when it is built.

## Definition of done

1. `cd web && bun run typecheck` is clean.
2. `bun run lint` (oxlint, `eslint-plugin-solid` v2-strict) is clean.
3. Vitest with the diagnostics matchers is green, and `bun test` for pure `.ts`.
4. Load the changed route through Playwright on `just web-dev`. The console shows no bracketed
   diagnostic code. Read the `/__solid/diagnostics` costs for the touched component.
5. `parity check --pair <id>` is clean, with `just web-dev` running.
6. Every shared component touched has a story.
7. A page ticket also deletes the page's template, handler HTML path and htmx tests, and ticks every
   element, verb, key, confirm and empty state off a parity checklist written up front.
