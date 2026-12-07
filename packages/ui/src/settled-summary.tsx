import { For, Show } from "solid-js";
import type { SettledSummary as SettledSummaryView } from "@cc/wire/view.ts";
import { StatusDot } from "./status-dot.tsx";

export type SettledSummaryProps = { summary: SettledSummaryView; age?: string };

/**
 * What a settled ticket ended with: its outcome, the PR it landed as, and the figures it settled with.
 * @primitive SettledSummary
 */
export function SettledSummary(props: SettledSummaryProps) {
  const figures = () => [
    { label: "Launch to merge", value: props.summary.launch_to_merge },
    { label: "Pushes to green", value: props.summary.pushes_to_green },
    { label: "Cost", value: props.summary.cost },
  ];
  return (
    <section
      class="flex flex-col gap-3 rounded-lg bg-raised px-4 py-3.5 shadow-raised"
      aria-label="Settled summary"
      data-component="settled-summary"
    >
      <div class="flex flex-wrap items-center gap-x-3 gap-y-1">
        <span class="flex text-md font-semibold">
          <StatusDot word="done">{props.summary.outcome}</StatusDot>
        </span>
        <Show when={props.summary.pr_path}>
          <a class="font-mono text-sm" href={props.summary.pr_path} target="_blank" rel="noopener">
            {props.summary.pr || "PR"}
          </a>
        </Show>
        <time class="ml-auto font-mono text-xs text-meta" datetime={props.summary.settled.stamp}>
          Settled · {props.age}
        </time>
      </div>
      <dl class="m-0 grid grid-cols-3 gap-2 max-phone:grid-cols-1">
        <For each={figures()}>
          {(f) => (
            <div class="flex flex-col gap-0.5 rounded-lg bg-surface-2 px-3 py-2">
              <dt class="text-xs text-muted">{f.label}</dt>
              <dd class="m-0 font-mono text-md font-semibold tabular-nums">{f.value}</dd>
            </div>
          )}
        </For>
      </dl>
    </section>
  );
}
