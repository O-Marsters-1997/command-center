import { memoryHistory } from "@solidjs/router";
import { render } from "@solidjs/testing-library";
import { expect, test } from "vitest";
import { createApp } from "../src/app.tsx";
import { interact } from "./diagnostics.ts";

test("navigating between routes keeps the rail slot mounted", async () => {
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
