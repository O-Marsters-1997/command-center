import { expect, test } from "bun:test";
import { existsSync, mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { parseFrontMatter, parseTokensCss, renderFrontMatter, rootCss, runTokens, themeCss } from "./tokens";

const repoRoot = join(import.meta.dir, "../../..");
const read = (path: string) => readFileSync(join(repoRoot, path), "utf8");

test("tokens.css parses back to the front matter's TokenSource", () => {
  const fromCss = parseTokensCss(read("packages/ui/tokens.css"));
  expect(parseFrontMatter(read("DESIGN.md"))).toMatchObject(fromCss);
});

test("round trip keeps colour references and color-mix values", () => {
  const source = parseFrontMatter(doc);
  source.colors["accent-soft"] = "color-mix(in oklab, {colors.surface}, {colors.surface-2} 92%)";
  const back = parseTokensCss(rootCss(source));
  expect(back).toEqual(source);
  expect(back.colors["accent-soft"]).toContain("{colors.surface-2}");
});

test("renderFrontMatter replaces only the token groups", () => {
  const markdown = `---\nname: X\nprototype: p\ncolors:\n  a: "oklch(1 0 0)"\nrounded:\n  sm: "1px"\ncomponents:\n  b: 1\n---\n\n# body\n`;
  const source = parseFrontMatter(doc);
  const out = renderFrontMatter(markdown, source);
  expect(out.startsWith("---\nname: X\nprototype: p\ncolors:\n")).toBe(true);
  expect(out).toContain("components:\n  b: 1\n---\n\n# body\n");
  expect(parseFrontMatter(out)).toMatchObject(source);
  expect(out).not.toContain("1px");
});

test("renderFrontMatter regenerates the current DESIGN.md unchanged", () => {
  const markdown = read("DESIGN.md");
  expect(renderFrontMatter(markdown, parseFrontMatter(markdown))).toBe(markdown);
});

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
  expect(css).toContain("--spacing-1: 4px;");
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
  expect(css).toContain("--text-sm--font-weight: 400;");
  expect(css).toContain("--text-sm--line-height: 1.45;");
  expect(css).toContain("--text-sm--letter-spacing: -0.006em;");
  expect(css).toContain('--text-sm--font-feature-settings: "cv01";');
  expect(css).not.toContain("--text-mono--line-height");
});

test("tokens built from var() go in an inline theme block", () => {
  const css = themeCss(parseFrontMatter(doc));
  const [literal, inline] = css.split("@theme static inline");
  expect(literal).not.toContain("--shadow-focus");
  expect(inline).toContain("--shadow-focus:");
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

const fixture = () => {
  const root = mkdtempSync(join(tmpdir(), "tokens-sync-"));
  for (const dir of ["packages/ui/src", "design/prototype"]) mkdirSync(join(root, dir), { recursive: true });
  for (const path of ["packages/ui/tokens.css", "DESIGN.md", "packages/ui/src/theme.css", "packages/ui/src/merge-theme.ts"]) {
    writeFileSync(join(root, path), read(path));
  }
  return root;
};
const at = (root: string, path: string) => readFileSync(join(root, path), "utf8");
const setSize = (root: string, path: string, from: string, to: string) =>
  writeFileSync(join(root, path), at(root, path).replace(`--text-sm: ${from};`, `--text-sm: ${to};`));

test("runTokens ships an app edit, adopts a prototype edit and refuses both", () => {
  const root = fixture();
  expect(runTokens(root, false)).toBe(0);
  expect(runTokens(root, true)).toBe(0);
  expect(at(root, "design/prototype/tokens.css")).toBe(at(root, "packages/ui/tokens.css"));
  expect(at(root, "design/prototype/DESIGN.md")).toBe(at(root, "DESIGN.md"));

  setSize(root, "packages/ui/tokens.css", "12px", "14px");
  expect(runTokens(root, true)).toBe(1);
  expect(runTokens(root, false)).toBe(0);
  expect(at(root, "design/prototype/tokens.css")).toContain("--text-sm: 14px;");

  setSize(root, "design/prototype/tokens.css", "14px", "15px");
  expect(runTokens(root, true)).toBe(1);
  expect(runTokens(root, false)).toBe(0);
  expect(at(root, "packages/ui/tokens.css")).toContain("--text-sm: 15px;");
  expect(at(root, "packages/ui/src/theme.css")).toContain("--text-sm: 15px;");

  setSize(root, "packages/ui/tokens.css", "15px", "16px");
  setSize(root, "design/prototype/tokens.css", "15px", "17px");
  const synced = at(root, "design/.tokens-synced");
  expect(runTokens(root, false)).toBe(1);
  expect(at(root, "design/.tokens-synced")).toBe(synced);
  expect(at(root, "packages/ui/tokens.css")).toContain("--text-sm: 16px;");
  expect(at(root, "design/prototype/tokens.css")).toContain("--text-sm: 17px;");
});

test("runTokens skips an absent prototype", () => {
  const root = fixture();
  rmSync(join(root, "design"), { recursive: true });
  expect(runTokens(root, false)).toBe(0);
  expect(existsSync(join(root, "design"))).toBe(false);
});

test("rejects an unresolved reference", () => {
  const source = parseFrontMatter(doc);
  source.shadows.focus = "0 0 0 2px {colors.missing.deep}";
  expect(() => themeCss(source)).toThrow("unresolved token reference");
});
