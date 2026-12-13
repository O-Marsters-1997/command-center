---
name: Command Centre
description: Reader, a light, quiet, warm-grey surface for reading what agents did and deciding what happens next.
prototype: design/prototype
colors:
  canvas: "oklch(0.99 0.005 90)"
  panel: "oklch(0.998 0.002 90)"
  rail-bg: "oklch(0.975 0.005 90)"
  raised: "oklch(0.998 0.002 90)"
  overlay: "oklch(0.998 0.002 90)"
  surface: "oklch(0.998 0.002 90)"
  surface-2: "oklch(0.955 0.005 90)"
  surface-3: "oklch(0.94 0.005 90)"
  bubble-bg: "oklch(0.962 0.005 90)"
  code-bg: "oklch(0.955 0.005 90)"
  hover: "oklch(0.955 0.005 90)"
  selected: "oklch(0.94 0.005 90)"
  fg: "oklch(0.23 0.005 90)"
  fg-2: "oklch(0.39 0.005 90)"
  muted: "oklch(0.51 0.005 90)"
  meta: "oklch(0.555 0.005 90)"
  border: "oklch(0.915 0.005 90)"
  border-soft: "oklch(0.94 0.005 90)"
  border-strong: "oklch(0.86 0.005 90)"
  accent: "oklch(0.56 0.15 276)"
  accent-on: "oklch(0.995 0.001 90)"
  accent-hover: "color-mix(in oklab, {colors.accent}, black 8%)"
  accent-soft: "color-mix(in oklab, {colors.accent}, {colors.raised} 92%)"
  accent-line: "color-mix(in oklab, {colors.accent}, {colors.raised} 60%)"
  accent-ink: "color-mix(in oklab, {colors.accent}, {colors.fg} 30%)"
  s-queued: "oklch(0.72 0.005 90)"
  s-running: "oklch(0.76 0.15 75)"
  s-attention: "{colors.accent}"
  s-attention-soft: "color-mix(in oklab, {colors.accent}, {colors.raised} 93%)"
  s-done: "oklch(0.6 0.14 155)"
  s-failed: "oklch(0.6 0.2 27)"
  s-running-soft: "color-mix(in oklab, {colors.s-running}, {colors.raised} 86%)"
  s-done-soft: "color-mix(in oklab, {colors.s-done}, {colors.raised} 88%)"
  s-failed-soft: "color-mix(in oklab, {colors.s-failed}, {colors.raised} 92%)"
  s-failed-line: "color-mix(in oklab, {colors.s-failed}, {colors.raised} 62%)"
  s-failed-ink: "color-mix(in oklab, {colors.s-failed}, {colors.fg} 35%)"
  add: "color-mix(in oklab, {colors.s-done}, {colors.fg} 25%)"
  del: "color-mix(in oklab, {colors.s-failed}, {colors.fg} 20%)"
  add-soft: "color-mix(in oklab, {colors.s-done}, {colors.raised} 90%)"
  del-soft: "color-mix(in oklab, {colors.s-failed}, {colors.raised} 92%)"
  chart-1: "{colors.fg-2}"
  chart-2: "oklch(0.72 0.005 90)"
  chart-3: "{colors.accent}"
  chart-grid: "{colors.border-soft}"
  ink: "oklch(0 0 0)"
  shadow-hairline: "oklch(0.2 0.01 90 / 0.03)"
  scrim: "oklch(0.2 0.01 90 / 0.18)"
  scrim-soft: "oklch(0.2 0.01 90 / 0.06)"
  sheen: "oklch(1 0 0 / 0.12)"
  sheen-strong: "oklch(1 0 0 / 0.14)"
typography:
  display:
    fontFamily: "\"Inter\", -apple-system, BlinkMacSystemFont, system-ui, sans-serif"
    fontSize: "22px"
    fontWeight: 590
    lineHeight: 1.25
    letterSpacing: "-0.016em"
    fontFeature: "\"cv01\", \"ss03\""
  title:
    fontFamily: "\"Inter\", -apple-system, BlinkMacSystemFont, system-ui, sans-serif"
    fontSize: "15px"
    fontWeight: 590
    lineHeight: 1.45
    letterSpacing: "-0.016em"
  read:
    fontFamily: "\"Inter\", -apple-system, BlinkMacSystemFont, system-ui, sans-serif"
    fontSize: "15px"
    fontWeight: 400
    lineHeight: 1.7
    letterSpacing: "-0.006em"
  md:
    fontFamily: "\"Inter\", -apple-system, BlinkMacSystemFont, system-ui, sans-serif"
    fontSize: "14px"
    fontWeight: 400
    lineHeight: 1.45
    letterSpacing: "-0.006em"
  ui:
    fontFamily: "\"Inter\", -apple-system, BlinkMacSystemFont, system-ui, sans-serif"
    fontSize: "13px"
    fontWeight: 400
    lineHeight: 1.45
    letterSpacing: "-0.006em"
    fontFeature: "\"cv01\", \"ss03\""
  sm:
    fontFamily: "\"Inter\", -apple-system, BlinkMacSystemFont, system-ui, sans-serif"
    fontSize: "12px"
    fontWeight: 400
    lineHeight: 1.45
    letterSpacing: "-0.006em"
  xs:
    fontFamily: "\"Inter\", -apple-system, BlinkMacSystemFont, system-ui, sans-serif"
    fontSize: "11.5px"
    fontWeight: 400
    lineHeight: 1.45
    letterSpacing: "-0.006em"
  mono:
    fontFamily: "\"JetBrains Mono\", ui-monospace, \"SF Mono\", Menlo, monospace"
    fontSize: "0.92em"
    fontWeight: 400
    letterSpacing: "0"
rounded:
  xs: "4px"
  sm: "6px"
  lg: "10px"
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
motion:
  durations:
    fast: "120ms"
    base: "180ms"
    pulse: "1100ms"
  easings:
    out: "cubic-bezier(0.2, 0, 0, 1)"
layout:
  rail-w: "264px"
  rail-w-collapsed: "56px"
  panel-w: "400px"
  col-w: "784px"
  page-w: "1120px"
  tree-w: "264px"
  row-h: "32px"
  bar-h: "52px"
  btn-h: "32px"
  hit-min: "40px"
  breakpoint-phone: "640px"
  leading-ui: "1.45"
  leading-read: "1.7"
  tracking-tight: "-0.006em"
  tracking-display: "-0.016em"
  font-weight-medium: "510"
  font-weight-semibold: "590"
components:
  button:
    backgroundColor: "{colors.raised}"
    textColor: "{colors.fg}"
    typography: "{typography.ui}"
    rounded: "{rounded.sm}"
    height: "32px"
    padding: "0 10px"
  button-hover:
    backgroundColor: "{colors.hover}"
  button-primary:
    backgroundColor: "{colors.accent}"
    textColor: "{colors.accent-on}"
    rounded: "{rounded.sm}"
    height: "32px"
    padding: "0 10px"
  button-primary-hover:
    backgroundColor: "{colors.accent-hover}"
  button-ghost:
    backgroundColor: "transparent"
    textColor: "{colors.muted}"
    rounded: "{rounded.sm}"
    height: "32px"
  button-sm:
    typography: "{typography.sm}"
    height: "26px"
    padding: "0 8px"
  input:
    backgroundColor: "{colors.raised}"
    textColor: "{colors.fg}"
    rounded: "{rounded.sm}"
    height: "32px"
    padding: "0 10px"
  chip:
    backgroundColor: "{colors.raised}"
    textColor: "{colors.fg-2}"
    typography: "{typography.sm}"
    rounded: "{rounded.pill}"
    height: "24px"
    padding: "0 8px"
  badge-attention:
    backgroundColor: "{colors.accent-soft}"
    textColor: "{colors.accent-ink}"
    typography: "{typography.sm}"
    rounded: "{rounded.sm}"
    height: "22px"
  tab:
    backgroundColor: "transparent"
    textColor: "{colors.muted}"
    rounded: "{rounded.sm}"
    height: "32px"
    padding: "0 10px"
  tab-selected:
    backgroundColor: "{colors.selected}"
    textColor: "{colors.fg}"
  nav-item:
    textColor: "{colors.fg-2}"
    rounded: "{rounded.sm}"
    height: "32px"
    padding: "0 8px"
  nav-item-selected:
    backgroundColor: "{colors.selected}"
    textColor: "{colors.fg}"
  rail-row:
    textColor: "{colors.fg-2}"
    rounded: "{rounded.sm}"
    height: "44px"
  composer:
    backgroundColor: "{colors.raised}"
    rounded: "{rounded.lg}"
    padding: "10px 10px 8px 14px"
  needs-you-card:
    backgroundColor: "{colors.s-attention-soft}"
    rounded: "{rounded.lg}"
  send:
    backgroundColor: "{colors.accent}"
    textColor: "{colors.accent-on}"
    rounded: "{rounded.pill}"
    size: "32px"
  toast:
    backgroundColor: "{colors.fg}"
    textColor: "{colors.raised}"
    rounded: "{rounded.lg}"
    height: "38px"
---

# Design System: Command Centre

Components: [COMPONENTS.md](COMPONENTS.md), generated by `just components`.
The visual source is the Reader prototype in `design/prototype`; this file records the decisions.

## North star: Reader

The app is read before it is operated. A session is a transcript the owner reads, and every other
page is a short document that says what needs them. Warm grey carries the page, indigo marks the one
place the owner acts, and nothing else competes.

## Decisions

- **Warm neutrals.** Every neutral is oklch at hue 90. The accent is the only colour away from it,
  at hue 276. There is no dark theme ([ADR 1](docs/adr/0001-one-global-stylesheet.md)).
- **Your move is indigo, and only that.** The accent marks primary buttons, the needs-you glyph, the
  unread dot and the focus ring. `accent-ink` is accent text, `s-attention-soft` is the needs-you
  tint.
- **State is a glyph.** Colour reaches state only through the glyph family
  ([ADR 14](docs/adr/0014-glyph-is-the-only-colour-key.md)): `s-queued`, `s-running`, `s-attention`,
  `s-done` and `s-failed`, with `s-failed-soft`, `-line` and `-ink` for a failed card. Tints belong
  to needs-you and failed only.
- **Projects have no colour.** A project is a name and an initial on a neutral mark. There are no hue
  slots.
- **Charts are grey first.** `chart-1` is the main series, `chart-2` the comparison, and `chart-3`
  (the accent) is only the series the owner is acting on. Gridlines use `chart-grid`. There is no
  violet data hue.
- **Diffs** use `add` and `del`, with `add-soft` and `del-soft` for line grounds.
- **Surfaces.** `canvas` is the page ground, `rail-bg` the rail and review tree, `panel` the details
  panel, `raised` the composer, needs-you card, result cards and lists, `overlay` menus, dialogs and
  the palette, `bubble-bg` the owner's messages and `code-bg` inline code. `hover` and `selected`
  are row states. `surface`, `surface-2` and `surface-3` are the same grounds under their older
  names: raised, hover and selected.
- **Depth.** Raised things in the flow carry `shadow-raised`; the panel, menus, dialogs and toasts
  carry `shadow-overlay`. Everything else is flat, held by a hairline.
- **Radius** is 10px for cards, lists, dialogs and the panel, 6px for buttons, inputs, rows and
  menus, and 4px for kbd and small marks.
- **Type** is Inter, with JetBrains Mono for paths, SHAs, tool calls, diffs and log lines only. UI
  text is 13px (`ui`), meta and counts 12px (`sm`), mono targets 11.5px (`xs`), inbox titles 14px
  (`md`), page and session titles 15px (`title`), prose 15px at 1.7 (`read`), and KPI numbers 22px
  (`display`). Headings and labels are sentence case.
- **Space** runs on a 4px grid: 4, 8, 12, 16, 24, 32.
- **Size.** The rail is 264px, 56px collapsed; the details panel 400px; the reading column 784px;
  page content 1120px; the review tree 264px. Rows are 32px, header bars 52px, buttons 32px (44px on
  a phone).
- **One breakpoint.** A phone is under 640px, written `max-phone:` and `min-phone:`. There is no
  second width.
- **Motion** is 120ms for hover and press, 180ms for folds and panels, one easing. The one loud
  moment is a row entering Needs you, which pulses its tint for 1100ms. Everything stops under
  `prefers-reduced-motion`.
- **Focus** is one ring: a 2px raised gap, then 2px `accent-line`.

## Departures from Signal

- Rail rows are two lines, 44px, with the feature label under the title. Collapsed glyph rows stay
  32px.
- The rail top is the scope switcher, not a brand line, and the rail carries a vertical icon nav.
- A phone's home is the page itself, except the session, where the rail stays home.
- Header content fades under the bar rather than meeting a hard edge.
- Insights and Activity charts are grey, and stage share alternates greys.
- A syncing repo shows in a plain box, not a tinted banner.

## Rules

- **The Your-Move Rule.** Indigo marks the next action and nothing else.
- **The State-or-Nothing Rule.** A colour is a state or your next move. Charts are grey.
- **The No-Literal Rule.** Templates and islands never carry a colour literal.
- **The Sentence-Case Rule.** Every heading, label and group head is sentence case.
- **The Mono-Is-Data Rule.** Mono marks machine text.
- **The Flat-By-Default Rule.** Only raised and overlay things carry a shadow.

## Don't

- Don't use uppercase labels, gradients or a coloured sidebar.
- Don't colour `running` indigo or `checking` teal.
- Don't add a token outside the frontmatter.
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
