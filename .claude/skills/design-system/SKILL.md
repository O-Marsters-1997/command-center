---
name: design-system
description: >
  How to build UI in command-center: read DESIGN.md then COMPONENTS.md first, reuse a house
  component before writing markup, and keep stories and JSDoc current. TRIGGER: load BEFORE any UI
  work under web/src/, a new or changed component, story or screen, or a change to DESIGN.md.
---

# Design system

## Read first

1. `DESIGN.md`: the Signal tokens and rules.
2. `COMPONENTS.md`: the component index, generated from `web/src/ui`.

Never hand-edit `COMPONENTS.md` or `web/src/theme.css`.

## Rules

1. **Component first.** If `COMPONENTS.md` lists a component that does the job, use it. Extend it
   with a prop or variant before writing a one-off element. Add a new component to `web/src/ui`
   only when none fits.
2. **Every component has stories.** `web/src/ui/<name>.stories.tsx` has one story per state and
   variant, each with `parameters: why("...")` saying when to reach for it.
3. **Every component has JSDoc.** The exported function carries a one-line summary, and each prop
   carries a one-line description. A component wrapping a Kobalte part names it with
   `@primitive <Part>`.
4. **Regenerate.** After any change to a component, its props or its stories, run
   `just components` and commit `COMPONENTS.md`.
