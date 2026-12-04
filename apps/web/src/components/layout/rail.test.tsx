import { memoryHistory } from "@solidjs/router";
import { captureArtifact } from "@solidjs/diagnostics";
import { cleanup, render } from "@solidjs/testing-library";
import { flush } from "solid-js";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { createApp } from "../../app.tsx";
import { invalidate } from "../../api/stream.ts";
import type { Rail } from "@cc/wire/view.ts";
import { interact } from "../../test/diagnostics.ts";
import { emptyRail, item } from "../../test/rail-fixture.ts";

const billing = { key: "feature:billing", name: "billing", open: true, marks: [{ name: "acme", hue: 1 }] };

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

test("the rail renders every section from the view model", async () => {
  const stuck = item({
    url: "sandbox://CC-9",
    ref: "#9",
    title: "Broken push",
    glyph: "failed",
    label: "Push failed",
    detail: "remote rejected",
    last: "Tests are red.",
    verb: "retry-push",
    refusal: "worktree is dirty",
    protected: true,
    updated: { stamp: new Date().toISOString() },
  });
  body = railWith({
    needs_you: [stuck],
    features: [
      {
        ...billing,
        working: [item({ started: new Date().toISOString(), selected: true })],
        waiting: [item({ url: "sandbox://CC-2", ref: "#2", glyph: "blocked", label: "Blocked" })],
        blocked: 1,
        ready: 2,
        merged: 1,
        total: 5,
      },
    ],
    settled: {
      key: "settled",
      open: true,
      items: [item({ url: "sandbox://CC-3", glyph: "done", verb: "remove-worktree", prurl: "https://example.test/pull/3" })],
    },
    gauges: [{ label: "five-hour", pct: 42, calibrating: false, cc_pct: 0, resets_at: "", resets_in: "", no_reading: false, stale: false, read_at: "", read_ago: "" }],
    health: { observe: { stamp: "" }, stale: false, error: { age: { stamp: new Date().toISOString() }, message: "gh exploded" } },
  });

  const { container } = await mount();

  const card = container.querySelector('[data-group="needs-you"] [data-rail="card"]');
  expect(card?.querySelector('[data-rail="reason"]')?.textContent).toBe("Push failed. remote rejected Tests are red.");
  expect(card?.querySelector(".flag-warning")?.textContent).toBe("protected");
  expect(card?.querySelector('[data-rail="refusal"]')?.textContent).toBe("worktree is dirty");
  expect(card?.querySelector("button")?.textContent).toBe("retry-push");
  expect(container.querySelector('a[aria-current="page"] [data-rail="timer"]')?.textContent).toMatch(/^0m\ds$/);
  expect(container.querySelector('[data-rail="waiting"]')?.textContent).toBe("4 waiting");
  expect(container.querySelector('[data-rail="waiting-line"]')?.textContent).toBe("1 blocked, 2 ready");
  expect(container.querySelector('[data-group="settled"] a[target="_blank"]')?.getAttribute("href")).toBe("https://example.test/pull/3");
  expect(container.querySelector('[data-rail="pct"]')?.textContent).toBe("42%");
  expect(container.querySelector("[role='alert']")?.textContent).toBe("tick failed 0s ago: gh exploded");
  expect(requested[0]).toBe("/api/rail?current=%2Ftickets");
});

test("the closed set and sidebar state persist in localStorage and not in cookies", async () => {
  body = railWith({ features: [{ ...billing, working: [item({})], waiting: [], blocked: 0, ready: 0, merged: 0, total: 1 }] });
  const first = await mount();
  const details = first.container.querySelector<HTMLDetailsElement>('[data-rail-key="feature:billing"]');
  expect(details?.open).toBe(true);

  await interact("close the feature and collapse the sidebar", async () => {
    if (details) {
      details.open = false;
      details.dispatchEvent(new Event("toggle"));
    }
    first.container.querySelector<HTMLButtonElement>('[aria-label="Toggle sidebar"]')?.click();
    await settle();
  });
  expect(JSON.parse(localStorage.getItem("rail-closed") ?? "null")).toEqual(["feature:billing"]);
  expect(localStorage.getItem("rail-collapsed")).toBe("true");
  expect(document.cookie).toBe("");
  cleanup();

  const second = await mount();
  expect(second.container.querySelector<HTMLDetailsElement>('[data-rail-key="feature:billing"]')?.open).toBe(false);
  expect(second.container.firstElementChild?.hasAttribute("data-collapsed")).toBe(true);
});

test("the width keys step and clamp the sidebar and persist it", async () => {
  body = emptyRail;
  const { container } = await mount();
  const resizer = container.querySelector<HTMLElement>('[role="separator"]');

  await interact("press ArrowRight on the resizer", async () => {
    resizer?.dispatchEvent(new KeyboardEvent("keydown", { key: "ArrowRight", bubbles: true }));
    await settle();
  });

  expect((container.firstElementChild as HTMLElement | null)?.style.getPropertyValue("--sidebar-w")).toBe("316px");
  expect(localStorage.getItem("rail-width")).toBe("316");
});

test("a tick that changes one ticket re-renders one row, and a search refetches with its query", async () => {
  const rows = ["a", "b", "c"].map((id) => item({ url: `sandbox://${id}`, ref: id, title: id.toUpperCase() }));
  const feature = { ...billing, working: rows, waiting: [], blocked: 0, ready: 0, merged: 0, total: 3 };
  body = railWith({ features: [feature] });
  const { container } = await mount();
  const titles = () => [...container.querySelectorAll('[role="group"] [data-rail="title"]')].map((el) => el.textContent);
  expect(titles()).toEqual(["A", "B", "C"]);

  version += 1;
  body = railWith({ features: [{ ...feature, working: [rows[0]!, { ...rows[1]!, title: "B2" }, rows[2]!] }] });
  const changed = await captureArtifact(
    async () => {
      invalidate();
      await settle();
    },
    { scenario: "one ticket changes" },
  );
  expect(changed.artifact).toStayWithinRerunBudget(1, { scope: /WorkingItem/ });
  expect(titles()).toEqual(["A", "B2", "C"]);

  vi.useFakeTimers();
  const search = container.querySelector<HTMLInputElement>("#rail-search");
  if (search) {
    search.value = "bill";
    search.dispatchEvent(new Event("input", { bubbles: true }));
  }
  await vi.advanceTimersByTimeAsync(200);
  vi.useRealTimers();
  await settle();
  expect(requested[requested.length - 1]).toBe("/api/rail?current=%2Ftickets&q=bill");
});

test("a verb button posts the ticket with from=rail and a failure shows beside it", async () => {
  body = railWith({ needs_you: [item({ glyph: "failed", label: "Failed", verb: "re-run" })] });
  const { container } = await mount();
  const posts: URLSearchParams[] = [];
  fetchMock.mockImplementationOnce(async (_input, init) => {
    posts.push(new URLSearchParams(String(init?.body)));
    return new Response(null, { status: 500 });
  });

  await interact("press re-run", async () => {
    container.querySelector<HTMLButtonElement>('[data-rail="card"] button')?.click();
    await settle();
  });

  expect(Object.fromEntries(posts[0] ?? [])).toEqual({ verb: "re-run", ticket: "sandbox://CC-1", from: "rail" });
  expect(container.querySelector('[data-rail="card"] [role=alert]')?.textContent).toContain("500");
});

test("the sidebar renders the page nav, its badges and the scope menu from the view model", async () => {
  const navItem = (label: string, path: string, key: string, icon: string) => ({
    label,
    path,
    key,
    icon,
    badge: "",
    warn: false,
    current: false,
  });
  body = railWith({
    nav: {
      ...emptyRail.nav,
      items: [
        { ...navItem("All tickets", "/tickets?project=acme", "g t", "inbox"), badge: "3" },
        { ...navItem("Insights", "/insights?project=acme", "g i", "chart"), current: true },
        { ...navItem("Projects", "/repos?project=acme", "g r", "repo"), badge: "1 refused", warn: true },
      ],
      scope: "acme",
      project: { name: "acme", hue: 2 },
      running: 2,
      unscoped: false,
      scopes: [
        {
          label: "acme",
          kind: "project",
          value: "acme",
          hue: 2,
          initial: "A",
          path: "/tickets?project=acme",
          key: "g 1",
          current: true,
          avatar: true,
        },
      ],
    },
  });
  const { container } = await mount("/insights?project=acme");

  const links = [...container.querySelectorAll<HTMLAnchorElement>("#sidebar-nav a")];
  expect(links.map((a) => [a.textContent, a.getAttribute("href"), a.dataset.key])).toEqual([
    ["All tickets3", "/tickets?project=acme", "g t"],
    ["Insights", "/insights?project=acme", "g i"],
    ["Projects1 refused", "/repos?project=acme", "g r"],
  ]);
  expect(container.querySelector('#sidebar-nav [aria-current="page"]')?.textContent).toBe("Insights");
  expect(links[2]?.querySelector("span:last-child")?.textContent).toBe("1 refused");
  expect(container.querySelector('#sidebar-head a[data-key="c"]')?.getAttribute("href")).toBe("/launch");
  expect(container.querySelector("#sidebar details summary")?.textContent).toBe("Aacme2 running");
  expect(container.querySelector('#sidebar details [aria-current="true"]')?.getAttribute("href")).toBe("/tickets?project=acme");
});

test("a query that matches nothing says so", async () => {
  body = railWith({ query: "zzzz" });
  const { container } = await mount();
  expect(container.querySelector("#rail-body")?.textContent).toBe("Nothing matches “zzzz”.");
});

test("the rail recovers on the next stream tick after a failed load", async () => {
  body = railWith({ needs_you: [item({ glyph: "failed", label: "Failed" })] });
  fetchMock.mockImplementationOnce(async () => new Response(null, { status: 500 }));
  const { container } = await mount();
  expect(container.querySelector("#rail [role=alert]")?.textContent).toBe("The rail failed to load.");

  version += 1;
  invalidate();
  await settle();

  expect(container.querySelector("#rail [role=alert]")).toBeNull();
  expect(container.querySelector('[data-rail="card"]')).not.toBeNull();
});
