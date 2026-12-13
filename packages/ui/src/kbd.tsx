import type { JSX } from "@solidjs/web";
import { tv } from "tailwind-variants";

export const kbd = tv({
  base: "rounded-[4px] border border-b-[1.5px] border-border bg-raised px-[5px] py-0.5 font-sans font-[500] tracking-normal whitespace-nowrap text-meta",
  variants: { small: { true: "text-[10.5px] leading-none", false: "text-[11px] leading-none" } },
  defaultVariants: { small: false },
});

/**
 * A keycap hint for a shortcut. Pass aria-hidden when it only decorates a visible label.
 * @primitive Kbd
 */
export function Kbd(props: { class?: string; small?: boolean; "aria-hidden"?: "true"; children?: JSX.Element }) {
  return (
    <kbd data-component="kbd" class={kbd({ small: props.small, class: props.class })} aria-hidden={props["aria-hidden"]}>
      {props.children}
    </kbd>
  );
}
