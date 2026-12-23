import { For, Show } from "solid-js";
import type { JSX } from "@solidjs/web";
import { Collapsible } from "@cc/ui/collapsible.tsx";
import { Icon } from "@cc/ui/icon.tsx";
import { SpendFigure } from "@cc/ui/spend-figure.tsx";
import type { BreakdownView, StepTimeView } from "@cc/wire/insights.ts";

type RowStyle = { list: string; row: string };

function RowBody(props: { lead?: JSX.Element; label: string; value: string; aside?: JSX.Element; width: string }) {
  return (
    <>
      <span class="flex items-baseline justify-between gap-2">
        <span class="truncate">
          {props.lead}
          {props.label}
        </span>
        <b class="whitespace-nowrap tabular-nums">
          {props.value} <span class="font-normal text-muted">{props.aside}</span>
        </b>
      </span>
      <span class="meter w-full" aria-hidden="true">
        <span class="meter-fill" style={{ width: `${props.width}%` }} />
      </span>
    </>
  );
}

const runCount = (runs: number) => (runs === 1 ? "1 run" : `${runs} runs`);

function StepRow(props: { class: string; step: StepTimeView }) {
  const body = (lead?: JSX.Element) => (
    <RowBody
      lead={lead}
      label={props.step.step}
      value={props.step.time}
      aside={
        <>
          <SpendFigure spend={props.step.spend} /> · {runCount(props.step.runs)}
        </>
      }
      width={props.step.width}
    />
  );
  return (
    <Show when={props.step.repeats?.length} fallback={<li class={props.class}>{body()}</li>}>
      <li>
        <Collapsible
          summaryClass={[props.class, "list-none [&::-webkit-details-marker]:hidden"].join(" ")}
          summary={body(
            <Icon name="chev" class="mr-1 inline size-3.5 text-meta [details[open]>summary_&]:rotate-90" />,
          )}
        >
          <ul class="m-0 mt-2 list-none border-l border-border-soft p-0 pl-3 text-sm" aria-label="repeat runs">
            <For each={props.step.repeats}>
              {(r) => (
                <li class="flex items-baseline justify-between gap-2">
                  <span class="truncate">{r.cause}</span>
                  <span class="whitespace-nowrap tabular-nums">
                    {r.time}{" "}
                    <span class="text-muted">
                      <SpendFigure spend={r.spend} /> · {runCount(r.runs)}
                    </span>
                  </span>
                </li>
              )}
            </For>
          </ul>
        </Collapsible>
      </li>
    </Show>
  );
}

export function BreakdownLists(props: { breakdown: BreakdownView; totalLabel: string; classes: RowStyle }) {
  return (
    <>
      <ul class={props.classes.list} aria-label="time by stage">
        <For each={props.breakdown.stages}>
          {(s) => (
            <li class={props.classes.row}>
              <RowBody label={s.label} value={s.time} width={s.width} />
            </li>
          )}
        </For>
      </ul>
      <p class="mt-3 mb-0 flex justify-between text-sm text-muted">
        <span>{props.totalLabel}</span>
        <span class="tabular-nums">{props.breakdown.total}</span>
      </p>
      <h3 class="mt-4 mb-2 border-t border-border-soft pt-3 text-sm font-medium text-muted">Steps while building</h3>
      <ul class={props.classes.list} aria-label="time by step">
        <For each={props.breakdown.steps}>{(s) => <StepRow class={props.classes.row} step={s} />}</For>
      </ul>
      <p class="mt-3 mb-0 flex justify-between text-sm text-muted">
        <span>Between steps</span>
        <span class="tabular-nums">{props.breakdown.between_steps}</span>
      </p>
    </>
  );
}
