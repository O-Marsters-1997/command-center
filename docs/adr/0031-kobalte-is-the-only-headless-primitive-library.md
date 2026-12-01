# 31. Kobalte is the only headless primitive library

**Date:** 2026-12-01 · **Status:** accepted

## Context

[ADR 29](0029-the-ui-is-one-solid-app-over-a-pushed-stream.md) allowed no component library:
dialogs were `<dialog>` and menus used the `popover` attribute. Each control then re-implemented
focus handling, disabled semantics and keyboard behaviour, and state variants lived as named
classes in `app.css` regardless of whether `view` supplied the state
([ADR 14](0014-glyph-is-the-only-colour-key.md)).

## Decision

`@kobalte/core` 2.x is the only headless primitive library. Dialogs, popovers, menus and buttons
use its components. `tailwind-variants` holds a component's variant recipe: its `tv()` definition
of base classes and variants, exported beside the component so an anchor can wear a button's
classes. Both are on the `web/` allowlist in AGENTS.md. The native `<dialog>` and `popover` rule
no longer applies.

The state grammar stays as named classes, because `view` supplies those words. A component's own
look moves out of `app.css` into its recipe.

## Consequences

A new interactive control starts from the Kobalte part for it, with a recipe for its look. Another
headless library needs a new ADR. Existing dialogs and menus move to Kobalte as their component
tickets land; until then they keep working on the native elements.
