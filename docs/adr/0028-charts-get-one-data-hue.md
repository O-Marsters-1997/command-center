# 28. Charts are grey first

**Date:** 2026-11-23 · **Status:** accepted

## Context

A colour is a state or your next move. The Insights page plots trends over time. Drawn in state
colours the marks would read as states; drawn in indigo they would read as your move.

## Decision

Chart marks take their colour from the chart tokens in DESIGN.md and from nothing else:

- `--color-chart-1` is the main series and `--color-chart-2` the comparison.
- `--color-chart-3` is the accent, and only for the series the owner is acting on.
- Gridlines use `--color-chart-grid`.
- Green and red change chips reuse the existing `s-done` and `s-failed`.

There is no data hue. Identity comes from labels, the tooltip and the hidden table.

## Consequences

State colours keep their meaning on every page. DESIGN.md's frontmatter and Don't/Do lists carry the
same rules.
