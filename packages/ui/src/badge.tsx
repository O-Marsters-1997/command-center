import type { JSX } from "@solidjs/web";
import { tv } from "tailwind-variants";
import type { GlyphWord } from "@cc/wire/plan.ts";

export const badge = tv({
  variants: {
    variant: {
      status: [
        "inline-flex h-[22px] items-center gap-1.5 rounded-sm bg-surface-2 pr-2 pl-[5px] text-xs font-medium whitespace-nowrap text-fg-2",
        "[&_.glyph]:text-inherit [&_.glyph::before]:size-3",
        "[&_.glyph:not(.glyph-done,.glyph-failed)::before]:p-[1.5px] [&_.glyph-done::before]:p-0 [&_.glyph-failed::before]:p-0",
        "[&_.glyph-done::after]:left-[3.8px] [&_.glyph-failed::after]:left-1.5 [&_.glyph-failed::after]:w-[5px]",
        "data-[glyph=attention]:bg-accent-soft data-[glyph=attention]:text-[color-mix(in_oklab,var(--color-accent),var(--color-ink)_10%)]",
        "data-[glyph=failed]:bg-s-failed-soft data-[glyph=failed]:text-[color-mix(in_oklab,var(--color-s-failed),var(--color-ink)_15%)]",
        "data-[glyph=done]:bg-s-done-soft data-[glyph=done]:text-[color-mix(in_oklab,var(--color-s-done),var(--color-ink)_30%)]",
        "data-[glyph=running]:bg-s-running-soft data-[glyph=running]:text-[color-mix(in_oklab,var(--color-s-running),var(--color-ink)_50%)]",
        "data-[glyph=pending]:bg-s-running-soft data-[glyph=pending]:text-[color-mix(in_oklab,var(--color-s-running),var(--color-ink)_50%)]",
        "data-[glyph=checking]:bg-s-running-soft data-[glyph=checking]:text-[color-mix(in_oklab,var(--color-s-running),var(--color-ink)_50%)]",
      ],
      outline: "inline-flex items-center gap-[5px] rounded-full border bg-surface font-medium whitespace-nowrap",
      flag: "flag",
      warning: "flag flag-warning",
    },
    tone: { default: "", soft: "" },
    size: { default: "", compact: "" },
  },
  compoundVariants: [
    { variant: "outline", tone: "default", class: "border-border text-fg-2" },
    { variant: "outline", tone: "soft", class: "border-border-soft text-muted" },
    { variant: "outline", size: "default", class: "h-[22px] px-2 text-xs" },
    { variant: "outline", size: "compact", class: "h-[18px] px-1.5 font-mono text-[11px]" },
  ],
  defaultVariants: { variant: "status", tone: "default", size: "default" },
});

type BadgeProps = {
  /** `status` tints by `glyph`; `outline` is a tag-like label; `flag` and `warning` are ticket conditions. */
  variant?: "status" | "outline" | "flag" | "warning";
  glyph?: GlyphWord;
  tone?: "default" | "soft";
  size?: "default" | "compact";
  title?: string;
  class?: string;
  children?: JSX.Element;
};

/** A compact label: a status pill tinted by its glyph word, an outline tag or a ticket flag. */
export function Badge(props: BadgeProps) {
  return (
    <span
      class={badge({ variant: props.variant, tone: props.tone, size: props.size, class: props.class })}
      data-glyph={props.glyph}
      title={props.title}
    >
      {props.children}
    </span>
  );
}
