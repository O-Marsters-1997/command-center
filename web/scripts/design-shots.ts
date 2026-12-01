import { existsSync, mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { basename, join, resolve } from "node:path";
import { chromium } from "@playwright/test";

const root = resolve(import.meta.dir, "../..");
const designDir = join(root, "design");
const base = process.env.CC_WEB_URL ?? readFileSync(join(root, "web/.web-dev-url"), "utf8").trim();
const widths = [1440, 390];

const prototypeDir = (() => {
  const front = /^---\n([\s\S]*?)\n---/.exec(readFileSync(join(root, "DESIGN.md"), "utf8"));
  const path = /^prototype:\s*(.+)$/m.exec(front?.[1] ?? "")?.[1]?.trim();
  return path ? resolve(root, path) : undefined;
})();

const manifestPath = join(designDir, "manifest");
const pairs = existsSync(manifestPath)
  ? readFileSync(manifestPath, "utf8")
      .split("\n")
      .map((line) => line.trim())
      .filter((line) => line !== "" && !line.startsWith("#"))
      .map((line) => {
        const [route = "", file = ""] = line.split(/\s+/);
        return { route, file };
      })
  : [];

const shots = join(designDir, "shots");
const baselines = join(designDir, "baselines");
mkdirSync(shots, { recursive: true });
mkdirSync(baselines, { recursive: true });

const slug = (route: string) => route.replace(/[^a-z0-9]+/gi, "-").replace(/^-|-$/g, "") || "home";

const browser = await chromium.launch();
const rows: string[] = [];
for (const { route, file } of pairs) {
  for (const width of widths) {
    const page = await browser.newPage({ viewport: { width, height: 900 } });
    const name = `${slug(route)}-${width}`;
    await page.goto(new URL(route, base).href, { waitUntil: "load" });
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
      `<h2>${route} at ${width}</h2><div style="display:flex;gap:1rem;align-items:flex-start">` +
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
