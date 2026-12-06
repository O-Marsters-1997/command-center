import { expect, test } from "bun:test";
import { parseFrontMatter, rootCss, themeCss } from "./tokens";

const doc = `---
colors:
  surface: "oklch(1 0 0)"
  accent-line: "oklch(0.5 0.1 270)"
typography:
  sm:
    fontFamily: "\\"Inter\\", sans-serif"
    fontSize: "13px"
    fontWeight: 400
    lineHeight: 1.45
    letterSpacing: "-0.006em"
    fontFeature: "\\"cv01\\""
  mono:
    fontFamily: "monospace"
    fontSize: "0.9em"
    fontWeight: 400
rounded: { sm: "6px" }
spacing: { "1": "4px" }
shadows: { focus: "0 0 0 2px {colors.surface}, 0 0 0 4px {colors.accent-line}" }
motion: { durations: { fast: "120ms" }, easings: { out: "ease-out" } }
layout: { sidebar-w: "300px" }
---

# body
`;

test("maps every group to its theme variables", () => {
  const css = themeCss(parseFrontMatter(doc));
  expect(css).toContain("--color-surface: oklch(1 0 0);");
  expect(css).toContain("--space-1: 4px;");
  expect(css).toContain("--radius-sm: 6px;");
  expect(css).toContain("--motion-fast: 120ms;");
  expect(css).toContain("--ease-out: ease-out;");
  expect(css).toContain("--sidebar-w: 300px;");
  expect(css).toContain("--shadow-focus: 0 0 0 2px var(--color-surface), 0 0 0 4px var(--color-accent-line);");
});

test("splits composite typography into font, size and the rest", () => {
  const css = themeCss(parseFrontMatter(doc));
  expect(css).toContain('--font-sans: "Inter", sans-serif;');
  expect(css).toContain("--font-mono: monospace;");
  expect(css).toContain("--text-sm: 13px;");
  expect(css).toContain("--type-sm-weight: 400;");
  expect(css).toContain("--type-sm-leading: 1.45;");
  expect(css).toContain("--text-sm--line-height: 1.45;");
  expect(css).toContain("--type-sm-tracking: -0.006em;");
  expect(css).toContain('--type-sm-feature: "cv01";');
  expect(css).not.toContain("--type-mono-leading");
});

test("--vars output is a :root block with the same variables", () => {
  const css = rootCss(parseFrontMatter(doc));
  expect(css.startsWith(":root {\n")).toBe(true);
  expect(css).not.toContain("@theme");
  expect(css).not.toContain("DO NOT EDIT");
  expect(css).toContain("--color-surface: oklch(1 0 0);");
  expect(css).toContain("--text-sm: 13px;");
});

test("rejects two sans families", () => {
  const source = parseFrontMatter(doc);
  source.typography.xs = { ...source.typography.sm!, fontFamily: "Other" };
  expect(() => themeCss(source)).toThrow("fontFamily differs");
});

test("rejects an unresolved reference", () => {
  const source = parseFrontMatter(doc);
  source.shadows.focus = "0 0 0 2px {colors.missing.deep}";
  expect(() => themeCss(source)).toThrow("unresolved token reference");
});
