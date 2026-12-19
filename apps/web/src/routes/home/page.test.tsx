import { flush } from "solid-js";
import { cleanup, render } from "@solidjs/testing-library";
import { afterEach, expect, test, vi } from "vitest";
import { HomePage } from "./page.tsx";
import type { Home, InboxItem, Recap, RunningItem } from "@cc/wire/view.ts";
import type { EmptyState } from "@cc/wire/viewkit.ts";
import { interact } from "../../test/diagnostics.ts";

const item = (ref: string, over: Partial<InboxItem> = {}): InboxItem => ({
  ref,
  path: `/s/acme/web/${ref.slice(1)}`,
  glyph: "failed",
  word: "CI failed",
  title: `Ticket ${ref}`,
  reason: "2 checks red",
  meta: ["acme/web", "2m"],
  actions: [
    { label: "Re-run", verb: "re-run", path: `/api/verb?ticket=${ref}`, primary: ref === "#1" },
    { label: "Follow-up", verb: "follow-up", path: `/api/verb?ticket=${ref}`, primary: false },
  ],
  ...over,
});

const view = (needs: InboxItem[]): Home =>
  ({
    sub: `${needs.length} need you, 0 running.`,
    counts: { needs: needs.length, running: 0, next: 0 },
    needs,
    running: runningRows,
    next: [],
    usage: {
      title: "Usage",
      note: "Launching pauses when the five-hour limit is spent.",
      spent: { label: "Spent this window", spend: { pct: "~8.4%", usd: "$4.20", estimated: true, calibrating: false }, sub: "2 merged · $2.10 per merge" },
      limits: [{ label: "Five-hour", pct: 40, value: "40%", reset: "Resets in 1h", warn: false }],
    },
    features: [],
    merged: [{ ref: "#205", path: "/s/acme/web/205", title: "Result card per run", meta: "PR #205 · 1h ago" }],
    recap: recapState,
    empty: { needs: "Nothing needs you.", running: "Nothing is running.", next: "Nothing is queued." },
    console: consoleState,
    launch_in_page: consoleState !== null,
  }) as unknown as Home;

let consoleState: EmptyState | null = null;
let recapState: Recap | null = null;
let needs: InboxItem[] = [];
let runningRows: Partial<RunningItem>[] = [];
const posts: { path: string; body: URLSearchParams }[] = [];
const fetchMock = vi.fn(async (url: string, init?: RequestInit) => {
  if (init?.method === "POST") {
    posts.push({ path: url, body: init.body as URLSearchParams });
    return new Response(null, { status: 204 });
  }
  return new Response(JSON.stringify(view(needs)), { headers: { ETag: `"${needs.map((n) => n.ref).join()}"` } });
});

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  fetchMock.mockClear();
  posts.length = 0;
  needs = [];
  runningRows = [];
  consoleState = null;
  recapState = null;
  vi.useRealTimers();
});

const recap = (title: string): Recap => ({
  title,
  meta: "1 merged · $2.10 · since Fri 17:40",
  since: "Fri 17:40",
  rows: [
    {
      ref: "#205",
      path: "/s/acme/web/205",
      title: "Result card per run",
      glyph: "done",
      outcome: "Merged",
      facts: "2 runs",
      feature_title: "talk",
      repo: "acme/web",
      spend: { pct: "4.2%", usd: "$2.10", estimated: false, calibrating: false },
      age: { stamp: "2026-12-07T13:00:00Z" },
    },
  ],
  done_line: "See all 9 done tickets",
  done_path: "/tickets?filter=done",
  insights_path: "/insights",
});

async function settle() {
  await new Promise((r) => setTimeout(r, 0));
  flush();
}

test("renders the inbox with one primary action, and usage dollars beside the limits", async () => {
  needs = [item("#1"), item("#2")];
  vi.stubGlobal("fetch", fetchMock);
  const { container } = render(() => <HomePage />);
  await settle();

  expect(container.querySelectorAll("[data-block=needs] li")).toHaveLength(2);
  const primaries = container.querySelectorAll("[data-block=needs] button[class*='bg-accent']");
  expect(primaries).toHaveLength(1);
  expect(primaries[0]?.textContent).toBe("Re-run");
  const usage = container.querySelector("[data-block=usage]")!;
  expect(usage.textContent).toContain("$4.20");
  expect(usage.textContent).toContain("2 merged · $2.10 per merge");
  expect(usage.querySelector("[role=meter]")).not.toBeNull();
  expect(container.querySelector("[data-block=merged]")?.textContent).toContain("Result card per run");
});

test("taking an action posts the verb and shows the toast", async () => {
  needs = [item("#1")];
  vi.stubGlobal("fetch", fetchMock);
  const { container } = render(() => <HomePage />);
  await settle();

  await interact("re-run #1", async () => {
    container.querySelector<HTMLButtonElement>("[data-block=needs] button")!.click();
    await settle();
  });

  expect(posts).toHaveLength(1);
  expect(posts[0]?.path).toBe("/api/verb?ticket=#1");
  expect(Object.fromEntries(posts[0]!.body)).toEqual({ verb: "re-run" });
  expect(container.querySelector("[role=status]")?.textContent).toBe("The loop acts on its next tick.");
});

test("a running row shows the unread dot only when the server says so", async () => {
  const row = (ref: string, unread: boolean): Partial<RunningItem> => ({
    ref,
    path: `/s/acme/web/${ref.slice(1)}`,
    glyph: "running",
    word: "Running",
    title: `Ticket ${ref}`,
    tail: "reading",
    elapsed: "2m",
    spend: { pct: "0.20%", usd: "$0.10", estimated: false, calibrating: false },
    unread,
  });
  runningRows = [row("#7", true), row("#8", false)];
  vi.stubGlobal("fetch", fetchMock);
  const { container } = render(() => <HomePage />);
  await settle();

  const dots = container.querySelectorAll("[data-block=running] [data-part=unread]");
  expect(dots).toHaveLength(1);
  expect(dots[0]?.closest("li")?.textContent).toContain("#7");
});

test("an empty inbox shows its message", async () => {
  vi.stubGlobal("fetch", fetchMock);
  const { container } = render(() => <HomePage />);
  await settle();

  expect(container.querySelector("[data-block=needs]")?.textContent).toContain("Nothing needs you.");
});

test("a first-run console replaces the page body and the header launch button", async () => {
  consoleState = {
    kind: "first-run",
    title: "Add a project",
    body: "Start by tracking a repo.",
    actions: [{ label: "Add a project", path: "/repos", key: "⏎", primary: true }],
    keys: [],
    compact: false,
    chips: [],
    clear: "",
    launcher: null,
  };
  vi.stubGlobal("fetch", fetchMock);
  const { container } = render(() => <HomePage />);
  await settle();

  expect(container.querySelector("[data-console=first-run] h2")?.textContent).toBe("Add a project");
  expect(container.querySelector("[data-block=needs]")).toBeNull();
  expect(container.querySelector("a[href='/launch']")).toBeNull();
});

test("a busy Home ends in the recap fold with the done and insights links", async () => {
  needs = [item("#1")];
  recapState = recap("1 ticket settled since you were last here");
  vi.stubGlobal("fetch", fetchMock);
  const { container } = render(() => <HomePage />);
  await settle();

  const fold = container.querySelector("details[data-block=recap]")!;
  expect(fold.querySelector("summary")?.textContent).toContain("1 ticket settled since you were last here");
  expect(fold.querySelectorAll("a[data-ref]")).toHaveLength(1);
  expect(fold.querySelector("a[href='/tickets?filter=done']")?.textContent).toBe("See all 9 done tickets");
  expect(fold.querySelector("a[href='/insights']")).not.toBeNull();
});

test("a caught-up Home shows the compact console, then the since ledger", async () => {
  consoleState = {
    kind: "caught-up",
    title: "All caught up",
    body: "Nothing needs you.",
    actions: [],
    keys: [{ label: "Search", keys: ["⌘", "K"] }],
    compact: true,
    chips: [],
    clear: "",
    launcher: null,
  };
  recapState = recap("Since you were last here");
  vi.stubGlobal("fetch", fetchMock);
  const { container } = render(() => <HomePage />);
  await settle();

  expect(container.querySelector("[data-console=caught-up] h2")?.textContent).toBe("All caught up");
  expect(container.querySelector("[data-block=recap] h2")?.textContent).toBe("Since you were last here");
  expect(container.querySelector("[data-block=needs]")).toBeNull();
});

test("Home marks the visit once it has been on screen for 5 seconds", async () => {
  vi.useFakeTimers();
  vi.stubGlobal("fetch", fetchMock);
  render(() => <HomePage />);
  await vi.advanceTimersByTimeAsync(4900);
  expect(posts).toHaveLength(0);

  await vi.advanceTimersByTimeAsync(200);
  expect(posts.map((p) => p.path)).toEqual(["/api/visit"]);
});
