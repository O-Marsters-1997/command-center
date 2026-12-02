import { Dialog as KDialog } from "@kobalte/core/dialog";
import type { JSX } from "@solidjs/web";
import { tv } from "tailwind-variants";

export const dialog = tv({
  slots: {
    overlay: "fixed inset-0 z-40 bg-scrim",
    panel:
      "fixed top-[12vh] left-1/2 z-40 m-0 flex max-h-[76vh] w-[min(620px,calc(100vw-24px))] -translate-x-1/2 flex-col overflow-hidden rounded-[var(--radius-xl)] border-0 bg-surface p-0 text-fg shadow-[var(--shadow-overlay)] backdrop:bg-scrim max-[759px]:inset-x-0 max-[759px]:top-auto max-[759px]:bottom-0 max-[759px]:left-0 max-[759px]:max-h-[90dvh] max-[759px]:w-auto max-[759px]:translate-x-0 max-[759px]:rounded-b-none max-[759px]:pb-[env(safe-area-inset-bottom)]",
    title:
      "m-0 min-w-0 flex-1 truncate text-[length:var(--text-md)] font-semibold tracking-(--tracking-display)",
    body: "min-h-0 flex-1 overflow-y-auto px-[18px] py-[var(--space-3)]",
  },
});

/**
 * A modal with a title and scrolling body; a bottom sheet on narrow screens.
 * @primitive Dialog
 */
export function Dialog(props: { open: boolean; title: string; onClose: () => void; children?: JSX.Element }) {
  const slots = dialog();
  return (
    <KDialog
      open={props.open}
      onOpenChange={(open) => {
        if (!open) props.onClose();
      }}
    >
      <KDialog.Portal>
        <KDialog.Overlay class={slots.overlay()} />
        <KDialog.Content class={slots.panel()}>
          <KDialog.Title class={[slots.title(), "px-[18px] py-3"]}>{props.title}</KDialog.Title>
          <div class={slots.body()}>{props.children}</div>
        </KDialog.Content>
      </KDialog.Portal>
    </KDialog>
  );
}
