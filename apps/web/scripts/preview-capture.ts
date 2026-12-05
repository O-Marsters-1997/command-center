import { readFileSync, writeFileSync } from "node:fs";

const base =
  process.env.CC_WEB_URL ?? readFileSync(new URL("../.web-dev-url", import.meta.url), "utf8").trim();
const out = new URL("../src/api/preview/fixtures.json", import.meta.url);
const limit = 400;

const pageRoute =
  /^\/(tickets|factory|activity|insights|repos|launch)?$|^\/f\/[^/?]+(\/graph|\/board|\/waves|\/launch)?$|^\/s\/[^/]+\/[^/]+\/\d+(\/changes)?$|^\/repos\/[^/?]+\/[^/?]+$/;

const viewsOf = (page: string) => {
  if (page === "/") return ["/home"];
  const changes = page.match(/^(\/s\/[^/]+\/[^/]+\/\d+)\/changes$/);
  if (changes) return [page, `${changes[1]}?review=1`];
  const launch = page.match(/^\/f\/([^/]+)\/launch$/);
  if (launch) return [`/launch/candidates?feature=${launch[1]}`];
  return [page.replace(/^(\/f\/[^/]+)\/(graph|board|waves)$/, "$1")];
};

const views: Record<string, unknown> = {};
const queued = new Set<string>();
const queue: string[] = [];
const enqueue = (path: string) => {
  if (queued.has(path)) return;
  queued.add(path);
  queue.push(path);
};
const enqueuePage = (page: string) => {
  viewsOf(page).forEach(enqueue);
  enqueue(`/rail?${new URLSearchParams({ current: page })}`);
  enqueue(`/palette?${new URLSearchParams({ current: page })}`);
};

function collect(value: unknown) {
  if (typeof value === "string") {
    if (!value.startsWith("/") || /\s/.test(value) || value.length > 200) return;
    if (value.includes("?") && !value.startsWith("/api/")) return;
    if (pageRoute.test(value)) enqueuePage(value);
    else enqueue(value.replace(/^\/api(?=\/)/, ""));
  } else if (Array.isArray(value)) value.forEach(collect);
  else if (value && typeof value === "object") Object.values(value).forEach(collect);
}

for (const page of ["/", "/tickets", "/factory", "/activity", "/insights", "/repos", "/launch"]) enqueuePage(page);
for (const view of ["/activity/tray", "/memory", "/keymap"]) enqueue(view);

while (queue.length > 0 && Object.keys(views).length < limit) {
  const path = queue.shift() as string;
  const res = await fetch(new URL(`/api${path}`, base), { signal: AbortSignal.timeout(5000) }).catch(() => undefined);
  if (!res?.ok || !res.headers.get("content-type")?.includes("application/json")) {
    await res?.body?.cancel();
    continue;
  }
  const body = await res.json();
  views[path] = body;
  collect(body);
}

const demoNow = (views["/home"] as { observe: { stamp: string } }).observe.stamp;
writeFileSync(out, `${JSON.stringify({ captured_at: demoNow, views }, null, 1)}\n`);
console.log(`preview-capture: ${Object.keys(views).length} views from ${base}`);
