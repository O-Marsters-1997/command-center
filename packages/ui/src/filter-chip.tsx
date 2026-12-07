import { Show } from "solid-js";
import type { JSX } from "@solidjs/web";

type FilterChipProps = {
  pressed: boolean;
  count?: string;
  class?: string;
  onClick?: JSX.EventHandler<HTMLButtonElement, MouseEvent>;
  children?: JSX.Element;
};

/**
 * A toggle that narrows a list, with an optional count the view supplies.
 * @primitive FilterChip
 */
export function FilterChip(props: FilterChipProps) {
  return (
    <button
      type="button"
      data-component="filter-chip"
      class={[
        "inline-flex h-[26px] cursor-pointer items-center gap-1.5 rounded-sm border-0 bg-raised px-2 text-sm whitespace-nowrap text-fg-2 shadow-[inset_0_0_0_1px_var(--color-border)] transition-[box-shadow,background-color] duration-(--motion-fast) ease-(--ease-out) hover:shadow-[inset_0_0_0_1px_var(--color-border-strong)] focus-visible:shadow-focus focus-visible:outline-none aria-pressed:bg-selected aria-pressed:text-fg aria-pressed:shadow-[inset_0_0_0_1px_var(--color-border-strong)] [&_svg]:size-3",
        props.class,
      ]}
      aria-pressed={props.pressed ? "true" : "false"}
      onClick={(e) => props.onClick?.(e)}
    >
      {props.children}
      <Show when={props.count}>
        <span class="text-meta tabular-nums">{props.count}</span>
      </Show>
    </button>
  );
}
