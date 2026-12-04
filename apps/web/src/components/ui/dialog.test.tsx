import { createSignal, flush } from "solid-js";
import { render } from "@solidjs/testing-library";
import { expect, test, vi } from "vitest";
import { Dialog } from "@cc/ui/dialog.tsx";
import { interact } from "../../test/diagnostics.ts";

function Harness() {
  const [open, setOpen] = createSignal(false);
  return (
    <>
      <button id="opener" onClick={() => setOpen(true)}>
        open
      </button>
      <Dialog open={open()} title="Confirm" onClose={() => setOpen(false)}>
        <button id="inside">ok</button>
      </Dialog>
    </>
  );
}

test("opening shows a labelled dialog and Escape closes it and returns focus to the opener", async () => {
  const { container } = render(() => <Harness />);
  const opener = container.querySelector<HTMLButtonElement>("#opener")!;
  expect(document.querySelector("[role=dialog]")).toBeNull();

  await interact("open the dialog", async () => {
    opener.focus();
    opener.click();
    flush();
  });
  const dialog = await vi.waitFor(() => {
    const el = document.querySelector("[role=dialog]");
    expect(el).not.toBeNull();
    return el!;
  });
  expect(dialog.getAttribute("aria-labelledby")).toBe(dialog.querySelector("h2")!.id);

  await interact("press Escape", async () => {
    dialog.dispatchEvent(new KeyboardEvent("keydown", { key: "Escape", bubbles: true }));
    flush();
  });
  await vi.waitFor(() => expect(document.querySelector("[role=dialog]")).toBeNull());
  expect(document.activeElement).toBe(opener);
});
