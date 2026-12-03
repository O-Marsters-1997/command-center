import type { GlyphWord } from "@cc/wire/plan.ts";

/** A horizontal gauge filled to a percentage, exposed as `role="meter"`. */
export function Meter(props: {
  word?: GlyphWord;
  /** Fill from 0 to 100. */
  percent: number;
  /** Marks the reading as out of date. */
  stale?: boolean;
  label: string;
}) {
  return (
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
  );
}
