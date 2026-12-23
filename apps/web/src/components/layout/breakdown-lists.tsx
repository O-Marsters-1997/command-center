import { For } from "solid-js";
import type { JSX } from "@solidjs/web";
import { SpendFigure } from "@cc/ui/spend-figure.tsx";
import type { BreakdownView } from "@cc/wire/insights.ts";

type RowStyle = { list: string; row: string };

function TimeRow(props: { class: string; label: string; value: string; aside?: JSX.Element; width: string }) {
  return (
    <li class={props.class}>
      <span class="flex items-baseline justify-between gap-2">
        <span class="truncate">{props.label}</span>
        <b class="whitespace-nowrap tabular-nums">
          {props.value} <span class="font-normal text-muted">{props.aside}</span>
        </b>
      </span>
      <span class="meter w-full" aria-hidden="true">
        <span class="meter-fill" style={{ width: `${props.width}%` }} />
      </span>
    </li>
  );
}

export function BreakdownLists(props: { breakdown: BreakdownView; totalLabel: string; classes: RowStyle }) {
  return (
    <>
      <ul class={props.classes.list} aria-label="time by stage">
        <For each={props.breakdown.stages}>
          {(s) => <TimeRow class={props.classes.row} label={s.label} value={s.time} width={s.width} />}
        </For>
      </ul>
      <p class="mt-3 mb-0 flex justify-between text-sm text-muted">
        <span>{props.totalLabel}</span>
        <span class="tabular-nums">{props.breakdown.total}</span>
      </p>
      <h3 class="mt-4 mb-2 border-t border-border-soft pt-3 text-sm font-medium text-muted">Steps while building</h3>
      <ul class={props.classes.list} aria-label="time by step">
        <For each={props.breakdown.steps}>
          {(s) => (
            <TimeRow
              class={props.classes.row}
              label={s.step}
              value={s.time}
              aside={
                <>
                  <SpendFigure spend={s.spend} /> · {s.runs === 1 ? "1 run" : `${s.runs} runs`}
                </>
              }
              width={s.width}
            />
          )}
        </For>
      </ul>
      <p class="mt-3 mb-0 flex justify-between text-sm text-muted">
        <span>Between steps</span>
        <span class="tabular-nums">{props.breakdown.between_steps}</span>
      </p>
    </>
  );
}
