import { For, Show } from "solid-js";
import type { GlyphWord } from "@cc/wire/plan.ts";

export type Segment = { word: GlyphWord; count: number; title?: string };

type ProgressProps = {
  word?: GlyphWord;
  /** Fill from 0 to 100; a single bar. Omit with `segments` for a segmented bar. */
  percent?: number;
  /** Marks a single reading as out of date. */
  stale?: boolean;
  label?: string;
  /** Each segment sized by its count and coloured by its glyph word. */
  segments?: Segment[];
};

/** A gauge: a single bar filled to a percentage (`role="meter"`) or a bar of counted segments. */
export function Progress(props: ProgressProps) {
  return (
    <Show
      when={props.segments}
      fallback={
        <span
          class="meter"
          data-glyph={props.word}
          data-stale={props.stale ? "" : undefined}
          role="meter"
          aria-label={props.label}
          aria-valuemin={0}
          aria-valuemax={100}
          aria-valuenow={props.percent}
        >
          <span class="meter-fill" style={{ width: `${props.percent}%` }} />
        </span>
      }
    >
      {(segments) => (
        <span class="flex gap-[2px] w-[180px] h-1.5" aria-hidden="true">
          <For each={segments()}>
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
      )}
    </Show>
  );
}
