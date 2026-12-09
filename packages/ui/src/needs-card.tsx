import { Show } from "solid-js";
import type { JSX } from "@solidjs/web";
import { tv } from "tailwind-variants";
import type { GlyphWord } from "@cc/wire/plan.ts";
import { StatusDot } from "./status-dot.tsx";

const card = tv({
  base: "flex flex-col gap-1.5 rounded-lg px-4 pt-3.5 pb-4",
  variants: {
    tone: {
      attention:
        "[--tone-ink:var(--color-accent-ink)] bg-[color-mix(in_oklab,var(--color-accent),var(--color-raised)_95%)] shadow-[0_0_0_1px_var(--color-accent-line),0_8px_24px_-12px_oklch(0.2_0.01_90/0.18)]",
      failed:
        "[--tone-ink:var(--color-s-failed-ink)] bg-[color-mix(in_oklab,var(--color-s-failed),var(--color-raised)_95%)] shadow-[0_0_0_1px_var(--color-s-failed-line),0_8px_24px_-12px_oklch(0.2_0.01_90/0.18)]",
      quiet: "[--tone-ink:var(--color-fg-2)] bg-raised shadow-raised",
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
      <span class="[&_.glyph]:text-[12px] [&_.glyph]:font-[590] [&_.glyph]:text-(--tone-ink)">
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
