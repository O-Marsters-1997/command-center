import { For } from "solid-js";
import type { GlyphWord } from "@cc/wire/plan.ts";

export type Segment = { word: GlyphWord; count: number; title?: string };

/** A segmented bar, each segment sized by its count and coloured by its glyph word. */
export function Segbar(props: { segments: Segment[] }) {
  return (
    <span class="flex gap-[2px] w-[180px] h-1.5" aria-hidden="true">
      <For each={props.segments}>
        {(segment) => (
          <span
            class="block min-w-[2px] rounded-[2px] bg-[var(--glyph,var(--color-s-queued))]"
            data-glyph={segment.word}
            title={segment.title ? `${segment.title}, ${segment.count}` : undefined}
            style={{ "flex-grow": segment.count }}
          />
        )}
      </For>
    </span>
  );
}
