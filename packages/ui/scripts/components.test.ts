import { afterAll, expect, test } from "bun:test";
import { mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { extractComponents, render } from "./components";

const dir = mkdtempSync(join(tmpdir(), "components-"));
afterAll(() => rmSync(dir, { recursive: true, force: true }));

const lines = (...rows: string[]) => `${rows.join("\n")}\n`;

writeFileSync(
  join(dir, "widget.tsx"),
  lines(
    "/**",
    " * Runs one action.",
    " * @primitive Button",
    " */",
    "export function Widget(props: {",
    "  /** Visual weight. */",
    '  variant?: "primary" | "ghost";',
    "  /** Label shown. */",
    "  label: string;",
    "}) {",
    "  return null;",
    "}",
    "function Hidden(props: { x: string }) {",
    "  return null;",
    "}",
  ),
);
writeFileSync(
  join(dir, "widget.stories.tsx"),
  lines(
    'const meta = { title: "Widget" } satisfies object;',
    "export default meta;",
    'export const Primary = { args: {}, parameters: why("the one action.") };',
    "export const ErrorState = { args: {} };",
  ),
);
writeFileSync(join(dir, "plain.tsx"), lines("export function Plain() { return null; }"));

test("extracts summary, primitive, props, variants and stories", () => {
  const [plain, widget] = extractComponents(dir);
  expect(plain?.name).toBe("Plain");
  expect(plain?.primitive).toBeUndefined();
  expect(widget).toEqual({
    name: "Widget",
    file: "packages/ui/src/widget.tsx",
    summary: "Runs one action.",
    primitive: "Button",
    props: [
      { name: "variant", type: '"primary" | "ghost"', required: false, description: "Visual weight." },
      { name: "label", type: "string", required: true, description: "Label shown." },
    ],
    variants: { variant: ["ghost", "primary"] },
    stories: [
      { id: "widget--primary", name: "Primary", why: "the one action." },
      { id: "widget--error-state", name: "Error State", why: "" },
    ],
  });
});

test("rendering is deterministic and lists the extracted facts", () => {
  const md = render(extractComponents(dir));
  expect(render(extractComponents(dir))).toBe(md);
  expect(md).toContain("## Widget");
  expect(md).toContain("Primitive: `Button`");
  expect(md).toContain("`widget--primary` (Primary): the one action.");
  expect(md).not.toContain("Hidden");
});
