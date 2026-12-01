import { createEffect, createUniqueId } from "solid-js";
import type { JSX } from "@solidjs/web";

export function Dialog(props: { open: boolean; title: string; onClose: () => void; children?: JSX.Element }) {
  const titleId = createUniqueId();
  let dialog!: HTMLDialogElement;
  let opener: HTMLElement | null = null;

  createEffect(
    () => props.open,
    (open) => {
      if (open && !dialog.open) {
        opener = document.activeElement as HTMLElement | null;
        dialog.showModal();
      } else if (!open && dialog.open) {
        dialog.close();
      }
    },
  );

  return (
    <dialog
      ref={dialog}
      class="launch-dialog"
      aria-labelledby={titleId}
      onClose={() => {
        opener?.focus();
        props.onClose();
      }}
    >
      <h2 id={titleId} class="launch-dialog-title">
        {props.title}
      </h2>
      <div class="launch-body">{props.children}</div>
    </dialog>
  );
}
