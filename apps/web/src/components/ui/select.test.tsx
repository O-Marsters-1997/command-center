import { render } from "@solidjs/testing-library";
import { expect, test, vi } from "vitest";
import { Select } from "@cc/ui/select.tsx";
import { interact } from "../../test/diagnostics.ts";

const options = [
  { value: "", label: "All" },
  { value: "a", label: "Alpha" },
  { value: "b", label: "Beta" },
];

const press = (el: Element, key: string) =>
  el.dispatchEvent(new KeyboardEvent("keydown", { key, bubbles: true, cancelable: true }));

test("the selected value posts with the enclosing form, and an empty value is selectable", async () => {
  const onChange = vi.fn();
  const { container } = render(() => (
    <form>
      <Select name="pick" label="Pick" value="a" options={options} onChange={onChange} />
    </form>
  ));
  const form = container.querySelector("form")!;
  const trigger = container.querySelector<HTMLButtonElement>("button[aria-label=Pick]")!;
  expect(trigger.textContent).toBe("Alpha");
  expect(new FormData(form).get("pick")).toBe("a");

  await interact("choose the empty option", async () => {
    trigger.focus();
    press(trigger, "ArrowDown");
    const all = await vi.waitFor(() => {
      const el = document.querySelectorAll<HTMLElement>("[role=option]")[0];
      expect(el).toBeDefined();
      return el!;
    });
    all.focus();
    press(all, "Enter");
  });

  await vi.waitFor(() => expect(trigger.textContent).toBe("All"));
  expect(onChange).toHaveBeenCalledWith("");
  expect(new FormData(form).get("pick")).toBe("");
});
