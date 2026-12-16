import { readFileSync } from "node:fs";
import { chromium } from "@playwright/test";
import { diagnosticLines } from "./diagnostics";

const route = process.argv[2] ?? "/";
const base =
  process.env.CC_WEB_URL ?? readFileSync(new URL("../.web-dev-url", import.meta.url), "utf8").trim();

const browser = await chromium.launch();
const page = await browser.newPage();
const seen: string[] = [];
page.on("console", (m) => seen.push(m.text()));
page.on("pageerror", (e) => seen.push(String(e)));

const endpoint = new URL("/__solid/diagnostics", base).href;
const call = async (method: string) => (await page.request.post(endpoint, { data: { method } })).text();

const settle = async () => {
  await page.waitForSelector("#rail-body, [data-route=settings]", { state: "attached" });
  await page.waitForTimeout(500);
};

const navigate = async (to: string) => {
  await page.evaluate((path) => {
    history.pushState({}, "", path);
    dispatchEvent(new PopStateEvent("popstate"));
  }, to);
  await settle();
};

await page.goto(new URL(route, base).href, { waitUntil: "load" });
await settle();
await call("begin");
await navigate("/");
await navigate(route);
console.log(`${route} costs:`, await call("costs"));
await call("end");
await browser.close();

const bad = diagnosticLines(seen);
if (bad.length > 0) {
  console.error(bad.join("\n"));
  process.exit(1);
}
console.log(`${route}: no diagnostics`);
