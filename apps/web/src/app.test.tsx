import { memoryHistory } from "@solidjs/router";
import { render } from "@solidjs/testing-library";
import { afterEach, expect, test, vi } from "vitest";
import { createApp } from "./app.tsx";
import { interact } from "./test/diagnostics.ts";
import { emptyRail, stubApi } from "./test/rail-fixture.ts";

afterEach(() => vi.unstubAllGlobals());

test("navigating between routes keeps the rail slot mounted", async () => {
  vi.stubGlobal(
    "fetch",
    stubApi({
      "/api/keymap": [],
      "/api/rail": emptyRail,
      "/api/activity/tray": { glyph: "done", in_progress: [], recent: [] },
      "/api/tickets": { sections: [], ticket_count: 0 },
    }),
  );
  const history = memoryHistory("/tickets");
  const App = createApp(history);
  const { container } = render(() => <App />);
  const rail = container.querySelector("#rail");
  expect(container.querySelector("[data-route=tickets]")).not.toBeNull();

  await interact("navigate to the factory", async () => {
    history.set({ value: "/factory" });
    await Promise.resolve();
  });

  expect(container.querySelector("[data-route=factory]")).not.toBeNull();
  expect(container.querySelector("#rail")).toBe(rail);
});
