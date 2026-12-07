import { flush } from "solid-js";
import { cleanup, render } from "@solidjs/testing-library";
import { afterEach, expect, test, vi } from "vitest";
import { Console } from "@cc/ui/console.tsx";
import type { EmptyState } from "@cc/wire/viewkit.ts";

const filtered: EmptyState = {
  kind: "filtered",
  title: "No open tickets match",
  body: "Nothing open matches all 1 filter. Remove one, or clear them.",
  actions: [{ label: "Clear filters", path: "/tickets", key: "Esc", primary: false }],
  keys: [],
  compact: false,
  chips: [{ label: "Feature: stream", path: "/tickets" }],
  clear: "/tickets",
  launcher: null,
};
const noop = () => undefined;

afterEach(cleanup);

test("Escape follows the clear link of a filtered console", async () => {
  const { container } = render(() => <Console state={filtered} onLaunch={noop} onTrack={noop} />);
  await new Promise((r) => setTimeout(r, 0));
  flush();
  const clicked = vi.fn((e: Event) => e.preventDefault());
  [...container.querySelectorAll("a")]
    .find((a) => a.textContent?.includes("Clear filters"))!
    .addEventListener("click", clicked);

  document.dispatchEvent(new KeyboardEvent("keydown", { key: "Escape" }));

  expect(clicked).toHaveBeenCalledOnce();
});

test("each filter renders as a removable chip", () => {
  const { container } = render(() => <Console state={filtered} onLaunch={noop} onTrack={noop} />);

  const chip = container.querySelector<HTMLAnchorElement>("ul[aria-label='active filters'] a")!;
  expect(chip.getAttribute("aria-label")).toBe("Remove Feature: stream");
  expect(chip.getAttribute("href")).toBe("/tickets");
});
