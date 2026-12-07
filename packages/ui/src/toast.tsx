import { Show } from "solid-js";
import type { JSX } from "@solidjs/web";
import { tv } from "tailwind-variants";

export const toast = tv({
  base: "fixed bottom-18 left-1/2 z-60 m-0 flex min-h-[38px] max-w-[min(36rem,calc(100vw-2rem))] -translate-x-1/2 items-center gap-3 rounded-lg bg-fg px-3.5 py-2 text-sm text-surface shadow-overlay animate-[toast-out_4s_forwards] has-[button]:pr-1.5",
  slots: {
    action:
      "h-[26px] cursor-pointer rounded-sm border-0 bg-[color-mix(in_oklab,var(--color-surface)_12%,transparent)] px-2 font-medium text-inherit focus-visible:shadow-focus",
  },
});

export type ToastProps = {
  /** Labels the action button; omit for a message-only toast. */
  action?: string;
  onAction?: () => void;
  children?: JSX.Element;
};

/**
 * A transient status message fixed to the bottom centre, with an optional action.
 * @primitive Toast
 */
export function Toast(props: ToastProps) {
  const slots = toast();
  return (
    <div data-component="toast" class={slots.base()} role="status">
      {props.children}
      <Show when={props.action}>
        {(label) => (
          <button type="button" class={slots.action()} onClick={() => props.onAction?.()}>
            {label()}
          </button>
        )}
      </Show>
    </div>
  );
}
