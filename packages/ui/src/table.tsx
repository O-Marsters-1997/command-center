import type { JSX } from "@solidjs/web";
import { tv } from "tailwind-variants";

export const table = tv({
  slots: {
    frame: "overflow-x-auto rounded-lg border border-border-soft",
    table: "w-full",
  },
  variants: {
    ledger: {
      true: { table: "[&_thead_th]:font-mono [&_thead_th]:uppercase [&_thead_th]:tracking-[0.06em]" },
    },
  },
});

/**
 * A bordered, horizontally scrolling table; `label` names it for screen readers.
 * @primitive Table
 */
export function Table(props: {
  label: string;
  ledger?: boolean;
  class?: string;
  tableClass?: string;
  children?: JSX.Element;
}) {
  const slots = () => table({ ledger: props.ledger });
  return (
    <div data-component="table" class={slots().frame({ class: props.class })}>
      <table class={slots().table({ class: props.tableClass })} aria-label={props.label}>
        {props.children}
      </table>
    </div>
  );
}
