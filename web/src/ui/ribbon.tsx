import type { JSX } from "@solidjs/web";
import type { GlyphWord } from "../wire/plan.ts";

export function Ribbon(props: { word: GlyphWord; children?: JSX.Element }) {
  return (
    <div class="shadow-[inset_3px_0_0_var(--glyph,var(--color-s-queued))]" data-glyph={props.word}>
      {props.children}
    </div>
  );
}
