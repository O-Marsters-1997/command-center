import { Show } from "solid-js";
import type { JSX } from "@solidjs/web";
import { tv } from "tailwind-variants";
import type { GlyphWord } from "@cc/wire/plan.ts";
import { StatusDot } from "./status-dot.tsx";

const card = tv({
  base: "flex flex-col gap-1.5 rounded-lg bg-raised px-4 pt-3.5 pb-4 shadow-[0_0_0_1px_var(--color-border)]",
  variants: {
    tone: {
      attention: "[--tone-ink:var(--color-s-attention)]",
      failed: "[--tone-ink:var(--color-s-failed-ink)]",
      quiet: "[--tone-ink:var(--color-fg-2)]",
    },
  },
  defaultVariants: { tone: "attention" },
});

const tones = ["attention", "failed", "quiet"] as const;
const toneOf = (tone: string | undefined) => tones.find((t) => t === tone);

/**
 * The one decision a session is waiting on: what it is, why, and the actions that settle it.
 * @primitive NeedsCard
 */
export function NeedsCard(props: {
  tone?: string;
  glyph: GlyphWord;
  word: string;
  title: string;
  why?: string;
  children?: JSX.Element;
}) {
  return (
    <section data-component="needs-card" class={card({ tone: toneOf(props.tone) })} aria-label={props.word}>
      <span class="text-[12px] [--glyph-fg:var(--tone-ink)] [--glyph-weight:var(--font-weight-semibold)]">
        <StatusDot word={props.glyph}>{props.word}</StatusDot>
      </span>
      <h2 data-part="title" class="m-0 text-title font-semibold tracking-[-0.01em] text-balance text-fg">{props.title}</h2>
      <Show when={props.why}>
        <p data-part="why" class="m-0 max-w-[62ch] text-[13.5px] leading-[1.55] text-pretty text-fg-2">{props.why}</p>
      </Show>
      <Show when={props.children}>
        <div data-part="actions" class="mt-2 flex flex-wrap gap-2 max-phone:flex-col max-phone:items-stretch max-phone:[&>*]:h-11 max-phone:[&>*]:text-md">
          {props.children}
        </div>
      </Show>
    </section>
  );
}
