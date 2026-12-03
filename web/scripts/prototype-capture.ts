import { cpSync, lstatSync, mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { join, resolve } from "node:path";
import { chromium } from "@playwright/test";

const root = resolve(import.meta.dir, "../..");
const prototype = join(root, "design/prototype");
if (!lstatSync(prototype, { throwIfNoEntry: false })?.isSymbolicLink()) {
  throw new Error("prototype-capture: design/prototype is not linked; run just prototype-link");
}
const base = process.env.CC_WEB_URL ?? readFileSync(join(root, "web/.web-dev-url"), "utf8").trim();
const routes = readFileSync(join(root, "design/manifest"), "utf8")
  .split("\n")
  .map((line) => line.trim().split(/\s+/)[0] ?? "")
  .filter((route) => route.startsWith("/"));
const slug = (route: string) => route.replace(/[^a-z0-9]+/gi, "-").replace(/^-|-$/g, "") || "home";

const out = join(prototype, "snapshots");
mkdirSync(out, { recursive: true });
cpSync(join(root, "internal/web/assets/fonts"), join(out, "assets/fonts"), { recursive: true });

const browser = await chromium.launch();
const page = await browser.newPage({ viewport: { width: 1440, height: 900 } });
for (const route of routes) {
  await page.goto(new URL(route, base).href, { waitUntil: "load" });
  await page.waitForSelector("#rail-body", { state: "attached" });
  await page.evaluate(() => document.fonts.ready);
  await page.waitForTimeout(500);
  const html = await page.evaluate(() => {
    for (const script of document.querySelectorAll("script")) script.remove();
    return `<!doctype html>\n${document.documentElement.outerHTML}\n`;
  });
  const file = join(out, `${slug(route)}.html`);
  writeFileSync(file, html.replaceAll("/assets/fonts/", "assets/fonts/"));
  console.log(`prototype-capture: ${route} -> ${file}`);
}
await browser.close();
