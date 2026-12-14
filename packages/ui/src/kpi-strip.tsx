import type { JSX } from "@solidjs/web";

/**
 * A row of `Kpi` cells on one raised panel, split by hairlines. `cols` sets the column count.
 * @primitive KpiStrip
 */
export function KpiStrip(props: { cols?: number; class?: string; children?: JSX.Element }) {
  return (
    <dl
      data-component="kpi-strip"
      class={["m-0 grid grid-cols-[repeat(var(--kpi-cols,4),minmax(0,1fr))] rounded-lg bg-raised shadow-[0_0_0_1px_var(--color-border)]", props.class]}
      style={props.cols ? { "--kpi-cols": props.cols } : undefined}
    >
      {props.children}
    </dl>
  );
}
