import type { JSX } from "@solidjs/web";

/**
 * The message for a successful fetch that returned nothing.
 * @primitive EmptyState
 */
export function EmptyState(props: { class?: string; children?: JSX.Element }) {
  return <p data-component="empty-state" class={["text-muted", props.class]}>{props.children}</p>;
}
