# 35. Design values live in one token file shared with the prototype

**Date:** 2026-12-13 · **Status:** accepted

## Context

The prototype (`designs/command-center`, linked as `design/prototype`) is the Paper theme, written
as hand-made CSS variables (`--canvas`, `--ui-size`, `--pad-x`). The app writes the same values a
second time under other names (`--color-canvas`, `--text-ui`), and many of them appear only as
Tailwind literals in components (`px-14`, `gap-5`, `text-[15px]`, `rounded-[10px]`, a 34px send
button, a 900px docked-panel breakpoint). Nothing ties the two sides together, so agents
implementing from the prototype translate names and guess numbers.

Redesigns start in Open Design and tweaks start in the app
([ADR 34](0034-shared-components-are-named-by-data-component-and-checked-by-parity.md)), so either
side may change a value. parity's
[ADR 0003](https://github.com/O-Marsters-1997/parity/blob/main/docs/adr/0003-one-token-file-both-sides-read.md)
defines the mechanism: one token file per side in Tailwind v4 namespaces, a 3-way merge against
the prototype at `design/prototype-ref`, and a check and a literal lint for CI.

## Decision

- **The app's token file is `packages/ui/tokens.css`**, in parity's format. `just tokens` writes
  `packages/ui/src/theme.css` from `parity tokens emit --tailwind`. `packages/ui/scripts/tokens.ts`
  is deleted.
- **`DESIGN.md` holds no values.** It keeps intent and rules, and names the token roles it relies on.
  Its frontmatter goes.
- **The prototype is Paper only.** Its `tokens.css` replaces the `:root` in `styles.css` and the
  `[data-theme="a"]` block in `themes.css`. Base, `themes.css`, the `?theme=` switch in `shell.js`, and
  the unreferenced `design-system/signal.css` are deleted.
- **Every repeated or named value is a token:** colours including `hl-*`; the type scale; radii
  (including composer and bubble); spacing roles (`pad-x`, `para-gap`); repeated component sizes
  (send, tool row, worked-for head, tree row, icon); widths (`col-w`, `panel-w`); and breakpoints
  (`sm` 640, `dock` 900). A one-off layout nudge stays a utility. The current values are a starting
  point. Each is a named role so that a later correction is one token edit that both sides pick up.
- **Literals ratchet.** `design/parity/literals.json` records today's arbitrary values in
  `apps/web/src` and `packages/ui/src`. A new one fails `parity tokens lint`. The values named
  above are promoted now, and the rest are retired as each page gets its parity pass.
- **CI runs `parity tokens check` and `parity tokens lint`** in the parity workflow. Agents may not
  push to `.github/**`, so the owner adds the step.
- **Syncs follow parity's ADR 0003.** `/design-sync` merges, asks the owner about each conflict, and
  may commit the prototype's `tokens.css` and nothing else in it without asking.

## Consequences

An agent reading the prototype sees the same token name and the same `data-component` name it will
use in the app. A token tweak made in the app is red in CI until the prototype commit and the
`prototype-ref` bump are in the same PR. The page-by-page comparison against Paper becomes a
comparison of token roles. The manifest is re-pointed at Paper's markup pair by pair during the
parity pass, not in this change.
