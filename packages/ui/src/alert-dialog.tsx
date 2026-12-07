import { AlertDialog as KAlertDialog } from "@kobalte/core/alert-dialog";
import { For } from "solid-js";
import { Button } from "./button.tsx";
import { dialog } from "./dialog.tsx";

export type AlertDialogProps = {
  open: boolean;
  title: string;
  body: string;
  /** Label and value pairs naming what the action puts at risk. */
  risk: [label: string, value: string][];
  /** Labels the confirming button. */
  action: string;
  onConfirm: () => void;
  onCancel: () => void;
};

/**
 * A modal that interrupts for a destructive choice; focus is trapped and Escape cancels.
 * @primitive AlertDialog
 */
export function AlertDialog(props: AlertDialogProps) {
  const slots = dialog();
  return (
    <KAlertDialog
      open={props.open}
      onOpenChange={(open) => {
        if (!open) props.onCancel();
      }}
    >
      <KAlertDialog.Portal>
        <KAlertDialog.Overlay class={slots.overlay()} />
        <KAlertDialog.Content data-component="alert-dialog" class={slots.panel()}>
          <KAlertDialog.Title data-part="title" class={[slots.title(), "px-[18px] py-3"]}>
            {props.title}
          </KAlertDialog.Title>
          <div data-part="body" class={slots.body()}>
            <KAlertDialog.Description class="m-0">{props.body}</KAlertDialog.Description>
            <dl class="m-0 mt-3 grid grid-cols-[auto_1fr] gap-x-4 gap-y-1 text-sm">
              <For each={props.risk}>
                {(pair) => (
                  <>
                    <dt class="text-muted">{pair[0]}</dt>
                    <dd class="m-0 font-mono">{pair[1]}</dd>
                  </>
                )}
              </For>
            </dl>
            <div class="mt-4 flex justify-end gap-2">
              <KAlertDialog.CloseButton as={Button}>
                Cancel
              </KAlertDialog.CloseButton>
              <Button variant="danger" onClick={props.onConfirm}>
                {props.action}
              </Button>
            </div>
          </div>
        </KAlertDialog.Content>
      </KAlertDialog.Portal>
    </KAlertDialog>
  );
}
