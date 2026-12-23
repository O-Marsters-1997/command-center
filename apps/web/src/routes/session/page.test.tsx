import { memoryHistory } from "@solidjs/router";
import { cleanup, fireEvent, render, screen } from "@solidjs/testing-library";
import { flush } from "solid-js";
import { afterEach, expect, test, vi } from "vitest";
import { createApp } from "../../app.tsx";
import { interact } from "../../test/diagnostics.ts";
import { emptyRail, stubApi } from "../../test/rail-fixture.ts";
import fixture from "./testdata/session.json";
import type { SessionPage } from "@cc/wire/view.ts";

const page = fixture as unknown as SessionPage;
const kobalteMenuItemCollectionRelay = "EFFECT_WRITES_OWN_SOURCE";

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

async function mount(shown: SessionPage = page, path = "/s/acme/api/5") {
  vi.stubGlobal(
    "fetch",
    stubApi({
      "/api/keymap": [],
      "/api/rail": emptyRail,
      "/api/activity/tray": { glyph: "done", in_progress: [], recent: [] },
      "/api/s/acme/api/5": shown,
    }),
  );
  const App = createApp(memoryHistory(path));
  const view = render(() => <App />);
  await new Promise((r) => setTimeout(r, 0));
  flush();
  return view;
}

test("the session reads as a conversation under one header bar", async () => {
  const { container } = await mount();
  const article = container.querySelector("article.session");

  expect(article?.querySelector("header h1")?.textContent).toBe(page.row.title);
  expect(article?.querySelector("header .glyph")?.getAttribute("data-glyph")).toBe("attention");
  const card = container.querySelector("section[aria-label='Run 1 result']");
  expect(card?.querySelector("[data-part=header]")?.textContent).toContain("Worked for 1m 30s");
  expect(card?.querySelector("[data-part=foot]")?.textContent).toContain("3 tool calls");
  expect(card?.querySelector("a")?.textContent).toBe("#9");
  expect(container.querySelector("section[aria-label='Run 2 result']")).not.toBeNull();
  expect(container.querySelector("[data-queued]")?.textContent).toContain("Also add a test");
  expect(container.querySelector("section[aria-label='Needs you'] h2")?.textContent).toBe(page.card?.title);
});

const runHeader = (container: HTMLElement) =>
  container.querySelector<HTMLButtonElement>("section[aria-label='Run 1 result'] [data-part=header]");

test("a finished run folds under its Worked-for line until it is shown", async () => {
  const { container } = await mount();
  expect(container.querySelector("details.group\\/tg")).toBeNull();

  await interact("show the first run", async () => {
    runHeader(container)?.click();
    flush();
  });

  expect(container.querySelector("details.group\\/tg summary")?.textContent).toContain("Read 2 files, edited 1 file");
  expect(runHeader(container)?.getAttribute("aria-expanded")).toBe("true");
});

const settledPage = (expired: boolean): SessionPage => ({
  ...page,
  settled: {
    outcome: "Merged",
    pr: "#9",
    pr_path: "https://github.com/acme/api/pull/9",
    launch_to_merge: "2h 00m",
    pushes_to_green: "1",
    spend: { pct: "8.4%", usd: "$4.20", estimated: false, calibrating: false },
    settled: { stamp: "2026-12-04T13:00:00Z" },
  },
  actions: [],
  turns: page.turns.map((t) => ({ ...t, live: false, expired })),
  insights: {
    ...page.insights,
    runs: [{ id: 1, step: "implement", start: "now", duration: "1m", tokens: "9k", spend: null, outcome: "", glyph: "running", run_group: "", tool_calls: 7, mix: "", log_expired: expired }],
  },
});

test("a settled ticket shows its summary, offers no composer and keeps the transcript behind a button", async () => {
  expect(await mount(page).then((v) => v.container.querySelector("textarea"))).not.toBeNull();
  cleanup();
  const { container } = await mount(settledPage(false));

  const summary = container.querySelector("section[aria-label='Settled summary']");
  expect(summary?.textContent).toContain("Merged");
  expect(summary?.textContent).toContain("2h 00m");
  expect(summary?.querySelector("a")?.getAttribute("href")).toBe("https://github.com/acme/api/pull/9");
  expect(container.querySelector("textarea")).toBeNull();
  expect(runHeader(container)?.disabled).toBe(false);
});

test("a composer with no model choices offers no effort choice either", async () => {
  expect((await mount()).queryByRole("button", { name: /effort/i })).not.toBeNull();
  cleanup();
  const { queryByRole } = await mount({ ...page, model: "", models: [], effort: "", efforts: [] });

  expect(queryByRole("button", { name: /model/i })).toBeNull();
  expect(queryByRole("button", { name: /effort/i })).toBeNull();
});

test("a run whose log expired says so instead of offering the transcript", async () => {
  const { container } = await mount(settledPage(true));

  expect(runHeader(container)?.disabled).toBe(true);
  expect(runHeader(container)?.textContent).toContain("transcript expired");
});

test("the details panel lists the figures, checks, runs and tool calls", async () => {
  const shown: SessionPage = {
    ...page,
    row: { ...page.row, checks_passed: 1, checks_total: 2, checks: [{ ...page.row.checks[0], name: "lint", conclusion: "failed", elapsed: "12s" } as SessionPage["row"]["checks"][number]] },
    insights: {
      ...page.insights,
      figures: [{ label: "Tool calls", value: "7" }],
      tools: [{ name: "Read", calls: 7, pct: 100 }],
      runs: [{ id: 3, step: "implement", start: "now", duration: "1m", tokens: "9k", spend: null, outcome: "", glyph: "running", run_group: "", tool_calls: 7, mix: "", log_expired: false }],
    },
  };
  const { container } = await mount(shown);
  const panel = container.querySelector("#details-panel");

  expect(panel?.querySelector("dl[aria-label='Session figures']")?.textContent).toContain("Tool calls7");
  expect(panel?.querySelector("section[aria-label='Checks']")?.textContent).toContain("lint");
  expect(panel?.querySelector("section[aria-label='Runs'] a")?.textContent).toBe("implement");
  expect(panel?.querySelector("section[aria-label='Tool calls by kind']")?.textContent).toContain("Read");
});

test("the checks and runs tables show the server's glyph words and one heading per run", async () => {
  const run = (id: number, glyph: string, run_group: string) => ({
    id, step: `step ${id}`, start: "now", duration: "1m", tokens: "9k", spend: null, outcome: glyph, glyph, run_group,
    tool_calls: 1, mix: "", log_expired: false,
  });
  const shown = {
    ...page,
    row: {
      ...page.row,
      checks: [{ ...page.row.checks[0], name: "lint", glyph: "failed", elapsed: "12s" }],
    },
    insights: {
      ...page.insights,
      runs: [run(1, "done", "Run 1"), run(2, "failed", "Run 1"), run(3, "running", "Run 2")],
    },
  } as unknown as SessionPage;
  let container!: HTMLElement;
  await interact(
    "mount the session with checks and runs",
    async () => {
      container = (await mount(shown)).container;
    },
    { allow: ["FALLBACK_FLASH"] },
  );
  const panel = container.querySelector("#details-panel");

  expect(panel?.querySelector("section[aria-label='Checks'] .glyph")?.getAttribute("data-glyph")).toBe("failed");
  const runs = panel?.querySelector("section[aria-label='Runs']");
  expect([...(runs?.querySelectorAll("tbody .glyph") ?? [])].map((el) => el.getAttribute("data-glyph"))).toEqual([
    "done",
    "failed",
    "running",
  ]);
  expect([...(runs?.querySelectorAll("td[colspan]") ?? [])].map((el) => el.textContent)).toEqual(["Run 1", "Run 2"]);
  expect(runs?.querySelector("th span.sr-only")?.textContent).toBe("State");
});

test("the verbs live behind the actions menu with their reasons", async () => {
  const { getByRole } = await mount();

  await interact(
    "open the session actions",
    async () => {
      fireEvent.pointerDown(getByRole("button", { name: "Session actions" }), { button: 0, pointerType: "mouse" });
      await new Promise((r) => setTimeout(r, 0));
      flush();
    },
    { allow: [kobalteMenuItemCollectionRelay] },
  );

  const items = Object.fromEntries(
    (await screen.findAllByRole("menuitem")).map((el) => [el.textContent, el.getAttribute("aria-disabled")]),
  );
  expect(items).toMatchObject({ Kill: null, "Retry pushnot offered while Blocked": "true" });
});

test("the details panel shows the check word and attempt, PR state, week share, tool calls total and step times", async () => {
  const shown = {
    ...page,
    prurl: "https://github.com/acme/api/pull/9",
    week_share: "6% of the week",
    row: {
      ...page.row,
      pr_state: "Open · draft",
      checks: [{ ...page.row.checks[0], name: "lint", glyph: "done", word: "Passed", attempt_label: "Rerun", elapsed: "12s" }],
      checks_total: 1,
      checks_passed: 1,
    },
    insights: {
      ...page.insights,
      tools: [{ name: "Read", calls: 7, pct: 100 }],
      tool_calls: 7,
      breakdown: { steps: [{ step: "Implement", time: "31m" }] },
    },
  } as unknown as SessionPage;
  const { container } = await mount(shown);
  const panel = container.querySelector("#details-panel");

  expect(panel?.textContent).toContain("Open · draft");
  expect(panel?.textContent).toContain("6% of the week");
  expect(panel?.querySelector("section[aria-label='Checks'] tbody")?.textContent).toContain("PassedlintRerun");
  expect(panel?.querySelector("section[aria-label='Tool calls by kind'] h3")?.textContent).toContain("7");
  expect(panel?.querySelector("ul[aria-label='Step times']")?.textContent).toBe("Implement31m");
});

test("the insights tab shows time by stage, time by step with spend, and the time between steps", async () => {
  const shown = {
    ...page,
    insights_on: true,
    insights: {
      ...page.insights,
      breakdown: {
        stages: [{ label: "Building", time: "50m", width: "100.00" }],
        steps: [
          {
            step: "implement",
            runs: 2,
            time: "35m",
            spend: { pct: "", usd: "$2.50", estimated: false, calibrating: false },
            width: "70.00",
            repeats: [
              {
                cause: "review: findings",
                runs: 1,
                time: "5m",
                spend: { pct: "", usd: "$0.50", estimated: false, calibrating: false },
              },
            ],
          },
        ],
        between_steps: "15m",
        total: "50m",
        note: "",
      },
    },
  } as unknown as SessionPage;
  const { container } = await mount(shown, "/s/acme/api/5?log=insights");
  const tab = container.querySelector("section[aria-label='Ticket insights']");

  expect(tab?.querySelector("ul[aria-label='time by stage']")?.textContent).toContain("Building50m");
  expect(tab?.querySelector("ul[aria-label='time by step']")?.textContent).toMatch(/implement35m .*\$2\.50.*2 runs/);
  expect(tab?.textContent).toContain("Between steps15m");
  const step = tab?.querySelector("ul[aria-label='time by step'] details");
  expect(step?.hasAttribute("open")).toBe(false);
  step?.querySelector("summary")?.click();
  expect(step?.querySelector("ul[aria-label='repeat runs']")?.textContent).toMatch(/review: findings5m .*\$0\.50.*1 run/);
});

test("the details panel lists the timeline's run with its verdict, duration and spend", async () => {
  const { container } = await mount(page);
  const section = container.querySelector("#details-panel section[aria-labelledby='stack-timeline']");

  expect(section?.textContent).toContain("run implement");
  expect(section?.textContent).toContain("passed");
  expect(section?.textContent).toContain("3m0s");
  expect(section?.textContent).toContain("$0.50");
});

test("the session shows the composer's inert buttons, the machine, message times and the diffstat", async () => {
  const ago = new Date(Date.now() - 125 * 60_000).toISOString();
  const [first, ...rest] = page.turns;
  const shown: SessionPage = {
    ...page,
    machine: "studio-1",
    prompt: { text: "Do the thing", lead: "", kept: true, at: ago },
    turns: [{ ...first!, result: { ...first!.result!, diffstat: { added: 12, deleted: 3 } } }, ...rest],
  };
  const changes = {
    ticket: "t",
    files: [{ id: "f0", Path: "src/a.ts", Added: 1, Deleted: 0 }],
    added: 1,
    deleted: 0,
    tree: { name: "", path: "", dirs: [{ name: "src", path: "src", dirs: [], files: [0] }], files: [] },
  };
  vi.stubGlobal(
    "fetch",
    stubApi({
      "/api/keymap": [],
      "/api/rail": emptyRail,
      "/api/activity/tray": { glyph: "done", in_progress: [], recent: [] },
      "/api/s/acme/api/5": shown,
      "/api/s/acme/api/5/changes": changes,
    }),
  );
  const App = createApp(memoryHistory("/s/acme/api/5"));
  const { container, getByRole } = render(() => <App />);
  await new Promise((r) => setTimeout(r, 0));
  flush();

  expect(getByRole("button", { name: "Attach" }).hasAttribute("disabled")).toBe(true);
  expect(container.querySelector("[data-part=where]")?.textContent).toContain("studio-1");
  expect(container.querySelector("[data-component=bubble]")?.textContent).toContain("You · 2h");
  expect(container.querySelector("[data-part=diffstat]")?.textContent).toBe("+12 −3");
});
