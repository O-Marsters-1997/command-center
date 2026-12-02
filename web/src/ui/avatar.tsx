import { tv } from "tailwind-variants";

export const avatar = tv({
  base: "inline-grid flex-none place-items-center size-4 rounded-[3px] bg-surface-3 text-fg-2 text-2xs font-semibold leading-none data-[hue=1]:bg-hue-1 data-[hue=1]:text-hue-1-ink data-[hue=2]:bg-hue-2 data-[hue=2]:text-hue-2-ink data-[hue=3]:bg-hue-3 data-[hue=3]:text-hue-3-ink",
});

/** A small square showing one initial, tinted by a hue slot. */
export function Avatar(props: {
  initial: string;
  /** Hue slot 1 to 3; omitted renders the neutral surface. */
  hue?: number | undefined;
  title?: string;
}) {
  return (
    <span class={avatar()} data-hue={props.hue} title={props.title} aria-hidden="true">
      {props.initial}
    </span>
  );
}
