import { Dialog as KDialog } from "@kobalte/core/dialog";
import type { JSX } from "@solidjs/web";

/**
 * A full-viewport modal that sits above the app without unmounting it.
 * @primitive Overlay
 */
export function Overlay(props: { open: boolean; title: string; onClose: () => void; children?: JSX.Element }) {
  return (
    <KDialog
      open={props.open}
      onOpenChange={(open) => {
        if (!open) props.onClose();
      }}
    >
      <KDialog.Portal>
        <KDialog.Content data-component="overlay" class="fixed inset-0 z-40 bg-canvas text-fg">
          <KDialog.Title class="sr-only">{props.title}</KDialog.Title>
          {props.children}
        </KDialog.Content>
      </KDialog.Portal>
    </KDialog>
  );
}
