import { For, Show } from "solid-js";
import type { GlyphWord } from "@cc/wire/plan.ts";

export type Segment = { word: GlyphWord; count: number; title?: string };

type ProgressProps =
  | { word?: GlyphWord; percent: number; stale?: boolean; label: string; class?: string; segments?: never }
  | { segments: Segment[]; word?: never; percent?: never; stale?: never; label?: never; class?: never };

/**
 * A gauge: a single bar filled to a percentage (`role="meter"`) or a bar of counted segments.
 * @primitive Progress
 */
export function Progress(props: ProgressProps) {
  return (
    <Show
      when={props.segments}
      fallback={
        <span
          data-component="progress"
          class={["meter", props.class]}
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
        <span data-component="progress" class="flex gap-[2px] w-[180px] h-1.5" aria-hidden="true">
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
