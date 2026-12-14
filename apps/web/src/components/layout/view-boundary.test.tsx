import { cleanup, render } from "@solidjs/testing-library";
import { createMemo, flush } from "solid-js";
import { afterEach, expect, test } from "vitest";
import { invalidate } from "../../api/stream.ts";
import { ViewBoundary } from "./view-boundary.tsx";

afterEach(cleanup);

async function settle(ms = 0) {
  await new Promise((r) => setTimeout(r, ms));
  flush();
}

function mount() {
  const state = { healthy: false, calls: 0 };
  function Body() {
    const text = createMemo(
      async () => {
        state.calls++;
        if (!state.healthy) throw new Error("db is down");
        return "ready";
      },
      { name: "test-body" },
    );
    return <p>{text()}</p>;
  }
  const view = render(() => (
    <ViewBoundary label="Tickets">
      <Body />
    </ViewBoundary>
  ));
  return { state, ...view };
}

test("shows the label and the error, and makes no request while the endpoint stays down", async () => {
  const { state, container } = mount();
  await settle(50);
  expect(container.textContent).toContain("Tickets failed to load: db is down");
  const calls = state.calls;
  await settle(500);
  expect(state.calls).toBe(calls);
});

test("Retry refetches and renders the view once the endpoint recovers", async () => {
  const { state, container, getByText } = mount();
  await settle(50);
  state.healthy = true;
  getByText("Retry").click();
  await settle(50);
  expect(container.textContent).toContain("ready");
  expect(container.textContent).not.toContain("failed to load");
});

test("the next stream event retries a failed view", async () => {
  const { state, container } = mount();
  await settle(50);
  state.healthy = true;
  invalidate();
  await settle(600);
  expect(container.textContent).toContain("ready");
});
