import { memoryHistory } from "@solidjs/router";
import { render } from "@solidjs/testing-library";
import { beforeAll, expect, test, vi } from "vitest";
import { createApp } from "../../app.tsx";
import { interact } from "../../test/diagnostics.ts";

beforeAll(() => {
  const proto = HTMLDialogElement.prototype;
  proto.showModal = function () {
    this.setAttribute("open", "");
  };
  proto.close = function () {
    this.removeAttribute("open");
    this.dispatchEvent(new Event("close"));
  };
});

const tab = { label: "All", path: "/factory", count: 1, current: true, mark: { name: "" } };
const card = {
  url: "sandbox://CC-1",
  ref: "#CC-1",
  title: "Working card",
  repo: "r",
  feature: "project:alpha",
  project: "alpha",
  glyph: "running",
  alive: true,
  step: "build",
  last: "editing",
  after: [],
  detail: "",
  label: "Running",
  pr_number: 0,
  pr_url: "",
  checks_total: 0,
  checks_passed: 0,
  spend_pct_week: 0,
  in_stage: { stamp: "2026-01-01T00:00:00Z" },
  session_path: "/s/o/r/1",
  flagged: false,
  selectable: false,
  will_arm: false,
  feature_title: "alpha",
  launchable: false,
  pending_verbs: [],
  buttons: [
    {
      verb: "kill",
      label: "kill",
      key: "k",
      section: "danger",
      available: true,
      why: "",
      confirm: { title: "kill #1?", body: "kill on sandbox://CC-1", risk: [], action: "kill" },
      pending: false,
    },
  ],
};
const column = (stage: string, cards: object[]) => ({
  stage,
  glyph: "running",
  title: stage,
  empty: `No ${stage}`,
  cards,
  total: cards.length,
  hidden: 0,
  more: "",
  fewer: "",
  see_all: "",
  oldest: null,
  pressure: false,
});
const pause = {
  cause: "",
  line: "Launching",
  action: { label: "Pause launching", verb: "", path: "/api/launch/pause", primary: false },
};
const queueRow = { ...card, title: "Next up", alive: false, glyph: "ready", label: "Ready" };
const model = {
  tab: "pipeline",
  sub: "1 agent working · 1 up next · 1 of 2 slots in use",
  kpis: [],
  queue: [{ pos: 1, row: queueRow, line: "Takes the free slot next" }],
  queue_note: "What the loop launches next.",
  queue_empty: "Nothing is queued to launch",
  waiting: [],
  waiting_note: "Not armed.",
  waiting_empty: "Nothing waiting on a blocker",
  slots: { aside: "1 of 2 in use", free: 1, free_label: "Free slot", free_note: "", pct: 50, running: [] },
  waves: [],
  paused: null,
  empty: null,
  pause,
  scope: { all_projects: tab, projects: [], features: [], repos: [], clear: "" },
  counts: { working: 1, needs_you: 0, reviewing: 0, merged: 0 },
  lane_tabs: [tab],
  expand_all: "",
  collapse_all: "",
  lanes: [
    {
      key: "",
      name: "",
      mark: { name: "" },
      columns: [column("ready", []), column("working", [card])],
      segments: [],
      count: 1,
      working: 1,
      needs_you: 0,
      open: true,
      toggle: "",
    },
  ],
};

test("the factory renders its floor and a confirmed verb posts after the dialog", async () => {
  const posts: string[] = [];
  vi.stubGlobal("fetch", async (url: string, init?: RequestInit) => {
    if (init?.method === "POST") {
      posts.push(`${url} ${init.body}`);
      return new Response(null, { status: 200 });
    }
    return Response.json(url.startsWith("/api/factory") ? model : []);
  });
  const { container } = render(() => createApp(memoryHistory("/factory"))());
  await interact("load the factory", async () => {
    await vi.waitFor(() => expect(container.querySelector("article")).not.toBeNull());
  });

  expect(container.querySelector("[data-stage=ready] > p")?.textContent).toBe("No ready");
  expect(container.querySelector("h1")?.textContent).toBe("Factory");
  expect(container.querySelector("h1 + p")?.textContent).toContain("1 agent working");

  const kill = [...container.querySelectorAll<HTMLButtonElement>("article form button")].find(
    (b) => b.textContent === "kill",
  )!;
  await interact("press kill", async () => kill.click());
  expect(posts).toEqual([]);
  await vi.waitFor(() => expect(document.querySelector("[role=alertdialog]")).not.toBeNull());
  const dialog = document.querySelector("[role=alertdialog]")!;
  expect(dialog.textContent).toContain("kill on sandbox://CC-1");

  const confirm = [...dialog.querySelectorAll("button")].find((b) => b.textContent === "Confirm")!;
  await interact("confirm kill", async () => confirm.click());
  await vi.waitFor(() => expect(posts).toEqual(["/api/verb ticket=sandbox%3A%2F%2FCC-1&verb=kill"]));
});

test("the queue tab lists up next and pausing posts to the launch pause path", async () => {
  const posts: string[] = [];
  vi.stubGlobal("fetch", async (url: string, init?: RequestInit) => {
    if (init?.method === "POST") {
      posts.push(url);
      return new Response(null, { status: 200 });
    }
    const paused = { ...pause, cause: "usage", line: "Launching paused by usage until spend drops" };
    return Response.json(url.startsWith("/api/factory") ? { ...model, tab: "queue", paused } : []);
  });
  const { container } = render(() => createApp(memoryHistory("/factory"))());
  await interact("load the queue", async () => {
    await vi.waitFor(() => expect(container.textContent).toContain("Takes the free slot next"));
  });
  expect(container.textContent).toContain("Launching paused by usage until spend drops");

  const pauseButton = [...container.querySelectorAll("button")].find(
    (b) => b.textContent === "Pause launching",
  )!;
  await interact("pause launching", async () => pauseButton.click());
  await vi.waitFor(() => expect(posts).toEqual(["/api/launch/pause"]));
});
