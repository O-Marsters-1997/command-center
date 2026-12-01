import type { JSX } from "@solidjs/web";
import type { GlyphWord } from "../wire/plan.ts";

export function Banner(props: { word: GlyphWord; note?: boolean; class?: string; children?: JSX.Element }) {
  return (
    <p
      class={[props.class, "banner", "ribbon", { note: props.note }]}
      data-glyph={props.word}
      role={props.word === "failed" ? "alert" : "status"}
    >
      {props.children}
    </p>
  );
}
