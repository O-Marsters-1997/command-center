import type { JSX } from "@solidjs/web";
import type { GlyphWord } from "@cc/wire/plan.ts";

/** A block with a left edge bar in its glyph word's colour. */
export function Ribbon(props: { word: GlyphWord; children?: JSX.Element }) {
  return (
    <div class="shadow-[inset_3px_0_0_var(--glyph,var(--color-s-queued))]" data-glyph={props.word}>
      {props.children}
    </div>
  );
}
