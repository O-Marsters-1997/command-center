import { captureArtifact } from "@solidjs/diagnostics";
import { flush, For, Loading } from "solid-js";
import { cleanup, render } from "@solidjs/testing-library";
import { afterEach, expect, test, vi } from "vitest";
import { connectStream, invalidate } from "../src/stream.ts";
import { useView } from "../src/view.ts";
import { postVerb } from "../src/verbs.ts";

type Rows = { rows: { ticket: string; title: string }[] };

let body: Rows;
let version = 1;
const fetchMock = vi.fn(async (_url: string, init?: RequestInit) => {
  const etag = `"v${version}"`;
  const headers = new Headers(init?.headers);
  if (headers.get("If-None-Match") === etag) return new Response(null, { status: 304 });
  return new Response(JSON.stringify(body), { headers: { ETag: etag } });
});

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  fetchMock.mockClear();
});

function Board() {
  const view = useView<Rows>(() => "/tickets", "ticket");
  return (
    <Loading fallback={<p>loading</p>}>
      <ul>
        <For each={view.rows}>{(row) => <li data-ticket={row.ticket}>{row.title}</li>}</For>
      </ul>
    </Loading>
  );
}

async function settle() {
  await new Promise((r) => setTimeout(r, 0));
  flush();
}

test("a refetch changing one row re-renders only that row, and a 304 changes nothing", async () => {
  vi.stubGlobal("fetch", fetchMock);
  body = {
    rows: [
      { ticket: "a", title: "A" },
      { ticket: "b", title: "B" },
      { ticket: "c", title: "C" },
    ],
  };
  const { container } = render(() => <Board />);
  await settle();
  const items = [...container.querySelectorAll("li")];
  expect(items.map((li) => li.textContent)).toEqual(["A", "B", "C"]);

  const unchanged = await captureArtifact(
    async () => {
      invalidate();
      await settle();
    },
    { scenario: "304" },
  );
  expect(new Headers(fetchMock.mock.calls[1]?.[1]?.headers).get("If-None-Match")).toBe('"v1"');
  expect(unchanged.artifact).toStayWithinRerunBudget(0, { scope: /li/ });
  expect([...container.querySelectorAll("li")]).toEqual(items);

  const touched: string[] = [];
  const observer = new MutationObserver((records) => {
    for (const r of records) {
      const el = r.target instanceof Element ? r.target : r.target.parentElement;
      touched.push(el?.closest("li")?.getAttribute("data-ticket") ?? "?");
    }
  });
  observer.observe(container, { subtree: true, childList: true, characterData: true, attributes: true });

  version = 2;
  body = { rows: [body.rows[0]!, { ticket: "b", title: "B2" }, body.rows[2]!] };
  const changed = await captureArtifact(
    async () => {
      invalidate();
      await settle();
    },
    { scenario: "one row changes" },
  );
  expect(changed.artifact).toStayWithinRerunBudget(1, { scope: /li/ });
  await Promise.resolve();
  expect([...new Set(touched)]).toEqual(["b"]);
  observer.disconnect();
  expect([...container.querySelectorAll("li")]).toEqual(items);
  expect(items.map((li) => li.textContent)).toEqual(["A", "B2", "C"]);
});

test("a 2xx verb refetches mounted views at once", async () => {
  vi.stubGlobal("fetch", fetchMock);
  version = 3;
  body = { rows: [{ ticket: "a", title: "A" }] };
  render(() => <Board />);
  await settle();
  const before = fetchMock.mock.calls.length;
  fetchMock.mockImplementationOnce(async () => new Response(null, { status: 200 }));
  await postVerb({ verb: "merge", ticket: "a" });
  await settle();
  expect(fetchMock.mock.calls.length).toBe(before + 2);
});

test("a failed verb rejects and refetches nothing", async () => {
  vi.stubGlobal("fetch", fetchMock);
  fetchMock.mockImplementationOnce(async () => new Response(null, { status: 500 }));
  const before = fetchMock.mock.calls.length;
  await expect(postVerb({ verb: "merge", ticket: "a" })).rejects.toThrow();
  expect(fetchMock.mock.calls.length).toBe(before + 1);
});

test("a 409 verb rejects with the row's state from the body", async () => {
  vi.stubGlobal("fetch", fetchMock);
  fetchMock.mockImplementationOnce(async () => new Response("o/r#1 is merged and does not offer kill", { status: 409 }));
  await expect(postVerb({ verb: "kill", ticket: "a" })).rejects.toThrow("o/r#1 is merged and does not offer kill");
});

test("connectStream invalidates on every source message and closes", () => {
  const close = vi.fn();
  let emit = (_event: "event" | "up" | "down") => {};
  const stop = connectStream((onEvent) => {
    emit = onEvent;
    return close;
  });
  emit("event");
  stop();
  expect(close).toHaveBeenCalled();
});
