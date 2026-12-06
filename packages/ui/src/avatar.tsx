import { tv } from "tailwind-variants";

export const avatar = tv({
  base: "inline-grid flex-none place-items-center size-4 rounded-xs bg-surface-3 text-fg-2 text-xs font-semibold leading-none",
});

/**
 * A small neutral square showing one initial.
 * @primitive Avatar
 */
export function Avatar(props: { initial: string; title?: string }) {
  return (
    <span data-component="avatar" class={avatar()} title={props.title} aria-hidden="true">
      {props.initial}
    </span>
  );
}
