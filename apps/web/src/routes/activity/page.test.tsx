import { memoryHistory } from "@solidjs/router";
import { flush } from "solid-js";
import { cleanup, render } from "@solidjs/testing-library";
import { afterEach, expect, test, vi } from "vitest";
import { createApp } from "../../app.tsx";
import { startClock } from "../../primitives/clock.ts";
import type { ActivityPage, Tray } from "@cc/wire/view.ts";
import { interact } from "../../test/diagnostics.ts";

const stamp = new Date(Date.now() - 30_000).toISOString();

const tray: Tray = {
  glyph: "running",
  in_progress: [
    {
      id: 7,
      ticket: "https://github.com/acme/cc/issues/1",
      verb: "kill",
      action: "kill",
      ref: "cc#1",
      phase: "held",
      glyph: "running",
      since: { stamp },
      undo_until: new Date(Date.now() + 60_000).toISOString(),
      auto: false,
      path: "/s/acme/cc/1",
      title: "A ticket",
      detail: "Queued now ago",
      trail: [],
      withdraw: {
        title: "Withdraw the kill for cc#1?",
        body: "The action has not run yet.",
        risk: [{ label: "Ticket", value: "cc#1" }],
        action: "Withdraw",
      },
    },
  ],
  recent: [],
};

const page = {
  tray,
  params: { query: "", outcome: "", verb: "", project: "", feature: "", range: "", page: 1 },
  days: [
    {
      key: "2026-11-30",
      label: "Today",
      counts: { failed: 1 },
      tallies: [{ label: "Failed", value: "failed", glyph: "failed", count: 1, current: false }],
      rows: [
        {
          id: 4,
          queued: stamp,
          glyph: "failed",
          action: "re-run",
          auto: true,
          ref: "cc#1",
          title: "A ticket",
          feature: "feat-a",
          outcome: "failed",
          outcome_label: "Failed",
          feature_path: "/f/feat-a",
          detail: "refused: dirty worktree",
          duration: "26s",
          trail: [{ phase: "queued", outcome: "", offset: "+0s" }],
          session: "/s/acme/cc/1",
          peak_note: "",
          peak_heavy: false,
        },
      ],
    },
  ],
  tabs: [{ label: "All", value: "", glyph: "pending", count: 1, current: true }],
  verbs: ["re-run"],
  features: ["feat-a"],
  projects: [],
  total: 1,
  page: 1,
  pages: 1,
  first: 1,
  last: 1,
  newer_path: "",
  older_path: "",
  clear_path: "/activity",
  filtered: false,
  sub: "What was asked.",
  search_placeholder: "Search",
  ranges: [{ value: "7d", label: "7 days" }],
  older_note: "Showing 1 of 1.",
  progress: { title: "In progress", count: 1, empty: "Nothing in progress." },
  empty: null,
  read_error: "",
} as unknown as ActivityPage;

const fetchMock = vi.fn(async (url: string) => {
  const body = url.startsWith("/api/activity/tray") ? tray : url.startsWith("/api/activity") ? page : [];
  return Response.json(body, { headers: { ETag: `"${url}"` } });
});

afterEach(() => {
  cleanup();
  vi.useRealTimers();
  vi.unstubAllGlobals();
  fetchMock.mockClear();
});

async function settle() {
  await vi.advanceTimersByTimeAsync(0);
  flush();
}

test("the activity page renders its rows and the tray ages follow the clock without a refetch", async () => {
  vi.useFakeTimers({ toFake: ["setInterval", "clearInterval", "Date", "setTimeout", "clearTimeout"] });
  vi.stubGlobal("fetch", fetchMock);
  const stop = startClock(15_000);
  const App = createApp(memoryHistory("/activity"));
  const { container } = render(() => <App />);
  await settle();

  expect(container.querySelector("#act-4")?.textContent).toContain("refused: dirty worktree");
  expect(container.querySelector("#act-4 a[href='/s/acme/cc/1']")).not.toBeNull();
  const button = container.querySelector<HTMLButtonElement>("#activity-button");
  expect(button?.getAttribute("aria-label")).toBe("Activity, 1 in progress");
  button?.click();
  await settle();
  const item = () => document.querySelector("#activity-tray-body li")?.textContent ?? "";
  expect(item()).toContain("held · now");
  const fetched = fetchMock.mock.calls.length;

  await interact("the clock ticks", async () => {
    await vi.advanceTimersByTimeAsync(120_000);
    flush();
  });

  expect(item()).toContain("held · 2m");
  expect(fetchMock.mock.calls.length).toBe(fetched);
  stop();
});

test("withdrawing an in-progress intent asks first, then posts the undo", async () => {
  vi.useFakeTimers({ toFake: ["setInterval", "clearInterval", "Date", "setTimeout", "clearTimeout"] });
  vi.stubGlobal("fetch", fetchMock);
  const App = createApp(memoryHistory("/activity"));
  const { container } = render(() => <App />);
  await settle();

  container.querySelector<HTMLButtonElement>("#in-progress button")?.click();
  await settle();
  expect(fetchMock.mock.calls.some(([url]) => url === "/api/verb/undo")).toBe(false);
  [...document.querySelectorAll<HTMLButtonElement>("[role=alertdialog] button")]
    .find((b) => b.textContent === "Withdraw")
    ?.click();
  await settle();

  expect(fetchMock.mock.calls.some(([url]) => url === "/api/verb/undo")).toBe(true);
});
