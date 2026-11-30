import { For } from "solid-js";
import type { GlyphWord } from "../wire/plan.ts";

export type Segment = { word: GlyphWord; count: number };

export function Segbar(props: { segments: Segment[] }) {
  return (
    <span class="segbar" aria-hidden="true">
      <For each={props.segments}>
        {(segment) => (
          <span class="segbar-segment" data-glyph={segment.word} style={{ "flex-grow": segment.count }} />
        )}
      </For>
    </span>
  );
}
