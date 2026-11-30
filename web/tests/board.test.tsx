import { captureArtifact } from "@solidjs/diagnostics";
import { flush } from "solid-js";
import { cleanup, render } from "@solidjs/testing-library";
import { afterEach, expect, test, vi } from "vitest";
import { BoardPage } from "../src/board.tsx";
import { invalidate } from "../src/stream.ts";
import type { Board, Row } from "../src/wire/view.ts";

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

const row = (n: number, over: Partial<Row> = {}): Row =>
  ({
    url: `github://o/r/issues/${n}`,
    ref: `#${n}`,
    repo: "o/r",
    feature: "f",
    title: `ticket ${n}`,
    glyph: "ready",
    label: "ready",
    detail: "",
    alive: false,
    queued: false,
    launchable: true,
    selectable: true,
    armed: false,
    pending_verbs: [],
    protected: [],
    locked_behind: 0,
    checks_total: 0,
    checks_passed: 0,
    pr_number: 0,
    started: "",
    spend_pct_week: 0,
    spend_tokens: 0,
    session_path: `/s/o/r/${n}`,
    ...over,
  }) as Row;

const board = (rows: Row[]): Board =>
  ({
    sections: rows.length ? [{ key: "ready", glyph: "ready", stat: "ready", title: "Ready", rows }] : [],
    context: "all",
    ticket_count: rows.length,
    repo_scope: "",
  }) as unknown as Board;

let body: Board;
let version = 0;

function stubFetch() {
  vi.stubGlobal("fetch", async (_url: string, init?: RequestInit) => {
    const etag = `"b${version}"`;
    if (new Headers(init?.headers).get("If-None-Match") === etag) return new Response(null, { status: 304 });
    return new Response(JSON.stringify(body), { headers: { ETag: etag } });
  });
}

async function settle() {
  await new Promise((r) => setTimeout(r, 0));
  flush();
}

test("renders sections by attention with a selectable row", async () => {
  stubFetch();
  version = 1;
  body = board([row(1), row(2, { selectable: false, glyph: "running", alive: true })]);
  const { container } = render(() => <BoardPage path="/tickets" />);
  await settle();
  expect(container.querySelector("[data-section=ready] h2")?.textContent).toContain("Ready");
  expect(container.querySelectorAll("[data-row]").length).toBe(2);
  expect(container.querySelectorAll("input[data-select]").length).toBe(1);
  expect(container.querySelector("[data-select-all]")).not.toBeNull();
  expect(container.querySelector("a[data-ref='#2'] .glyph-pulse")).not.toBeNull();
});

test("an empty board says so", async () => {
  stubFetch();
  version = 2;
  body = board([]);
  const { container } = render(() => <BoardPage path="/tickets" />);
  await settle();
  expect(container.textContent).toContain("No tickets match this view.");
});

test("a tick touching one ticket re-renders one row", async () => {
  stubFetch();
  version = 3;
  body = board([row(1), row(2), row(3)]);
  const { container } = render(() => <BoardPage path="/tickets" />);
  await settle();
  const rows = [...container.querySelectorAll("[data-row]")];

  version = 4;
  body = board([row(1), row(2, { title: "renamed", glyph: "attention" }), row(3)]);
  const { artifact } = await captureArtifact(
    async () => {
      invalidate();
      await settle();
    },
    { scenario: "one row changes" },
  );
  expect(artifact).toStayWithinRerunBudget(1, { scope: /BoardRow/ });
  expect(artifact).toHaveNoDiagnostics();
  expect([...container.querySelectorAll("[data-row]")]).toEqual(rows);
  expect(rows[1]?.textContent).toContain("renamed");
});
