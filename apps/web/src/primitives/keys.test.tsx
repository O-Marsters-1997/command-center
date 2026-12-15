import { memoryHistory } from "@solidjs/router";
import { render } from "@solidjs/testing-library";
import { afterEach, expect, test, vi } from "vitest";
import { createApp } from "../app.tsx";
import type { KeyGroup } from "@cc/wire/view.ts";
import { interact } from "../test/diagnostics.ts";
import { emptyRail, stubApi } from "../test/rail-fixture.ts";

const keymap: KeyGroup[] = [{ title: "Anywhere", rows: [{ keys: "C", does: "Launch a feature" }] }];

const api = stubApi({
  "/api/keymap": keymap,
  "/api/rail": emptyRail,
  "/api/activity/tray": { glyph: "done", in_progress: [], recent: [] },
});

afterEach(() => vi.unstubAllGlobals());

test("a keypress activates the visible data-key control", async () => {
  vi.stubGlobal("fetch", api);
  const App = createApp(memoryHistory("/tickets"));
  const { container } = render(() => <App />);
  const button = container.querySelector<HTMLButtonElement>('[data-key="?"]');
  const dialog = container.querySelector<HTMLDialogElement>("#key-sheet");
  if (!button || !dialog) throw new Error("shell is missing the shortcuts control");
  vi.spyOn(button, "getClientRects").mockReturnValue([new DOMRect()] as unknown as DOMRectList);
  const showModal = vi.fn();
  dialog.showModal = showModal;

  await interact("press ?", async () => {
    document.dispatchEvent(new KeyboardEvent("keydown", { key: "?" }));
    await Promise.resolve();
  });

  expect(showModal).toHaveBeenCalledOnce();
});

test("a click on the shortcuts backdrop closes the sheet, a click inside does not", async () => {
  vi.stubGlobal("fetch", api);
  const App = createApp(memoryHistory("/tickets"));
  const { container } = render(() => <App />);
  const dialog = container.querySelector<HTMLDialogElement>("#key-sheet");
  if (!dialog) throw new Error("shell is missing the shortcuts dialog");
  const close = vi.fn();
  dialog.close = close;

  dialog.querySelector("h2")?.click();
  expect(close).not.toHaveBeenCalled();
  dialog.click();
  expect(close).toHaveBeenCalledOnce();
});

test("the help sheet lists the keymap groups from JSON", async () => {
  vi.stubGlobal("fetch", api);
  const App = createApp(memoryHistory("/tickets"));
  const { container } = render(() => <App />);

  await vi.waitFor(() => expect(container.querySelector("#key-sheet h3")?.textContent).toBe("Anywhere"));
  expect(container.querySelector("#key-sheet dd")?.textContent).toBe("Launch a feature");
  expect(container.querySelector("#key-sheet dl kbd")?.textContent).toBe("C");
});
