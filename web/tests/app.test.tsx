import { memoryHistory } from "@solidjs/router";
import { render } from "@solidjs/testing-library";
import { afterEach, expect, test, vi } from "vitest";
import { createApp } from "../src/app.tsx";
import { interact } from "./diagnostics.ts";

afterEach(() => vi.unstubAllGlobals());

test("navigating between routes keeps the rail slot mounted", async () => {
  vi.stubGlobal("fetch", async (url: string) =>
    Response.json(
      url.includes("/activity/tray")
        ? { glyph: "done", in_progress: [], recent: [] }
        : { sections: [], ticket_count: 0 },
    ),
  );
  const history = memoryHistory("/tickets");
  const App = createApp(history);
  const { container } = render(() => <App />);
  const rail = container.querySelector("#rail");
  expect(container.querySelector("[data-route=tickets]")).not.toBeNull();

  await interact("navigate to a session", async () => {
    history.set({ value: "/s/o/r/7" });
    await Promise.resolve();
  });

  expect(container.querySelector("[data-route=session]")).not.toBeNull();
  expect(container.querySelector("#rail")).toBe(rail);
});
