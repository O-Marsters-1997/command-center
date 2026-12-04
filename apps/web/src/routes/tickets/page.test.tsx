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
  project_hue: 1,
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
  ...over,
});

const board = {
  context: "feature",
  open_count: 2,
  feature_count: 1,
  project_count: 1,
  ticket_count: 2,
  repo_scope: "",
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

  expect(page.querySelector("h1 + p")?.textContent).toBe("2 open across 1 feature in 1 project.");
  expect(page.querySelector("nav[aria-label='ticket filters'] a[aria-current=page]")?.getAttribute("href")).toBe("/tickets");
  expect([...page.querySelectorAll("section[data-section]")].map((s) => s.getAttribute("data-section"))).toEqual([
    "ready",
    "blocked",
  ]);
  const rows = [...page.querySelectorAll("a[data-ref]")];
  expect(rows.map((r) => r.getAttribute("href"))).toEqual(["/s/acme/web/1", "/s/acme/web/1"]);
  expect(rows[1]?.textContent).toContain("untitled");
  expect(rows[1]?.textContent).toContain("Locks 1 ticket.");
  expect(page.querySelectorAll("input[data-select][data-armed]").length).toBe(1);
});

test("says so when no ticket matches the view", async () => {
  const page = await open({ ...board, sections: [] });

  expect(page.querySelector("#board")?.textContent).toContain("No tickets match this view.");
});
