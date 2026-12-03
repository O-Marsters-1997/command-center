import type { JSX } from "@solidjs/web";
import { tv } from "tailwind-variants";
import type { GlyphWord } from "@cc/wire/plan.ts";

export const badge = tv({
  base: [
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
});

/** A compact status pill whose tint follows the glyph word. */
export function Badge(props: { glyph: GlyphWord; title?: string; children?: JSX.Element }) {
  return (
    <span class={badge()} data-glyph={props.glyph} title={props.title}>
      {props.children}
    </span>
  );
}
