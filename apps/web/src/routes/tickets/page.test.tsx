import { memoryHistory } from "@solidjs/router";
import { render } from "@solidjs/testing-library";
import { afterEach, expect, test, vi } from "vitest";
import { createApp } from "../../app.tsx";
import { interact } from "../../test/diagnostics.ts";
import { emptyRail, stubApi } from "../../test/rail-fixture.ts";

afterEach(() => vi.unstubAllGlobals());

const row = (over: object) => ({
  url: "https://github.com/acme/web/issues/1",
  ref: "#1",
  repo: "acme/web",
  feature: "project:auth",
  feature_title: "auth",
  project: "acme",
  title: "First",
  glyph: "ready",
  label: "Ready to launch",
  detail: "",
  alive: false,
  queued: false,
  protected: [],
  locked_behind: 0,
  checks_passed: 0,
  checks_total: 0,
  pr_number: 0,
  elapsed: "",
  spend_pct_week: 0,
  spend_tokens: 0,
  selectable: true,
  armed: false,
  session_path: "/s/acme/web/1",
  buttons: [],
  ...over,
});

const board = {
  context: "feature",
  open_count: 2,
  feature_count: 1,
  project_count: 1,
  ticket_count: 2,
  repo_scope: "",
  copy: {
    title: "Tickets",
    subtitle: "2 open across 1 feature",
    search_placeholder: "Filter by title, ref, feature or repo",
    group_label: "Group by",
    empty_text: "No tickets match this view.",
    select_all: "Select all",
    clear_selection: "Clear",
  },
  tabs: [
    { key: "", title: "All", path: "/tickets", count: 2, current: true },
    { key: "blocked", title: "Blocked", path: "/tickets?filter=blocked", count: 1, current: false },
  ],
  sections: [
    { key: "ready", title: "Ready to launch", rows: [row({})] },
    {
      key: "blocked",
      title: "Blocked",
      rows: [row({ url: "https://github.com/acme/web/issues/2", ref: "#2", title: "", glyph: "blocked", armed: true, locked_behind: 1 })],
    },
  ],
};

async function open(body: object) {
  vi.stubGlobal(
    "fetch",
    stubApi({
      "/api/keymap": [],
      "/api/rail": emptyRail,
      "/api/activity/tray": { glyph: "done", in_progress: [], recent: [] },
      "/api/tickets": body,
      "/api/launch/preview": { summary: "Launches 1 now", button: "Launch 1 now", warn: "", picks: [], then: [] },
    }),
  );
  const { container } = render(() => {
    const App = createApp(memoryHistory("/tickets"));
    return <App />;
  });
  await interact("load the tickets page", async () => {
    await vi.waitFor(() => expect(container.querySelector("#board")).not.toBeNull());
  });
  return container;
}

test("renders the purpose line, filter tabs and a row per ticket", async () => {
  const page = await open(board);

  expect(page.querySelector("h1 + p")?.textContent).toBe("2 open across 1 feature");
  expect(page.querySelector("nav[aria-label='ticket filters'] a[aria-current=page]")?.getAttribute("href")).toBe("/tickets");
  expect([...page.querySelectorAll("section[data-section]")].map((s) => s.getAttribute("data-section"))).toEqual([
    "ready",
    "blocked",
  ]);
  const rows = [...page.querySelectorAll("a[data-ref]")];
  expect(rows.map((r) => r.getAttribute("href"))).toEqual(["/s/acme/web/1", "/s/acme/web/1"]);
  expect(rows[1]?.textContent).toContain("untitled");
  expect(rows[1]?.closest("[data-row]")?.textContent).toContain("Locks 1 ticket.");
  expect(page.querySelectorAll("[data-armed]").length).toBe(1);
});

test("selecting a row shows the server's bulk bar label and launch link", async () => {
  const page = await open(board);
  expect(page.querySelector("#select-bar")).toBeNull();

  await interact("tick the first row", async () => {
    page.querySelector<HTMLInputElement>("[data-row] input[type=checkbox]")?.click();
    await vi.waitFor(() => expect(page.querySelector("[data-select-launch]")?.textContent).toBe("Launch 1 now"));
  });

  expect(page.querySelector("#select-bar")?.textContent).toContain("Launches 1 now");
  expect(page.querySelector("[data-select-launch]")?.getAttribute("href")).toBe(
    "/launch?ticket=https%3A%2F%2Fgithub.com%2Facme%2Fweb%2Fissues%2F1",
  );
});

test("search narrows the rows", async () => {
  const page = await open(board);

  await interact("search for first", async () => {
    const input = page.querySelector<HTMLInputElement>("input[type=search]");
    if (!input) throw new Error("no search field");
    input.value = "first";
    input.dispatchEvent(new InputEvent("input", { bubbles: true }));
    await vi.waitFor(() => expect(page.querySelectorAll("a[data-ref]").length).toBe(1));
  });
});

test("groups by feature when asked", async () => {
  const page = await open(board);

  await interact("group by feature", async () => {
    page.querySelector<HTMLElement>("[aria-label='group by'] button:last-child")?.click();
    await vi.waitFor(() =>
      expect([...page.querySelectorAll("section[data-section]")].map((s) => s.getAttribute("data-section"))).toEqual([
        "project:auth",
      ]),
    );
  });
});

test("says so when no ticket matches the view", async () => {
  const page = await open({ ...board, sections: [] });

  expect(page.querySelector("#board")?.textContent).toContain("No tickets match this view.");
});

const ledgerRow = {
  ref: "#2",
  path: "/s/acme/web/2",
  title: "Merged one",
  glyph: "done",
  outcome: "Merged",
  facts: "1h 40m launch to merge · 1 run",
  feature_title: "alpha",
  repo: "acme/web",
  spend: { pct: "3.0%", usd: "$1.50", estimated: false, calibrating: false },
  age: { stamp: "2026-12-07T13:00:00Z" },
};

const scopeTab = (label: string, path: string, current: boolean) => ({
  label,
  path,
  count: 0,
  current,
  mark: { name: "" },
});

test("the done tab lists the ledger under its summary with a pager", async () => {
  const page = await open({
    ...board,
    sections: [],
    done_link: null,
    done: {
      summary: "1 merged · $1.50 · median 1h 40m launch to merge",
      rows: [ledgerRow],
      ranges: [scopeTab("30d", "/tickets?filter=done", true), scopeTab("All time", "/tickets?filter=done&range=all", false)],
      features: [scopeTab("All features", "/tickets?filter=done", true)],
      pager: { line: "1–1 of 1", newer: "", older: "" },
    },
  });

  expect(page.querySelector("[data-done-summary]")?.textContent).toBe("1 merged · $1.50 · median 1h 40m launch to merge");
  expect(page.querySelector("a[data-ref='#2']")?.getAttribute("href")).toBe("/s/acme/web/2");
  expect(page.querySelector("section[aria-label='done tickets'] nav")?.textContent).toContain("1–1 of 1");
});

test("All open ends in a link to the done tab", async () => {
  const page = await open({
    ...board,
    done_link: { title: "2 done tickets", meta: "Last settled 1h ago · Closed one", path: "/tickets?filter=done" },
  });

  expect(page.querySelector("[data-done-link]")?.getAttribute("href")).toBe("/tickets?filter=done");
});
