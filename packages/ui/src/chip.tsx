import type { JSX } from "@solidjs/web";

type ChipProps = {
  expanded?: boolean;
  class?: string;
  popovertarget?: string;
  onClick?: JSX.EventHandler<HTMLButtonElement, MouseEvent>;
  children?: JSX.Element;
};

/**
 * A quiet inline button that opens a menu, such as the composer's model picker.
 * @primitive Chip
 */
export function Chip(props: ChipProps) {
  return (
    <button
      type="button"
      data-component="chip"
      class={[
        "inline-flex h-[26px] cursor-pointer items-center gap-[3px] rounded-sm border-0 bg-transparent pr-1.5 pl-2 text-xs text-muted transition-[background-color,color] duration-(--motion-fast) ease-(--ease-out) hover:bg-hover hover:text-fg focus-visible:shadow-focus focus-visible:outline-none aria-expanded:bg-hover aria-expanded:text-fg [&_svg]:size-3",
        props.class,
      ]}
      aria-expanded={props.expanded ? "true" : "false"}
      popovertarget={props.popovertarget}
      onClick={(e) => props.onClick?.(e)}
    >
      {props.children}
    </button>
  );
}
