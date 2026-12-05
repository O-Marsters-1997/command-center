import { memoryHistory } from "@solidjs/router";
import { cleanup, fireEvent, render, screen } from "@solidjs/testing-library";
import { flush } from "solid-js";
import { afterEach, expect, test, vi } from "vitest";
import { createApp } from "../../app.tsx";
import { interact } from "../../test/diagnostics.ts";
import { emptyRail, stubApi } from "../../test/rail-fixture.ts";
import fixture from "./testdata/session.json";
import type { SessionPage } from "@cc/wire/view.ts";

const page = fixture as unknown as SessionPage;
const kobalteMenuItemCollectionRelay = "EFFECT_WRITES_OWN_SOURCE";

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

async function mount() {
  vi.stubGlobal(
    "fetch",
    stubApi({
      "/api/keymap": [],
      "/api/rail": emptyRail,
      "/api/activity/tray": { glyph: "done", in_progress: [], recent: [] },
      "/api/s/acme/api/5": page,
    }),
  );
  const App = createApp(memoryHistory("/s/acme/api/5"));
  const view = render(() => <App />);
  await new Promise((r) => setTimeout(r, 0));
  flush();
  return view;
}

test("the session reads as a conversation under one header bar", async () => {
  const { container } = await mount();
  const article = container.querySelector("article.session");

  expect(article?.querySelector("header h1")?.textContent).toBe(page.row.title);
  expect(article?.querySelector("header .glyph")?.getAttribute("data-glyph")).toBe("attention");
  expect([...container.querySelectorAll("article [aria-label='Run result']")].map((el) => el.textContent)).toEqual([
    "Run 11m 30s · 3 tool calls#9",
  ]);
  const marks = [...container.querySelectorAll("article div")].filter((el) => /^Run \d$/.test(el.textContent ?? ""));
  expect(marks.map((el) => el.textContent)).toEqual(["Run 1", "Run 2"]);
  expect(container.querySelector("details.group\\/tg summary")?.textContent).toContain("Read 2 files, edited 1 file");
  expect(container.querySelector("[data-queued]")?.textContent).toContain("Also add a test");
  expect(container.querySelector("section[aria-label='Needs you'] h2")?.textContent).toBe(page.card?.title);
});

test("the verbs live behind the actions menu with their reasons", async () => {
  const { getByRole } = await mount();

  await interact(
    "open the session actions",
    async () => {
      fireEvent.pointerDown(getByRole("button", { name: "Session actions" }), { button: 0, pointerType: "mouse" });
      await new Promise((r) => setTimeout(r, 0));
      flush();
    },
    { allow: [kobalteMenuItemCollectionRelay] },
  );

  const items = Object.fromEntries(
    (await screen.findAllByRole("menuitem")).map((el) => [el.textContent, el.getAttribute("aria-disabled")]),
  );
  expect(items).toMatchObject({ Kill: null, "Retry pushnot offered while Blocked": "true" });
});
