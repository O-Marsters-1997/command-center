---
name: Command Centre
description: Reader, a light, quiet, warm-grey surface for reading what agents did and deciding what happens next.
prototype: design/prototype
colors:
  canvas: "oklch(0.997 0 0)"
  panel: "oklch(0.981 0 0)"
  rail-bg: "oklch(0.977 0 0)"
  raised: "oklch(0.999 0 0)"
  overlay: "oklch(0.999 0 0)"
  surface: "oklch(0.999 0 0)"
  surface-2: "oklch(0.955 0 0)"
  surface-3: "oklch(0.94 0 0)"
  bubble-bg: "oklch(0.955 0 0)"
  code-bg: "oklch(0.965 0 0)"
  hover: "oklch(0.955 0 0)"
  selected: "oklch(0.925 0 0)"
  fg: "oklch(0.185 0 0)"
  fg-2: "oklch(0.33 0 0)"
  muted: "oklch(0.48 0 0)"
  meta: "oklch(0.5 0 0)"
  icon: "oklch(0.4 0 0)"
  border: "oklch(0.915 0 0)"
  border-soft: "oklch(0.94 0 0)"
  border-strong: "oklch(0.85 0 0)"
  accent: "oklch(0.2 0 0)"
  accent-on: "oklch(0.99 0 0)"
  accent-hover: "oklch(0.32 0 0)"
  accent-soft: "color-mix(in oklab, {colors.accent}, {colors.raised} 92%)"
  accent-line: "oklch(0.8 0 0)"
  accent-ink: "oklch(0.2 0 0)"
  modified: "oklch(0.56 0.12 70)"
  s-queued: "oklch(0.72 0 0)"
  s-running: "oklch(0.76 0.15 75)"
  s-attention: "oklch(0.55 0.17 258)"
  s-attention-soft: "color-mix(in oklab, {colors.s-attention}, {colors.raised} 93%)"
  s-done: "oklch(0.6 0.14 155)"
  s-failed: "oklch(0.6 0.2 27)"
  s-running-soft: "color-mix(in oklab, {colors.s-running}, {colors.raised} 86%)"
  s-done-soft: "color-mix(in oklab, {colors.s-done}, {colors.raised} 88%)"
  s-failed-soft: "color-mix(in oklab, {colors.s-failed}, {colors.raised} 92%)"
  s-failed-line: "color-mix(in oklab, {colors.s-failed}, {colors.raised} 62%)"
  s-failed-ink: "color-mix(in oklab, {colors.s-failed}, {colors.fg} 35%)"
  s-attention-ink: "color-mix(in oklab, {colors.s-attention}, {colors.ink} 10%)"
  s-done-ink: "color-mix(in oklab, {colors.s-done}, {colors.ink} 30%)"
  s-running-ink: "color-mix(in oklab, {colors.s-running}, {colors.ink} 50%)"
  add: "color-mix(in oklab, {colors.s-done}, {colors.fg} 25%)"
  del: "color-mix(in oklab, {colors.s-failed}, {colors.fg} 20%)"
  add-soft: "color-mix(in oklab, {colors.s-done}, {colors.raised} 90%)"
  del-soft: "color-mix(in oklab, {colors.s-failed}, {colors.raised} 92%)"
  chart-1: "{colors.fg-2}"
  chart-2: "oklch(0.72 0 0)"
  ink: "oklch(0 0 0)"
  shadow-hairline: "oklch(0.2 0.01 90 / 0.03)"
  scrim: "oklch(0.2 0.01 90 / 0.18)"
  scrim-soft: "oklch(0.2 0.01 90 / 0.06)"
typography:
  display:
    fontFamily: "\"Inter\", system-ui, sans-serif"
    fontSize: "22px"
    fontWeight: 590
    lineHeight: 1.25
    letterSpacing: "-0.016em"
    fontFeature: "\"cv01\", \"ss03\""
  title:
    fontFamily: "\"Inter\", system-ui, sans-serif"
    fontSize: "15px"
    fontWeight: 590
    lineHeight: 1.45
    letterSpacing: "-0.016em"
  read:
    fontFamily: "\"Inter\", system-ui, sans-serif"
    fontSize: "16px"
    fontWeight: 400
    lineHeight: 1.7
    letterSpacing: "0"
  md:
    fontFamily: "\"Inter\", system-ui, sans-serif"
    fontSize: "14px"
    fontWeight: 400
    lineHeight: 1.45
    letterSpacing: "0"
  ui:
    fontFamily: "\"Inter\", system-ui, sans-serif"
    fontSize: "13.5px"
    fontWeight: 400
    lineHeight: 1.45
    letterSpacing: "0"
    fontFeature: "\"cv01\", \"ss03\""
  sm:
    fontFamily: "\"Inter\", system-ui, sans-serif"
    fontSize: "12px"
    fontWeight: 400
    lineHeight: 1.45
    letterSpacing: "0"
  xs:
    fontFamily: "\"Inter\", system-ui, sans-serif"
    fontSize: "11.5px"
    fontWeight: 400
    lineHeight: 1.45
    letterSpacing: "0"
  compact:
    fontFamily: "\"Inter\", system-ui, sans-serif"
    fontSize: "12.5px"
    fontWeight: 400
    letterSpacing: "0"
  micro:
    fontFamily: "\"Inter\", system-ui, sans-serif"
    fontSize: "11px"
    fontWeight: 400
    letterSpacing: "0"
  nano:
    fontFamily: "\"Inter\", system-ui, sans-serif"
    fontSize: "10px"
    fontWeight: 400
    letterSpacing: "0"
  stat:
    fontFamily: "\"Inter\", system-ui, sans-serif"
    fontSize: "20px"
    fontWeight: 600
    letterSpacing: "0"
  figure:
    fontFamily: "\"Inter\", system-ui, sans-serif"
    fontSize: "24px"
    fontWeight: 600
    letterSpacing: "0"
  mono:
    fontFamily: "\"SF Mono\", ui-monospace, Menlo, \"JetBrains Mono\", monospace"
    fontSize: "0.92em"
    fontWeight: 400
    letterSpacing: "0"
rounded:
  xs: "6px"
  sm: "8px"
  lg: "14px"
  composer: "20px"
  bubble: "18px"
  pill: "9999px"
spacing:
  "1": "4px"
  "2": "8px"
  "3": "12px"
  "4": "16px"
  "6": "24px"
  "8": "32px"
shadows:
  raised: "0 0 0 1px oklch(0.2 0.01 90 / 0.05), 0 1px 2px oklch(0.2 0.01 90 / 0.04), 0 8px 24px -10px oklch(0.2 0.01 90 / 0.16)"
  overlay: "0 0 0 1px oklch(0.2 0.01 90 / 0.06), 0 2px 4px oklch(0.2 0.01 90 / 0.04), 0 24px 56px -16px oklch(0.2 0.01 90 / 0.26)"
  focus: "0 0 0 2px {colors.raised}, 0 0 0 4px {colors.accent-line}"
  hairline-outer: "0 0 0 1px {colors.border}"
  hairline-inset: "inset 0 0 0 1px {colors.border}"
  hairline-inset-strong: "inset 0 0 0 1px {colors.border-strong}"
  hairline-inset-soft: "inset 0 0 0 1px {colors.border-soft}"
  hairline-inset-heavy: "inset 0 0 0 1.5px {colors.border-strong}"
  hairline-raised: "0 0 0 1px {colors.border}, 0 1px 2px oklch(0.2 0.01 90 / 0.05)"
  hairline-glyph: "0 0 0 1px color-mix(in oklab, var(--glyph, {colors.border-strong}), {colors.raised} 60%)"
  hairline-composer: "0 0 0 1px {colors.border}, 0 1px 3px {colors.shadow-hairline}"
  hairline-composer-strong: "0 0 0 1px {colors.border-strong}, 0 1px 3px {colors.shadow-hairline}"
motion:
  durations:
    fast: "120ms"
    base: "180ms"
    pulse: "1100ms"
  easings:
    out: "cubic-bezier(0.2, 0, 0, 1)"
layout:
  spacing-rail: "264px"
  spacing-rail-collapsed: "56px"
  container-panel: "360px"
  container-col: "860px"
  spacing-tree-row: "30px"
  container-page: "1120px"
  spacing-gutter: "56px"
  spacing-tree: "264px"
  spacing-row: "32px"
  spacing-bar: "52px"
  spacing-btn: "32px"
  spacing-hit: "40px"
  breakpoint-phone: "640px"
  leading-ui: "1.45"
  leading-read: "1.7"
  leading-body: "1.55"
  tracking-tight: "0"
  tracking-display: "-0.016em"
  font-weight-medium: "510"
  font-weight-semibold: "590"
---

# Design System: Command Centre

Values live in `packages/ui/tokens.css`, which `just tokens` turns into the theme
([ADR 23](docs/adr/0023-app-and-prototype-share-token-and-component-names.md)). This file records
intent and rules, and names tokens without restating them.
Components: [COMPONENTS.md](COMPONENTS.md), generated by `just components`.
The visual source is the Reader prototype in `design/prototype`; this file records the decisions.

## North star: Reader

The app is read before it is operated. A session is a transcript the owner reads, and every other
page is a short document that says what needs them. This is the Paper look: monochrome ink on white,
generous reading type, and one blue for the place the owner is needed.

## Decisions

- **Neutral greys.** Every neutral has chroma 0. There is no dark theme
  ([ADR 22](docs/adr/0022-the-ui-is-one-solid-app-over-a-pushed-stream.md)).
- **Primary is ink.** The accent is near-black: primary buttons, the send button and the focus ring.
  `icon` is the stroke colour of icons, `modified` a changed file's name.
- **Needs you is blue, and only that.** `s-attention` marks the needs-you glyph and the unread dot;
  `s-attention-soft` is its tint.
- **State is a glyph.** Colour reaches state only through the glyph family
  ([ADR 22](docs/adr/0022-the-ui-is-one-solid-app-over-a-pushed-stream.md)): `s-queued`, `s-running`, `s-attention`,
  `s-done` and `s-failed`, with `s-failed-soft`, `-line` and `-ink` for a failed card. Tints belong
  to needs-you and failed only.
- **Projects have no colour.** A project is a name and an initial on a neutral mark. There are no hue
  slots.
- **Charts are grey first.** `chart-1` is the main series, `chart-2` the comparison. There is no
  violet data hue.
- **Diffs** use `add` and `del`, with `add-soft` and `del-soft` for line grounds.
- **Surfaces.** `canvas` is the page ground, `rail-bg` the rail and review tree, `panel` the details
  panel, `raised` the composer, needs-you card, result cards and lists, `overlay` menus, dialogs and
  the palette, `bubble-bg` the owner's messages and `code-bg` inline code. `hover` and `selected`
  are row states. `surface`, `surface-2` and `surface-3` are the same grounds under their older
  names: raised, hover and selected.
- **Depth.** Raised things in the flow carry `shadow-raised`; the panel, menus, dialogs and toasts
  carry `shadow-overlay`. Everything else is flat, held by a hairline.
- **Radius** is `lg` for cards, lists, dialogs and the panel, `sm` for buttons, inputs, rows and
  menus, `xs` for kbd and small marks, `bubble` for a message bubble and `composer` for the composer.
- **Type** is Inter, with a system mono for SHAs, diffs and log lines only. UI text is `ui`, meta and
  counts `sm`, mono targets `xs`, inbox titles `md`, page and session titles `title`, prose `read`,
  and KPI numbers `display`. Headings and labels are sentence case.
- **Space** runs on a 4px grid, and the `spacing` tokens are its steps.
- **Size.** The rail has a collapsed width, the side panel, reading column, page content and review
  tree each have a named width, and rows, header bars and buttons each have a named height, taller
  for buttons on a phone. They are the `spacing-*` and `container-*` tokens.
- **One breakpoint.** A phone is `breakpoint-phone`, written `max-phone:` and `min-phone:`. There is
  no second width.
- **Motion** is `motion-fast` for hover and press, `motion-base` for folds and panels, one easing.
  The one loud moment is a row entering Needs you, which pulses its tint for `motion-pulse`.
  Everything stops under `prefers-reduced-motion`.
- **Focus** is one ring, `shadow-focus`: a raised gap, then `accent-line`.

## Departures from Signal

- Rail rows are two lines with the feature label under the title. Collapsed glyph rows stay at the
  row height.
- The rail top is the scope switcher, not a brand line, and the rail carries a vertical icon nav.
- A phone's home is the page itself, except the session, where the rail stays home.
- Header content fades under the bar rather than meeting a hard edge.
- Insights and Activity charts are grey, and so are the stage and step time bars.
- A syncing repo shows in a plain box, not a tinted banner.

## Rules

- **The Your-Move Rule.** Blue marks where the owner is needed and nothing else.
- **The State-or-Nothing Rule.** A colour is a state or your next move. Charts are grey.
- **The No-Literal Rule.** Templates and islands never carry a colour literal.
- **The Sentence-Case Rule.** Every heading, label and group head is sentence case.
- **The Mono-Is-Data Rule.** Mono marks machine text.
- **The Flat-By-Default Rule.** Only raised and overlay things carry a shadow.

## Don't

- Don't use uppercase labels, gradients or a coloured sidebar.
- Don't colour `running` blue or `checking` teal.
- Don't add a value outside `packages/ui/tokens.css`.
- Don't draw full table grids, tinted table heads or `[bracket]` buttons.
- Don't use mono as decoration, or a colour that is not a state or your move.
- Don't add a dark theme, a component library beyond Kobalte's headless primitives, or a third-party
  font request.

## Do

- Compose state colour through the named classes (`glyph`, `meter`, `meter-fill`, `segbar-segment`,
  `ribbon`, `banner`, `flag`).
- Pair every glyph with its state word somewhere on screen.
- Keep one primary button per screen, on the owner's next move.
- Check every changed page at 1440px and 390px.
