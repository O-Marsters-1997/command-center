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

async function mount(shown: SessionPage = page) {
  vi.stubGlobal(
    "fetch",
    stubApi({
      "/api/keymap": [],
      "/api/rail": emptyRail,
      "/api/activity/tray": { glyph: "done", in_progress: [], recent: [] },
      "/api/s/acme/api/5": shown,
    }),
  );
  const App = createApp(memoryHistory("/s/acme/api/5"));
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
  expect(card?.textContent).toContain("1m 30s · 3 tool calls");
  expect(card?.querySelector("a")?.textContent).toBe("#9");
  const marks = [...container.querySelectorAll("article div")].filter((el) => /^Run \d$/.test(el.textContent ?? ""));
  expect(marks.map((el) => el.textContent)).toEqual(["Run 2"]);
  expect(container.querySelector("[data-queued]")?.textContent).toContain("Also add a test");
  expect(container.querySelector("section[aria-label='Needs you'] h2")?.textContent).toBe(page.card?.title);
});

test("a finished run folds into its result card until it is shown", async () => {
  const { container, getByRole } = await mount();
  expect(container.querySelector("details.group\\/tg")).toBeNull();

  await interact("show the first run", async () => {
    getByRole("button", { name: "Show run" }).click();
    flush();
  });

  expect(container.querySelector("details.group\\/tg summary")?.textContent).toContain("Read 2 files, edited 1 file");
  expect(getByRole("button", { name: "Hide run" }).getAttribute("aria-expanded")).toBe("true");
});

test("the details panel lists the figures, checks, runs and tool calls", async () => {
  const shown: SessionPage = {
    ...page,
    row: { ...page.row, checks_passed: 1, checks_total: 2, checks: [{ ...page.row.checks[0], name: "lint", conclusion: "failed", elapsed: "12s" } as SessionPage["row"]["checks"][number]] },
    insights: {
      ...page.insights,
      figures: [{ label: "Tool calls", value: "7" }],
      tools: [{ name: "Read", calls: 7, pct: 100 }],
      runs: [{ id: 3, step: "implement", start: "now", duration: "1m", tokens: "9k", cost: "", outcome: "", tool_calls: 7, mix: "" }],
    },
  };
  const { container } = await mount(shown);
  const panel = container.querySelector("#details-panel");

  expect(panel?.querySelector("dl[aria-label='Session figures']")?.textContent).toContain("Tool calls7");
  expect(panel?.querySelector("section[aria-label='Checks']")?.textContent).toContain("lint");
  expect(panel?.querySelector("section[aria-label='Runs'] a")?.textContent).toBe("implement");
  expect(panel?.querySelector("section[aria-label='Tool calls by kind']")?.textContent).toContain("Read");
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
