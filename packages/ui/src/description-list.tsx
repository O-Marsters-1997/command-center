import type { JSX } from "@solidjs/web";
import { tv } from "tailwind-variants";

export const descriptionList = tv({
  base: "text-xs",
  variants: {
    layout: {
      stack:
        "grid grid-cols-[auto_minmax(0,1fr)] gap-x-4 gap-y-[6px] border-t border-border-soft pt-3 [&_dd]:min-w-0 [&_dd]:truncate [&_dd]:text-fg-2 [&_dt]:text-muted",
      rows: "m-0 mb-2.5 flex flex-col gap-2 text-sm [&_dd]:m-0 [&_dd]:text-fg-2 [&_dt]:flex [&_dt]:items-center [&_dt]:gap-1 [&_div]:grid [&_div]:grid-cols-[11rem_1fr] [&_div]:items-center [&_div]:gap-[18px]",
    },
  },
  defaultVariants: { layout: "stack" },
});

/**
 * Term and detail pairs. `stack` lays `dt`/`dd` as a two-column grid; `rows` wraps each pair in a `div`.
 * @primitive DescriptionList
 */
export function DescriptionList(props: { layout?: "stack" | "rows"; class?: string; children?: JSX.Element }) {
  return <dl data-component="description-list" class={descriptionList({ layout: props.layout, class: props.class })}>{props.children}</dl>;
}
