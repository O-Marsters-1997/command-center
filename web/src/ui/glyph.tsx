import type { JSX } from "@solidjs/web";
import type { GlyphWord } from "../wire/plan.ts";

export function Glyph(props: { word: GlyphWord; pulse?: boolean; title?: string; children?: JSX.Element }) {
  return (
    <span
      class={["glyph", `glyph-${props.word}`, { "glyph-pulse": props.pulse }]}
      data-glyph={props.word}
      title={props.title}
    >
      {props.children}
    </span>
  );
}
