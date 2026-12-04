import type { JSX } from "@solidjs/web";
import { tv } from "tailwind-variants";

export const kbd = tv({
  base: "inline-grid h-[17px] min-w-[17px] place-items-center rounded-xs border border-border bg-surface px-1 font-sans text-[10.5px] leading-none font-medium tracking-normal text-muted",
});

/**
 * A keycap hint for a shortcut. Pass aria-hidden when it only decorates a visible label.
 * @primitive Kbd
 */
export function Kbd(props: { class?: string; "aria-hidden"?: "true"; children?: JSX.Element }) {
  return (
    <kbd class={kbd({ class: props.class })} aria-hidden={props["aria-hidden"]}>
      {props.children}
    </kbd>
  );
}
