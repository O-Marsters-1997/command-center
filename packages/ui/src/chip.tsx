import type { JSX } from "@solidjs/web";
import { tv } from "tailwind-variants";

export const chip = tv({
  base: "inline-flex items-center gap-[5px] rounded-full border bg-surface font-medium whitespace-nowrap",
  variants: {
    tone: { default: "border-border text-fg-2", soft: "border-border-soft text-muted" },
    size: { default: "h-[22px] px-2 text-xs", compact: "h-[18px] px-1.5 font-mono text-[11px]" },
  },
  defaultVariants: { tone: "default", size: "default" },
});

type ChipProps = {
  tone?: "default" | "soft";
  size?: "default" | "compact";
  class?: string;
  children?: JSX.Element;
};

/** A rounded outline label for short metadata such as a branch or count. */
export function Chip(props: ChipProps) {
  return <span class={chip({ tone: props.tone, size: props.size, class: props.class })}>{props.children}</span>;
}
