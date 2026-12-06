import type { JSX } from "@solidjs/web";
import type { GlyphWord } from "@cc/wire/plan.ts";

/**
 * A block; with a glyph `word` it gains a left edge bar in that word's colour.
 * @primitive Card
 */
export function Card(props: { word?: GlyphWord; class?: string; children?: JSX.Element }) {
  return (
    <div
      data-component="card"
      class={[props.word && "shadow-[inset_3px_0_0_var(--glyph,var(--color-s-queued))]", props.class]}
      data-glyph={props.word}
    >
      {props.children}
    </div>
  );
}
