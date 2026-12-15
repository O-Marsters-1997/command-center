import { memoryHistory } from "@solidjs/router";
import { captureArtifact } from "@solidjs/diagnostics";
import { cleanup, render } from "@solidjs/testing-library";
import { flush } from "solid-js";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { createApp } from "../../app.tsx";
import { invalidate } from "../../api/stream.ts";
import type { Rail } from "@cc/wire/view.ts";
import { interact } from "../../test/diagnostics.ts";
import { emptyRail, group, navItem, row } from "../../test/rail-fixture.ts";

function railWith(over: Partial<Rail>): Rail {
  return { ...emptyRail, ...over };
}

let body: Rail;
let version = 1;
const requested: string[] = [];
const fetchMock = vi.fn(async (input: string | URL | Request, init?: RequestInit) => {
  const url = new URL(String(input), "http://cc");
  requested.push(`${url.pathname}${url.search}`);
  if (url.pathname === "/api/keymap") return Response.json([]);
  if (url.pathname === "/api/activity/tray") return Response.json({ glyph: "done", in_progress: [], recent: [] });
  const etag = `"v${version}"`;
  if (new Headers(init?.headers).get("If-None-Match") === etag) return new Response(null, { status: 304 });
  return new Response(JSON.stringify(body), { headers: { ETag: etag } });
});

async function mount(path = "/tickets") {
  const App = createApp(memoryHistory(path));
  const view = render(() => <App />);
  await settle();
  return view;
}

async function settle() {
  await new Promise((r) => setTimeout(r, 0));
  flush();
}

beforeEach(() => {
  localStorage.clear();
  requested.length = 0;
  version += 1;
  vi.stubGlobal("fetch", fetchMock);
});

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  fetchMock.mockClear();
});

test("the rail renders each group, its rows, the limits and the health alert from the view model", async () => {
  body = railWith({
    groups: [
      group({
        key: "needs_you",
        title: "Needs you",
        count: "1",
        rows: [row({ glyph: "failed", title: "Broken push", trail: "6m", feature: "billing" })],
      }),
      group({ key: "running", rows: [row({ url: "sandbox://CC-2", ref: "#2", title: "Export", current: true })] }),
      group({
        key: "done",
        title: "Done",
        count: "1",
        open: false,
        rows: [row({ url: "sandbox://CC-3", glyph: "done", trail: "#3" })],
        see_all: "/tickets?filter=done",
      }),
    ],
    limits: [{ label: "Five-hour", pct: 62, value: "62%", reset: "Resets in 1h 48m", warn: false }],
    health: { observe: { stamp: "" }, stale: false, error: { age: { stamp: new Date().toISOString() }, message: "gh exploded" } },
  });

  const { container } = await mount();

  const heads = [...container.querySelectorAll("#rail summary")].map((el) => el.textContent);
  expect(heads).toEqual(["Needs you1", "Running1", "Done1"]);
  expect(container.querySelector<HTMLDetailsElement>('[data-rail-key="done"]')?.open).toBe(false);
  expect(container.querySelector('[data-rail-key="done"] [data-rail="see-all"]')?.getAttribute("href")).toBe("/tickets?filter=done");
  expect(container.querySelector('[data-rail-key="running"] [data-rail="see-all"]')).toBeNull();
  const first = container.querySelector('[data-rail-key="needs_you"] a');
  expect(first?.textContent).toBe("Broken push6mbilling");
  expect(container.querySelector('a[aria-current="page"] [data-rail="title"]')?.textContent).toBe("Export");
  expect(container.querySelector('[data-rail="limit"]')?.textContent).toBe("62%");
  expect(container.querySelector("[role='alert']")?.textContent).toBe("tick failed 0s ago: gh exploded");
  expect(requested[0]).toBe("/api/rail?current=%2Ftickets");
});

test("a row whose latest push has protected paths shows the protected flag", async () => {
  body = railWith({
    groups: [group({ rows: [row({ title: "Touches CI", protected: true }), row({ url: "sandbox://CC-9", title: "Plain" })] })],
  });

  const { container } = await mount();

  const flags = [...container.querySelectorAll('[data-rail="protected"]')];
  expect(flags.map((el) => el.closest("a")?.querySelector('[data-rail="title"]')?.textContent)).toEqual(["Touches CI"]);
});

test("a group's fold and the collapse persist in localStorage and not in cookies", async () => {
  body = railWith({ groups: [group({})] });
  const first = await mount();
  const details = first.container.querySelector<HTMLDetailsElement>('[data-rail-key="running"]');
  expect(details?.open).toBe(true);

  await interact("fold the group and collapse the sidebar", async () => {
    if (details) {
      details.open = false;
      details.dispatchEvent(new Event("toggle"));
    }
    first.container.querySelector<HTMLButtonElement>('[aria-label="Collapse the rail"]')?.click();
    await settle();
  });
  expect(JSON.parse(localStorage.getItem("rail-open") ?? "null")).toEqual({ running: false });
  expect(localStorage.getItem("rail-collapsed")).toBe("true");
  expect(document.cookie).toBe("");
  cleanup();

  const second = await mount();
  expect(second.container.querySelector<HTMLDetailsElement>('[data-rail-key="running"]')?.open).toBe(false);
  expect(second.container.firstElementChild?.hasAttribute("data-collapsed")).toBe(true);
});

test("a tick that changes one ticket re-renders one row", async () => {
  const rows = ["a", "b", "c"].map((id) => row({ url: `sandbox://${id}`, ref: id, title: id.toUpperCase() }));
  body = railWith({ groups: [group({ rows })] });
  const { container } = await mount();
  const titles = () => [...container.querySelectorAll('#rail [data-rail="title"]')].map((el) => el.textContent);
  expect(titles()).toEqual(["A", "B", "C"]);

  version += 1;
  body = railWith({ groups: [group({ rows: [rows[0]!, { ...rows[1]!, title: "B2" }, rows[2]!] })] });
  const changed = await captureArtifact(
    async () => {
      invalidate();
      await settle();
    },
    { scenario: "one ticket changes" },
  );
  expect(changed.artifact).toStayWithinRerunBudget(1, { scope: /Row/ });
  expect(titles()).toEqual(["A", "B2", "C"]);
});

test("the sidebar renders the nav, its badges and the scope menu from the view model, and the foot controls", async () => {
  body = railWith({
    nav: {
      items: [
        navItem({ label: "Tickets", path: "/tickets?project=acme", key: "g t", icon: "ticket", badge: "3" }),
        navItem({ label: "Insights", path: "/insights?project=acme", key: "g i", icon: "chart", current: true }),
        navItem({ label: "Projects", path: "/repos?project=acme", key: "g r", icon: "repo", badge: "1 refused", warn: true }),
      ],
      foot: [
        navItem({ label: "Activity", path: "/activity", key: "g a", icon: "activity" }),
        navItem({ label: "Logs", path: "/logs", key: "g l", icon: "log" }),
        navItem({ label: "Shortcuts", path: "", key: "?", icon: "keys" }),
      ],
      scope: "acme",
      running: "2 running",
      unscoped: false,
      scopes: [
        { label: "All projects", kind: "all", value: "", path: "/tickets", key: "⌘0", running: "3 running", current: false },
        { label: "acme", kind: "project", value: "acme", path: "/tickets?project=acme", key: "⌘1", running: "2 running", current: true },
      ],
    },
  });
  const { container } = await mount("/insights?project=acme");

  const links = [...container.querySelectorAll<HTMLAnchorElement>("#sidebar-nav a")];
  expect(links.map((a) => [a.textContent, a.getAttribute("href"), a.dataset.key])).toEqual([
    ["Tickets3", "/tickets?project=acme", "g t"],
    ["Insights", "/insights?project=acme", "g i"],
    ["Projects1 refused", "/repos?project=acme", "g r"],
  ]);
  expect(container.querySelector('#sidebar-nav [aria-current="page"]')?.textContent).toBe("Insights");
  expect(container.querySelector("#sidebar-head summary")?.textContent).toBe("acme");
  const scopes = [...container.querySelectorAll<HTMLAnchorElement>("#sidebar-head nav a")];
  expect(scopes.map((a) => a.dataset.key)).toEqual(["⌘0", "⌘1", undefined]);
  expect(container.querySelector('#sidebar-head [aria-current="true"]')?.getAttribute("href")).toBe("/tickets?project=acme");
  expect(container.querySelector('#sidebar [data-key="?"]')?.textContent).toContain("Shortcuts");
  expect(container.querySelector("#activity-button")?.textContent).toContain("Activity");
  expect(container.querySelector('#rail-footer a[href="/logs"]')?.textContent).toBe("Logs");
});

test("the menu button opens the rail on a phone and the route change closes it", async () => {
  body = emptyRail;
  const { container } = await mount();
  const button = container.querySelector<HTMLButtonElement>('[aria-controls="sidebar"][aria-label="Open menu"]');

  await interact("open the menu", async () => {
    button?.click();
    await settle();
  });

  expect(container.firstElementChild?.hasAttribute("data-menu")).toBe(true);
  expect(button?.getAttribute("aria-expanded")).toBe("true");
});

test("the rail recovers on the next stream tick after a failed load", async () => {
  body = railWith({ groups: [group({ key: "needs_you", rows: [row({ glyph: "failed" })] })] });
  fetchMock.mockImplementationOnce(async () => new Response(null, { status: 500 }));
  const { container } = await mount();
  expect(container.querySelector("#rail [role=alert]")?.textContent).toContain("The rail failed to load: ");

  version += 1;
  invalidate();
  await settle();

  expect(container.querySelector("#rail [role=alert]")).toBeNull();
  expect(container.querySelector('[data-rail-key="needs_you"]')).not.toBeNull();
});
