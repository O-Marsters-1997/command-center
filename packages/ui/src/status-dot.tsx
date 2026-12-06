import type { JSX } from "@solidjs/web";
import type { GlyphWord } from "@cc/wire/plan.ts";

/**
 * The state mark for a glyph word, coloured through the glyph class family.
 * @primitive StatusDot
 */
export function StatusDot(props: { word: GlyphWord; pulse?: boolean; title?: string; children?: JSX.Element }) {
  return (
    <span
      data-component="status-dot"
      class={["glyph", `glyph-${props.word}`, { "glyph-pulse": props.pulse }]}
      data-glyph={props.word}
      title={props.title}
    >
      {props.children}
    </span>
  );
}
