import { memoryHistory } from "@solidjs/router";
import { cleanup, render } from "@solidjs/testing-library";
import { flush } from "solid-js";
import { afterEach, expect, test, vi } from "vitest";
import { createApp } from "../../app.tsx";
import type { Palette } from "@cc/wire/view.ts";
import { interact } from "../../test/diagnostics.ts";
import { emptyRail, stubApi } from "../../test/rail-fixture.ts";

const palette: Palette = {
  groups: [
    { label: "Sessions", entries: [{ kind: "session", glyph: "running", title: "Export", meta: "#1", path: "/s/acme/web/1" }] },
    { label: "Repos", entries: [{ kind: "repo", glyph: "done", title: "acme/web", meta: "", path: "/repos/acme/web" }] },
  ],
};

const api = stubApi({
  "/api/palette": palette,
  "/api/rail": emptyRail,
  "/api/keymap": [],
  "/api/activity/tray": { glyph: "done", in_progress: [], recent: [] },
});

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

async function settle() {
  await new Promise((r) => setTimeout(r, 0));
  flush();
}

test("the rail's search button opens the palette and Enter on a typed name navigates there", async () => {
  vi.stubGlobal("fetch", api);
  const history = memoryHistory("/tickets");
  const App = createApp(history);
  const { container } = render(() => <App />);
  await settle();

  await interact("open the palette and pick a repo", async () => {
    container.querySelector<HTMLButtonElement>('[data-key="mod+k"]')?.click();
    await settle();
    const input = document.body.querySelector<HTMLInputElement>("[role=combobox]");
    if (!input) throw new Error("palette did not open");
    input.value = "acme";
    input.dispatchEvent(new InputEvent("input", { bubbles: true }));
    await settle();
    input.dispatchEvent(new KeyboardEvent("keydown", { key: "Enter", bubbles: true }));
    await settle();
  });

  expect(history.get()).toBe("/repos/acme/web");
});
