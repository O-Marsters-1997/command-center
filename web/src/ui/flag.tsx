import type { JSX } from "@solidjs/web";

export function Flag(props: { warning?: boolean; title?: string; children?: JSX.Element }) {
  return (
    <span class={["flag", { "flag-warning": props.warning }]} title={props.title}>
      {props.children}
    </span>
  );
}
