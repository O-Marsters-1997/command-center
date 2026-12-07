import type { JSX } from "@solidjs/web";
import { tv } from "tailwind-variants";
import type { GlyphWord } from "@cc/wire/plan.ts";

export const alert = tv({
  base: "m-0 flex items-center gap-2.5 rounded-lg px-3.5 py-2.5 bg-[color-mix(in_oklab,var(--glyph,var(--color-border-strong)),var(--color-raised)_92%)] text-fg-2 shadow-[0_0_0_1px_color-mix(in_oklab,var(--glyph,var(--color-border-strong)),var(--color-raised)_60%)]",
  variants: {
    note: { true: "shadow-none rounded-sm bg-surface-2" },
  },
});

export type ConnectionNotice = { word: "failed" | "attention"; text: string };

/**
 * A full-width message strip coloured by its glyph word; a failed word announces as an alert.
 * @primitive Alert
 */
export function Alert(props: {
  word: GlyphWord;
  /** Renders a quiet, uncoloured note instead of the tinted strip. */
  note?: boolean;
  class?: string;
  children?: JSX.Element;
}) {
  return (
    <p
      class={alert({ note: props.note, class: props.class })}
      data-component="alert"
      data-glyph={props.word}
      role={props.word === "failed" ? "alert" : "status"}
    >
      {props.children}
    </p>
  );
}
