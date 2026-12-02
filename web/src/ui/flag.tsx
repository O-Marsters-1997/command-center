import type { JSX } from "@solidjs/web";

/** A small inline label for a ticket condition, amber when `warning`. */
export function Flag(props: { warning?: boolean; title?: string; children?: JSX.Element }) {
  return (
    <span class={["flag", { "flag-warning": props.warning }]} title={props.title}>
      {props.children}
    </span>
  );
}
