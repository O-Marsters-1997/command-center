import { tv } from "tailwind-variants";

export const skeleton = tv({
  base: "block h-4 w-full rounded-sm bg-surface-2 motion-safe:animate-pulse",
});

/**
 * A placeholder bar for content still loading; `label` is announced to screen readers.
 * @primitive Skeleton
 */
export function Skeleton(props: { label: string; class?: string }) {
  return (
    <span data-component="skeleton" role="status" class={skeleton({ class: props.class })}>
      <span class="sr-only">{props.label}</span>
    </span>
  );
}
