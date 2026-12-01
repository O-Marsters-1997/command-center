import type { JSX } from "@solidjs/web";
import type { GlyphWord } from "../wire/plan.ts";

export function Ribbon(props: { word: GlyphWord; children?: JSX.Element }) {
  return (
    <div class="ribbon" data-glyph={props.word}>
      {props.children}
    </div>
  );
}
