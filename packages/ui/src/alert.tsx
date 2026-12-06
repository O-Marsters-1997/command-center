import type { JSX } from "@solidjs/web";
import { tv } from "tailwind-variants";
import type { GlyphWord } from "@cc/wire/plan.ts";

export const alert = tv({
  base: "m-0 px-4 py-2 border-b border-border bg-[color-mix(in_oklab,var(--glyph,var(--color-s-queued))_12%,transparent)] text-[color:var(--glyph,var(--color-s-queued))] shadow-[inset_3px_0_0_var(--glyph,var(--color-s-queued))]",
  variants: {
    note: { true: "border-0 shadow-none rounded-sm bg-surface-2 text-fg-2" },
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
