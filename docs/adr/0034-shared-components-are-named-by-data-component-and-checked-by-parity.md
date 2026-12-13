# 34. Shared components are named by `data-component`, and `parity` checks the pairs

**Date:** 2026-12-06 · **Status:** accepted

## Context

Reader v2 was ported one screen at a time. Routes rebuilt shared components inline, so the `@cc/ui`
stories and the routes drifted from the prototype and from each other. The app styles with Tailwind
and the prototype with hand-written classes, so translating by hand lost values, and the two sides
were compared by eye on different data.

## Decision

- Every exported `@cc/ui` root, and every layout and route component, carries a `data-component`
  attribute. Its value is the component's name, and it ships in production markup. A part inside a
  component uses `data-part`. A vitest fails when an exported root lacks one.
- The prototype tags each component and part with the same `data-component` and `data-part`
  names, so one name stands for one component on both sides, and an agent reading the prototype
  knows which `@cc/ui` component to use.
- `design/manifest.toml` lists each **pair** (an app route and a prototype page) and its selector
  map. Selectors are `data-component` and `data-part` hooks on both sides, never Tailwind or
  prototype classes.
- A route proves it uses the shared components by passing `parity check --pair <name>`. The check
  loads both sides with the same fixture data and compares computed styles per mapped **element**
  at 1440px and 390px. A difference is a mismatch unless the manifest records it as a known
  difference with a reason.
- A route that rebuilds a shared component inline has no `data-component` for it, and the
  check reports an unmapped element warning. The fix is to use the component, not to map the inline copy.
- Tweaks to existing screens are made in the app and synced back to the prototype. New screens and
  layout rethinks start in the prototype. A prototype bug is fixed in the prototype, never
  papered over with a known difference.
- Checks run at the end of a UI change and before designing a new screen. CI's parity workflow
  runs `parity check` on the pairs it names, and `parity tokens check` and `lint`
  ([ADR 35](0035-design-values-live-in-one-token-file-shared-with-the-prototype.md)).

## Consequences

`data-component` values become a public vocabulary: renaming one is a manifest change. Every pair
needs a fixture typed against `@cc/wire`, so a view-model change that breaks a fixture fails the
build before it fails a check. Drift is found by a mismatch line naming the element, not by
comparing screenshots. Like generated code
([ADR 4](0004-sql-is-generated-from-the-schema.md)), the manifest is the one place the mapping
lives, and nothing else restates it.
