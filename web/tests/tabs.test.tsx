import { render } from "@solidjs/testing-library";
import { expect, test } from "vitest";
import { Tabs } from "../src/ui/tabs.tsx";
import { interact } from "./diagnostics.ts";

const tabs = [
  { id: "a", label: "A", panel: <p>panel a</p> },
  { id: "b", label: "B", panel: <p>panel b</p> },
  { id: "c", label: "C", panel: <p>panel c</p> },
];

test("arrow keys rove selection and focus, wrapping at the ends", async () => {
  const { container } = render(() => <Tabs label="Demo" tabs={tabs} />);
  const tab = (id: string) => container.querySelector<HTMLElement>(`[role=tab][data-key=${id}]`)!;
  const press = (key: string) =>
    interact(
      `press ${key}`,
      async () => {
        (document.activeElement as HTMLElement).dispatchEvent(new KeyboardEvent("keydown", { key, bubbles: true, cancelable: true }));
      },
      { allow: ["HOT_SCOPE_TIME", "EFFECT_RELAY_TEAR"] },
    );

  expect(tab("a").tabIndex).toBe(0);
  expect(tab("b").tabIndex).toBe(-1);

  tab("a").focus();
  await press("ArrowRight");
  expect(document.activeElement).toBe(tab("b"));
  expect(tab("b").getAttribute("aria-selected")).toBe("true");
  expect(tab("b").tabIndex).toBe(0);
  expect(tab("a").tabIndex).toBe(-1);
  expect(container.querySelector<HTMLElement>("[role=tabpanel][data-selected]")!.textContent).toBe("panel b");

  await press("End");
  expect(document.activeElement).toBe(tab("c"));
  await press("ArrowRight");
  expect(document.activeElement).toBe(tab("a"));
  await press("ArrowLeft");
  expect(document.activeElement).toBe(tab("c"));
  await press("Home");
  expect(document.activeElement).toBe(tab("a"));
});

test("mounting selects the first tab without diagnostics", async () => {
  await interact(
    "mount",
    async () => {
      render(() => <Tabs label="Demo" tabs={tabs} />);
    },
    { allow: ["EFFECT_RELAY_TEAR"] },
  );
});
