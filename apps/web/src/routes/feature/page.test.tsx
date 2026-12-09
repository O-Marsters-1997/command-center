import { memoryHistory } from "@solidjs/router";
import { cleanup, render } from "@solidjs/testing-library";
import { afterEach, expect, test, vi } from "vitest";
import { createApp } from "../../app.tsx";
import { interact } from "../../test/diagnostics.ts";
import { emptyRail, stubApi } from "../../test/rail-fixture.ts";

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

const board = {
  feature_scope: "health",
  project_scope: "acme",
  sub: "1 of 2 merged",
  pct: 50,
  wave_line: "Wave 1 of 1",
  ticket_count: 2,
  wave_count: 1,
  launch_count: 1,
  launched: null,
  groups: [],
  sections: [],
  columns: [{ key: "ready", glyph: "ready", stat: "ready", title: "Ready", rows: [], empty: "Nothing ready to launch." }],
  facts: [{ label: "Spent", value: "$6.12" }],
  waves: [],
  tray: { glyph: "done", in_progress: [], recent: [] },
  features: [
    {
      name: "health",
      path: "/f/health",
      line: "1 of 2 merged",
      pct: 50,
      running: "",
    },
    {
      name: "billing",
      path: "/f/billing",
      line: "0 of 3 merged",
      pct: 0,
      running: "",
    },
  ],
  recent: [
    {
      glyph: "running",
      text: "web#12 re-run: queued",
      at: { age: "1m", stamp: "2026-10-05T12:00:00Z" },
    },
  ],
};

async function open(path: string) {
  vi.stubGlobal(
    "fetch",
    stubApi({
      "/api/keymap": [],
      "/api/rail": emptyRail,
      "/api/activity/tray": { glyph: "done", in_progress: [], recent: [] },
      "/api/f/health": board,
    }),
  );
  const { container } = render(() => {
    const App = createApp(memoryHistory(path));
    return <App />;
  });
  await interact("load the feature page", async () => {
    await vi.waitFor(() => expect(container.querySelector("[data-route=feature] h1")).not.toBeNull());
  });
  return container;
}

test("opens on the graph with the Recent list under it", async () => {
  const page = await open("/f/health");

  expect(page.querySelector("nav[aria-label='feature views'] [aria-current=page]")?.textContent).toBe(
    "Graph",
  );
  expect(page.querySelector("[data-recent]")?.textContent).toContain("web#12 re-run: queued");
  expect(page.querySelector("section[aria-labelledby=h-recent] a")?.getAttribute("href")).toBe("/activity");
  expect(page.querySelector("[data-part=fh-facts]")?.textContent).toContain("$6.12 spent");
});

test("the board view shows every column, an empty one with its copy, and the Recent list", async () => {
  const page = await open("/f/health/board");

  expect(page.querySelector("nav[aria-label='feature views'] [aria-current=page]")?.textContent).toBe(
    "Board",
  );
  expect(page.querySelector("[data-section=ready]")?.textContent).toContain("Nothing ready to launch.");
  expect(page.querySelector("[data-recent]")).not.toBeNull();
});

test("the bar shows the project, the merged count, progress and Launch as the primary action", async () => {
  const page = await open("/f/health");

  expect(page.querySelector("header")?.textContent).toContain("acme");
  expect(page.querySelector("header")?.textContent).toContain("1 of 2 merged");
  expect(page.querySelector("header")?.textContent).toContain("Wave 1 of 1");
  expect(page.querySelector("header [role=meter]")?.getAttribute("aria-valuenow")).toBe("50");
  expect(page.querySelector("header a[href='/f/health/launch']")?.textContent).toBe("Launch · 1C");
});
