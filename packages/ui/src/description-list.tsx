import type { JSX } from "@solidjs/web";
import { tv } from "tailwind-variants";

export const descriptionList = tv({
  base: "text-xs",
  variants: {
    layout: {
      stack:
        "grid grid-cols-[auto_minmax(0,1fr)] gap-x-4 gap-y-[6px] border-t border-border-soft pt-3 [&_dd]:min-w-0 [&_dd]:truncate [&_dd]:text-fg-2 [&_dt]:text-muted",
      rows: "m-0 flex flex-col text-[12.5px] [&_dd]:m-0 [&_dd]:text-fg-2 [&_dt]:flex [&_dt]:flex-none [&_dt]:items-center [&_dt]:gap-1 [&_div]:flex [&_div]:flex-row-reverse [&_div]:items-baseline [&_div]:justify-between [&_div]:gap-3 [&_div]:border-t [&_div]:border-border-soft [&_div]:py-1",
    },
  },
  defaultVariants: { layout: "stack" },
});

/**
 * Term and detail pairs. `stack` lays `dt`/`dd` as a two-column grid; `rows` wraps each pair in a `div`, detail left and term right.
 * @primitive DescriptionList
 */
export function DescriptionList(props: { layout?: "stack" | "rows"; class?: string; children?: JSX.Element }) {
  return <dl data-component="description-list" class={descriptionList({ layout: props.layout, class: props.class })}>{props.children}</dl>;
}
