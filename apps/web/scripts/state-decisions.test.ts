import { expect, test } from "bun:test";
import { readdirSync, readFileSync, statSync } from "node:fs";
import { join, relative } from "node:path";

const root = join(import.meta.dir, "../../..");
const decides = /\b(glyph|state|tone|word|label)\s*[!=]==\s*"/;
const exempt = /\.(test|stories)\.tsx?$|\/test\//;

const decisionsStillToMove = new Set([
  'apps/web/src/routes/repos/page.tsx: <Match when={props.offer.state === "running"}>',
  'apps/web/src/routes/repos/page.tsx: <Match when={props.offer.state === "done"}>',
  'apps/web/src/routes/repos/page.tsx: <Match when={props.offer.state === "available"}>',
  'apps/web/src/routes/repos/page.tsx: <b class={["flex-none font-medium", props.row.glyph === "failed" ? "text-s-failed-ink" : "text-fg-2"]}>',
  'apps/web/src/routes/repos/page.tsx: <For each={page.groups.flatMap((g) => g.rows.filter((r) => r.glyph === "failed"))}>',
  'apps/web/src/routes/feature/graph-card.ts: if (row.glyph === "blocked" && row.after?.length) return `after ${row.after.join(", ")}`;',
  'apps/web/src/routes/feature/graph.tsx: stroke-dasharray={edge().from.glyph === "done" ? undefined : "4 4"}',
  'apps/web/src/routes/feature/page.tsx: const spent = () => props.board.facts.find((fact) => fact.label === "Spent")?.value;',
  'apps/web/src/routes/feature/node-card.tsx: glyph === "blocked"',
  'apps/web/src/routes/factory/page.tsx: data-blocked={props.card.glyph === "blocked" ? "" : undefined}',
  'packages/ui/src/alert.tsx: role={props.word === "failed" ? "alert" : "status"}',
]);

function sources(dir: string): string[] {
  return readdirSync(dir).flatMap((name) => {
    const path = join(dir, name);
    if (statSync(path).isDirectory()) return name === "node_modules" ? [] : sources(path);
    return /\.tsx?$/.test(name) && !exempt.test(path) ? [path] : [];
  });
}

test("a state comparison that decides something is a view-model field, not client code (ADR 10)", () => {
  const found = ["apps/web/src", "packages/ui/src"].flatMap((dir) =>
    sources(join(root, dir)).flatMap((file) =>
      readFileSync(file, "utf8")
        .split("\n")
        .filter((line) => decides.test(line))
        .map((line) => `${relative(root, file)}: ${line.trim()}`),
    ),
  );
  expect(found.filter((entry) => !decisionsStillToMove.has(entry))).toEqual([]);
});

test("the pattern flags a decision and ignores a literal word", () => {
  expect(decides.test('pulse={props.row.glyph === "running"}')).toBe(true);
  expect(decides.test('const filter = "running";')).toBe(false);
});
