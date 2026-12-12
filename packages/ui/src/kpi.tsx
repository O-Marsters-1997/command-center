import type { JSX } from "@solidjs/web";
import { Show } from "solid-js";

/**
 * One figure in a `KpiStrip`: a label, a large value with an optional unit, and an optional line beneath.
 * @primitive Kpi
 */
export function Kpi(props: { label: JSX.Element; value: JSX.Element; unit?: JSX.Element; sub?: JSX.Element; class?: string }) {
  return (
    <div data-component="kpi" class={["min-w-0 px-4 py-3 not-first:border-l not-first:border-border-soft", props.class]}>
      <dt class="text-sm whitespace-nowrap text-muted">{props.label}</dt>
      <dd class="m-0 mt-0.5 text-display leading-[1.45] font-[560] tracking-[-0.02em] whitespace-nowrap tabular-nums">
        {props.value}
        <Show when={props.unit}>
          <small class="ml-1.5 text-sm font-normal tracking-normal text-meta">{props.unit}</small>
        </Show>
      </dd>
      <Show when={props.sub}>
        <dd class="m-0 mt-0.5 truncate text-sm text-meta">{props.sub}</dd>
      </Show>
    </div>
  );
}
