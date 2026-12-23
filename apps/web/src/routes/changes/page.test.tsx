import { memoryHistory } from "@solidjs/router";
import { captureArtifact } from "@solidjs/diagnostics";
import { flush } from "solid-js";
import { cleanup, render } from "@solidjs/testing-library";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { createApp } from "../../app.tsx";
import { invalidate } from "../../api/stream.ts";
import fixture from "../session/testdata/session.json";

const line = (Kind: string, OldLine: number, NewLine: number, Text: string) => ({ Kind, OldLine, NewLine, Text });
const file = (id: string, Path: string, hash: string) => ({
  id,
  Path,
  OldPath: "",
  Kind: "modified",
  Binary: false,
  Added: 1,
  Deleted: 1,
  protected: null,
  diff_hash: hash,
  bar: ["added", "added", "added", "deleted", "deleted"],
  gaps: [{ above: 0, below: 0, remaining: 0, can_expand_all: true }],
  Hunks: [
    {
      Header: "@@ -1,2 +1,2 @@",
      OldStart: 1,
      OldLines: 2,
      NewStart: 1,
      NewLines: 2,
      Section: "",
      Lines: [line("context", 1, 1, "keep"), line("deleted", 2, 0, "old"), line("added", 0, 2, "new")],
    },
  ],
});

let body: Record<string, unknown>;
const page = () => ({
  ticket: "t://1",
  base: "main",
  tip: "abc",
  state: "review_me",
  pr: null,
  added: 2,
  deleted: 2,
  can_follow_up: true,
  can_raise: false,
  reason: "",
  session_path: "/s/o/r/7",
  files: [file("f-0", "a.go", "h-a"), file("f-1", "b.go", "h-b")],
  tree: { name: "", path: "", dirs: [], files: [0, 1] },
  comments: { "a.go": [{ id: 4, tip: "abc", path: "a.go", line: 2, side: "new", hunk: "", body: "rename" }] },
  request: {
    session_path: "/s/o/r/7",
    tip: "abc",
    note: "",
    preview: { before: "p", note: "", after: "" },
    comments: [],
    attachment: "[]",
    models: ["opus"],
    model: "opus",
    efforts: [],
    can_send: false,
    why: "nothing",
  },
  ...body,
});

const sessionPage = () => ({
  ...fixture,
  row: {
    ...fixture.row,
    url: "t://1",
    title: "A ticket",
    glyph: "attention",
    label: "needs you",
    alive: false,
    repo: "o/r",
    branch: "b",
    worktree: "",
    pr_number: 0,
    blocked_by: [],
    checks_total: 0,
    spend_pct_week: 0,
    cost: "",
  },
  ref: "o/r#7",
  prurl: "",
  worked: { label: "", stats: "" },
  protected_links: [],
  prompt: { text: "", lead: "", kept: false },
  has_log: false,
  steps: [],
  transcript_path: "/s/o/r/7",
  raw_path: "/s/o/r/7?log=raw",
  insights_path: "/s/o/r/7?log=insights",
  changes_path: "/s/o/r/7/changes",
  review: true,
  raw: false,
  insights_on: false,
  results: [],
  card: null,
  actions: [],
  turns: [],
  pending_messages: [],
  models: [],
  efforts: [],
  launched: null,
  selected: null,
  follow_up: false,
  fix_ci: false,
  stack: { feature: "", blockers: [], unlocks: [], in_flight: [], folds: [] },
});

const apiBody = (url: string) => {
  if (url === "/api/keymap") return [];
  return url.includes("/changes") ? page() : sessionPage();
};

beforeEach(() => {
  body = {};
  Element.prototype.scrollIntoView = vi.fn();
  localStorage.clear();
  vi.stubGlobal("fetch", async (url: string) => Response.json(apiBody(url)));
});
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

async function settle() {
  await new Promise((r) => setTimeout(r, 0));
  flush();
}

async function mount() {
  const App = createApp(memoryHistory("/s/o/r/7/changes"));
  const out = render(() => <App />);
  await settle();
  await settle();
  return out;
}

test("renders every file, its diff lines and the pending comment on its line", async () => {
  const { container } = await mount();
  expect(container.querySelectorAll("details.diff-file")).toHaveLength(2);
  expect(container.querySelectorAll("tr.diff-line")).toHaveLength(6);
  expect(container.querySelector("tr.diff-line.has-comment")?.getAttribute("data-line")).toBe("2");
  expect(container.querySelector(".review-thread")?.textContent).toContain("rename");
});

test("a request with no model choices offers no effort choice either", async () => {
  expect((await mount()).queryByRole("button", { name: /effort/i })).not.toBeNull();
  cleanup();
  body = { request: { ...page().request, models: [], model: "" } };
  const { queryByRole } = await mount();

  expect(queryByRole("button", { name: /model/i })).toBeNull();
  expect(queryByRole("button", { name: /effort/i })).toBeNull();
});

test("a viewed file stays viewed across a remount and collapses", async () => {
  const first = await mount();
  const box = first.container.querySelector<HTMLInputElement>("details#f-0 .diff-viewed input")!;
  box.checked = true;
  box.dispatchEvent(new Event("change", { bubbles: true }));
  await settle();
  expect(first.container.querySelector<HTMLDetailsElement>("details#f-0")!.open).toBe(false);
  cleanup();

  const second = await mount();
  expect(second.container.querySelector<HTMLDetailsElement>("details#f-0")!.open).toBe(false);
  expect(second.container.querySelector<HTMLDetailsElement>("details#f-1")!.open).toBe(true);
  expect(second.container.querySelector(".changes-progress")?.textContent).toContain("1 of 2 viewed");
});

test("the page keys move focus, mark viewed and open the comment form", async () => {
  const { container } = await mount();
  const press = async (key: string) => {
    document.dispatchEvent(new KeyboardEvent("keydown", { key, bubbles: true, cancelable: true }));
    await settle();
  };
  await press("j");
  expect(container.querySelector("tr.is-focus")?.getAttribute("data-rid")).toBe("f-0:new:1");
  await press("j");
  await press("c");
  expect(container.querySelector("form.review-comment textarea")).not.toBeNull();
  container.querySelector("form.review-comment")!.dispatchEvent(new KeyboardEvent("keydown", { key: "Escape", bubbles: true }));
  await settle();
  expect(container.querySelector("form.review-comment")).toBeNull();
  await press("j");
  await press("V");
  expect(container.querySelector<HTMLDetailsElement>("details#f-0")!.open).toBe(false);
  expect(container.querySelector(".changes-progress")?.textContent).toContain("1 of 2 viewed");
  expect(container.querySelector("tr.is-focus")?.getAttribute("data-rid")).toBe("f-1:new:1");
});

test("a viewed mark is dropped when that file's diff changes", async () => {
  localStorage.setItem("cc:viewed:t://1", JSON.stringify({ tip: "abc", files: { "a.go": "stale" } }));
  const { container } = await mount();
  expect(container.querySelector<HTMLDetailsElement>("details#f-0")!.open).toBe(true);
});

test("a refetch with one comment changed re-renders only that thread", async () => {
  const { container } = await mount();
  const unchanged = await captureArtifact(
    async () => {
      invalidate();
      await settle();
    },
    { scenario: "304" },
  );
  expect(unchanged.artifact).toStayWithinRerunBudget(0, { scope: /diff-line/ });
  expect(container.querySelectorAll("tr.diff-line")).toHaveLength(6);
});

test("a ticket with no local tip shows an empty state, not an error", async () => {
  vi.stubGlobal("fetch", async (url: string) =>
    url.includes("/changes") ? new Response("not found", { status: 404 }) : Response.json(apiBody(url)),
  );
  const { container } = await mount();
  expect(container.textContent).toContain("no diff to review");
  expect(container.querySelector("[data-route=changes] [role=alert]")).toBeNull();
});

test("review opens inside the session and pages one file at a time on a phone", async () => {
  const { container } = await mount();
  expect(container.querySelector("[data-session] [data-route=changes]")).not.toBeNull();
  expect(container.querySelector("a[data-key=d]")?.getAttribute("href")).toBe("/s/o/r/7");
  const shown = () =>
    [...container.querySelectorAll("[data-route=changes] details.diff-file")].filter(
      (d) => d.closest(String.raw`.max-phone\:hidden`) === null,
    );
  expect(shown()).toHaveLength(1);
  container.querySelector<HTMLButtonElement>("nav[aria-label='File pager'] button:last-child")!.click();
  await settle();
  expect(shown()[0]?.id).toBe("f-1");
});
