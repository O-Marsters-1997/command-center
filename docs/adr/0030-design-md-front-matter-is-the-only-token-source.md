# 30. DESIGN.md front matter is the only token source

**Date:** 2026-12-01 · **Status:** accepted

## Context

Token values lived twice: in DESIGN.md's front matter, which `/impeccable` and design review read,
and in the `@theme` block of `web/app.css`, which the browser reads. The two drifted. DESIGN.md
lacked shadows, motion, layout and six colours that the stylesheet already used.

## Decision

The DESIGN.md front matter is the only place a token value is written. `just tokens` runs
`web/scripts/tokens.ts`, which writes `web/src/theme.css`, a generated `@theme static` block that
`web/app.css` imports. `app.css` holds no `@theme` block.

The front matter carries the groups the design.md format lacks: `shadows`, `motion` (`durations`,
`easings`) and `layout`, plus every colour. A `{colors.name}` reference inside a value becomes
`var(--color-name)`.

Typography keys are the Tailwind type scale (`2xs` to `xl`, `read`), because each key becomes
`--text-<key>`. A composite entry also writes `--type-<key>-weight`, `-leading`, `-tracking` and
`-feature`, plain variables that make no utility. `layout` entries are written as `--<key>`
verbatim, which also keeps the existing `--leading-*`, `--tracking-*` and `--font-weight-*` names.

## Consequences

A token change is a DESIGN.md edit followed by `just tokens`, with `theme.css` committed beside it.
Editing `theme.css` by hand is overwritten. This moves the tokens that
[ADR 1](0001-one-global-stylesheet.md) keeps in `app.css`'s `@theme` into the generated file. Adding a new token group means extending
`tokens.ts` and its test.
