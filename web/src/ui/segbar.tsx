import { For } from "solid-js";
import type { GlyphWord } from "../wire/plan.ts";

export type Segment = { word: GlyphWord; count: number; title?: string };

export function Segbar(props: { segments: Segment[] }) {
  return (
    <span class="segbar" aria-hidden="true">
      <For each={props.segments}>
        {(segment) => (
          <span
            class="segbar-segment"
            data-glyph={segment.word}
            title={segment.title ? `${segment.title}, ${segment.count}` : undefined}
            style={{ "flex-grow": segment.count }}
          />
        )}
      </For>
    </span>
  );
}
