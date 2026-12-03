import { cpSync, existsSync, lstatSync, mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { join, resolve } from "node:path";
import { type Page, chromium } from "@playwright/test";

const root = resolve(import.meta.dir, "../../..");
const prototype = join(root, "design/prototype");
if (!lstatSync(prototype, { throwIfNoEntry: false })?.isSymbolicLink()) {
  throw new Error("prototype-capture: design/prototype is not linked; run just prototype-link");
}
const urlFrom = (env: string, file: string) => {
  const path = join(root, file);
  return process.env[env] ?? (existsSync(path) ? readFileSync(path, "utf8").trim() : undefined);
};
const appUrl = urlFrom("CC_WEB_URL", "apps/web/.web-dev-url");
const storybookUrl = urlFrom("CC_STORYBOOK_URL", "packages/ui/.storybook-url");
if (!appUrl && !storybookUrl) {
  throw new Error("prototype-capture: run just web-dev for routes, just storybook for components, or both");
}

const out = join(prototype, "snapshots");
mkdirSync(join(out, "components"), { recursive: true });
cpSync(join(root, "apps/web/public/fonts"), join(out, "assets/fonts"), { recursive: true });
const fonts = (html: string, prefix: string) => html.replaceAll("/assets/fonts/", `${prefix}assets/fonts/`);
const slug = (route: string) => route.replace(/[^a-z0-9]+/gi, "-").replace(/^-|-$/g, "") || "home";
const escape = (s: string) =>
  s.replace(/[&<>"]/g, (c) => `&${{ "&": "amp", "<": "lt", ">": "gt", '"': "quot" }[c]};`);

const open = async (page: Page, url: string) => {
  try {
    await page.goto(url, { waitUntil: "load" });
  } catch (err) {
    throw new Error(`prototype-capture: cannot reach ${url}; its server may have stopped: ${err}`);
  }
};

const browser = await chromium.launch();
const page = await browser.newPage({ viewport: { width: 1440, height: 900 } });

if (appUrl) {
  const routes = readFileSync(join(root, "design/manifest"), "utf8")
    .split("\n")
    .map((line) => line.trim().split(/\s+/)[0] ?? "")
    .filter((route) => route.startsWith("/"));
  for (const route of routes) {
    await open(page, new URL(route, appUrl).href);
    await page.waitForSelector("#rail-body", { state: "attached" });
    await page.evaluate(() => document.fonts.ready);
    await page.waitForTimeout(500);
    const html = await page.evaluate(() => {
      for (const script of document.querySelectorAll("script")) script.remove();
      return `<!doctype html>\n${document.documentElement.outerHTML}\n`;
    });
    writeFileSync(join(out, `${slug(route)}.html`), fonts(html, ""));
    console.log(`prototype-capture: ${route}`);
  }
}

if (storybookUrl) {
  type Entry = { type: string; id: string; title: string; name: string };
  const squash = (s: string) => s.toLowerCase().replace(/[^a-z0-9]/g, "");
  const whys = new Map<string, string>();
  for (const line of readFileSync(join(root, "COMPONENTS.md"), "utf8").split("\n")) {
    const story = /^- `([^`]+)--[^`]+` \(([^)]+)\): (.*)$/.exec(line);
    if (story) whys.set(`${squash(story[1] ?? "")}|${story[2]}`, story[3] ?? "");
  }
  const index = (await (await fetch(new URL("index.json", storybookUrl))).json()) as {
    entries: Record<string, Entry>;
  };
  const stories = Object.values(index.entries)
    .filter((entry) => entry.type === "story")
    .map((entry) => ({
      component: entry.title,
      id: entry.id,
      name: entry.name,
      why: whys.get(`${squash(entry.title)}|${entry.name}`) ?? "",
    }));

  const styles = new Set<string>();
  const sections: string[] = [];
  const doc = (title: string, css: Iterable<string>, body: string) =>
    `<!doctype html>\n<html lang="en"><head><meta charset="utf-8"><title>${escape(title)}</title>\n` +
    [...css].map((text) => `<style>${text}</style>`).join("\n") +
    `\n<style>body{margin:0;padding:var(--space-8);background:var(--color-canvas)}section{margin-bottom:var(--space-10)}section>p{color:var(--color-muted);margin:0 0 var(--space-3)}</style>` +
    `</head><body>\n${body}\n</body></html>\n`;

  for (const story of stories) {
    await open(
      page,
      new URL(`iframe.html?id=${encodeURIComponent(story.id)}&viewMode=story`, storybookUrl).href,
    );
    await page.waitForTimeout(800);
    const captured = await page.evaluate(() => {
      const chrome = (el: Element) =>
        el.tagName === "SCRIPT" ||
        [...el.classList].some((c) => c.startsWith("sb-")) ||
        el.id.startsWith("storybook-");
      const portals = [...document.body.children].filter((el) => !chrome(el)).map((el) => el.outerHTML);
      return {
        failed: document.body.classList.contains("sb-show-errordisplay"),
        css: [...document.querySelectorAll("style")].map((s) => s.textContent ?? ""),
        html: (document.querySelector("#storybook-root")?.innerHTML ?? "") + portals.join(""),
      };
    });
    if (captured.failed) throw new Error(`prototype-capture: Storybook could not render ${story.id}`);
    const section =
      `<section id="${story.id}" data-component="${escape(story.component)}">` +
      `<h2>${escape(story.component)} / ${escape(story.name)}</h2>` +
      (story.why ? `<p>${escape(story.why)}</p>` : "") +
      `<div>${captured.html}</div></section>`;
    for (const text of captured.css) styles.add(text);
    sections.push(section);
    writeFileSync(
      join(out, "components", `${story.id}.html`),
      fonts(doc(`${story.component} / ${story.name}`, captured.css, section), "../"),
    );
    console.log(`prototype-capture: story ${story.id}`);
  }
  writeFileSync(
    join(out, "components.html"),
    fonts(doc("Signal components", styles, sections.join("\n")), ""),
  );
  console.log(`prototype-capture: ${stories.length} stories -> snapshots/components.html`);
}
await browser.close();
