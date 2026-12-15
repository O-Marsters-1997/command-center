import { expect, test } from "bun:test";
import { mergeThemeTs, parseTokens, themeCss } from "./tokens";

const css = `:root {
  --color-surface: oklch(1 0 0);
  --color-accent-line: oklch(0.5 0.1 270);
  --font-sans: "Inter", sans-serif;
  --text-sm: 13px;
  --text-sm--font-weight: 400;
  --spacing-1: 4px;
  --radius-sm: 6px;
  --shadow-focus: 0 0 0 2px var(--color-surface), 0 0 0 4px var(--color-accent-line);
  --motion-fast: 120ms;
  --leading-ui: 1.45;
  --sidebar-w: 300px;
}
`;

test("literal tokens go in a static theme block, var() tokens in an inline one", () => {
  const [literal, inline] = themeCss(parseTokens(css)).split("@theme static inline");
  expect(literal).toContain("--color-surface: oklch(1 0 0);");
  expect(literal).toContain("--text-sm--font-weight: 400;");
  expect(literal).not.toContain("--shadow-focus");
  expect(inline).toContain("--shadow-focus:");
});

test("motion tokens go in :root", () => {
  const out = themeCss(parseTokens(css));
  expect(out).toContain(":root {\n  --motion-fast: 120ms;\n}");
});

test("merge theme lists names without variants", () => {
  const out = mergeThemeTs(parseTokens(css));
  expect(JSON.parse(out.slice(out.indexOf("{")).replace(/;\s*$/, ""))).toEqual({
    text: ["sm"],
    radius: ["sm"],
    shadow: ["focus"],
    leading: ["ui"],
    tracking: [],
  });
});

test("rejects two sans families", () => {
  expect(() => parseTokens(`${css}  --font-sans: Other;\n`)).toThrow("two sans families");
});
