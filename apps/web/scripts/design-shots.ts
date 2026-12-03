import { existsSync, mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { basename, join, resolve } from "node:path";
import { chromium } from "@playwright/test";

const root = resolve(import.meta.dir, "../../..");
const designDir = join(root, "design");
const urlFrom = (env: string, file: string, hint: string) => {
  const path = join(root, file);
  const url = process.env[env] ?? (existsSync(path) ? readFileSync(path, "utf8").trim() : "");
  if (!url) throw new Error(`design-shots: ${env} is unset and ${file} is missing; ${hint}`);
  return url;
};
type Target = { kind: "route"; route: string } | { kind: "story"; id: string };
type ManifestEntry = { target: Target; file: string };
const widths = [1440, 390];

const prototypeDir = (() => {
  const front = /^---\n([\s\S]*?)\n---/.exec(readFileSync(join(root, "DESIGN.md"), "utf8"));
  const path = /^prototype:\s*(.+)$/m.exec(front?.[1] ?? "")?.[1]?.trim();
  return path ? resolve(root, path) : undefined;
})();

const manifestPath = join(designDir, "manifest");
const pairs: ManifestEntry[] = existsSync(manifestPath)
  ? readFileSync(manifestPath, "utf8")
      .split("\n")
      .map((line) => line.trim())
      .filter((line) => line !== "" && !line.startsWith("#"))
      .map((line) => {
        const [key = "", file = ""] = line.split(/\s+/);
        const target: Target = key.startsWith("story:")
          ? { kind: "story", id: key.slice("story:".length) }
          : { kind: "route", route: key };
        return { target, file };
      })
  : [];

const shots = join(designDir, "shots");
const baselines = join(designDir, "baselines");
mkdirSync(shots, { recursive: true });
mkdirSync(baselines, { recursive: true });

const slug = (route: string) => route.replace(/[^a-z0-9]+/gi, "-").replace(/^-|-$/g, "") || "home";
const label = (t: Target) => (t.kind === "route" ? t.route : `story:${t.id}`);
const nameOf = (t: Target) => (t.kind === "route" ? slug(t.route) : `story-${slug(t.id)}`);
const urlOf = (t: Target) =>
  t.kind === "route"
    ? new URL(t.route, urlFrom("CC_WEB_URL", "apps/web/.web-dev-url", "run just web-dev")).href
    : new URL(
        `iframe.html?id=${encodeURIComponent(t.id)}&viewMode=story`,
        urlFrom("CC_STORYBOOK_URL", "packages/ui/.storybook-url", "run just storybook"),
      ).href;

const urls = pairs.map(({ target }) => urlOf(target));
const browser = await chromium.launch();
const rows: string[] = [];
for (const [i, { target, file }] of pairs.entries()) {
  const url = urls[i] ?? "";
  for (const width of widths) {
    const page = await browser.newPage({ viewport: { width, height: 900 } });
    const name = `${nameOf(target)}-${width}`;
    try {
      await page.goto(url, { waitUntil: "load" });
    } catch (err) {
      await browser.close();
      throw new Error(
        `design-shots: cannot reach ${url} (CC_STORYBOOK_URL or CC_WEB_URL may be stale); run just storybook or just web-dev: ${err instanceof Error ? err.message : err}`,
      );
    }
    if (target.kind === "story" && (await page.evaluate(() => document.body.classList.contains("sb-show-errordisplay")))) {
      await browser.close();
      throw new Error(`design-shots: Storybook has no story "${target.id}" (${url})`);
    }
    await page.evaluate(() => document.fonts.ready);
    await page.waitForTimeout(500);
    await page.screenshot({ path: join(baselines, `${name}.png`), fullPage: true });
    let proto = "";
    if (prototypeDir && file) {
      await page.goto(`file://${join(prototypeDir, file)}`, { waitUntil: "load" });
      proto = `${name}-prototype.png`;
      await page.screenshot({ path: join(shots, proto), fullPage: true });
    }
    await page.close();
    rows.push(
      `<h2>${label(target)} at ${width}</h2><div style="display:flex;gap:1rem;align-items:flex-start">` +
        `<figure><figcaption>app</figcaption><img src="../baselines/${name}.png" width="${Math.min(width, 700)}"></figure>` +
        (proto
          ? `<figure><figcaption>prototype (${basename(file)})</figcaption><img src="${proto}" width="${Math.min(width, 700)}"></figure>`
          : "") +
        "</div>",
    );
  }
}
await browser.close();

const report = join(shots, "report.html");
writeFileSync(
  report,
  `<!doctype html><meta charset="utf-8"><title>design shots</title>${rows.join("") || "<p>No pairs in design/manifest.</p>"}`,
);
console.log(`design-shots: ${pairs.length} pairs, report ${report}`);
