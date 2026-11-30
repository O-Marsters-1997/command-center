import { createSignal, flush } from "solid-js";
import { render } from "@solidjs/testing-library";
import { beforeAll, expect, test } from "vitest";
import { Dialog } from "../src/ui/dialog.tsx";
import { interact } from "./diagnostics.ts";

beforeAll(() => {
  const proto = HTMLDialogElement.prototype;
  proto.showModal = function () {
    this.setAttribute("open", "");
  };
  proto.close = function () {
    this.removeAttribute("open");
    this.dispatchEvent(new Event("close"));
  };
});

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

test("opening shows the dialog and closing returns focus to the opener", async () => {
  const { container } = render(() => <Harness />);
  const opener = container.querySelector<HTMLButtonElement>("#opener")!;
  const dialog = container.querySelector("dialog")!;
  expect(dialog.open).toBe(false);

  await interact("open the dialog", async () => {
    opener.focus();
    opener.click();
    flush();
  });
  expect(dialog.open).toBe(true);
  expect(dialog.getAttribute("aria-labelledby")).toBe(dialog.querySelector("h2")!.id);

  await interact("close the dialog", async () => {
    container.querySelector<HTMLButtonElement>("#inside")!.focus();
    dialog.close();
    flush();
  });
  expect(dialog.open).toBe(false);
  expect(document.activeElement).toBe(opener);
});

test("a native close, as Escape produces, syncs the prop and returns focus", async () => {
  const { container } = render(() => <Harness />);
  const opener = container.querySelector<HTMLButtonElement>("#opener")!;
  const dialog = container.querySelector("dialog")!;

  await interact("open then Escape", async () => {
    opener.focus();
    opener.click();
    flush();
    container.querySelector<HTMLButtonElement>("#inside")!.focus();
    dialog.removeAttribute("open");
    dialog.dispatchEvent(new Event("close"));
    flush();
  });
  expect(document.activeElement).toBe(opener);

  await interact("reopen", async () => {
    opener.click();
    flush();
  });
  expect(dialog.open).toBe(true);
});
