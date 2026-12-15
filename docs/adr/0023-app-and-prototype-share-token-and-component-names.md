# 23. The app and the prototype share token and component names

**Date:** 2026-12-13 · **Status:** accepted

## Context

Screens are designed in an Open Design prototype (Paper) and built in the app. The two sides wrote the
same values under different names, and many app values existed only as Tailwind literals, so agents
building from the prototype translated names and guessed numbers. Routes also rebuilt shared
components inline, and drifted from the prototype and from each other.

## Decision

- **Design values live in one token file per side.** The app's is `packages/ui/tokens.css`, in
  Tailwind v4 namespaces, and `just tokens` generates `packages/ui/src/theme.css` from it. The
  prototype's `tokens.css` uses the same names. Every repeated or named value is a token: colours, the
  type scale, radii, spacing roles, repeated component sizes, widths and breakpoints. A one-off layout
  nudge stays a utility.
- **Components carry the same names on both sides.** Every exported `@cc/ui` root and every layout and
  route component carries `data-component` with its name, and a part inside it carries `data-part`.
  The prototype tags the same components with the same names, so an agent reading the prototype knows
  which component to use.
- `DESIGN.md` holds intent and rules, never values.
- `/design-sync` brings the two sides back in line when asked. Running `parity` in CI to catch visual
  regressions is optional, and no change waits on it.

## Consequences

A token tweak is one edit that both sides pick up. Renaming a `data-component` is a rename on both
sides. An inline copy of a shared component has no name, which is how drift is spotted.
