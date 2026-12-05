import { For, Show } from "solid-js";
import { Progress } from "@cc/ui/progress.tsx";
import { StatusDot } from "@cc/ui/status-dot.tsx";
import { sectionCount } from "../../lib/page-styles.ts";
import type { Factory, FeatureWaves as FeatureWavesView, Row } from "@cc/wire/view.ts";

const list = "m-0 grid list-none gap-1.5 p-0";
const rowClass =
  "flex items-center gap-3 rounded-lg border border-border-soft bg-surface px-3 py-2 text-inherit no-underline hover:border-border-strong hover:no-underline";

function TicketRow(props: { row: Row; pos?: number; line: string }) {
  return (
    <li>
      <a class={rowClass} href={props.row.session_path}>
        <Show when={props.pos}>
          <span class="w-5 font-mono text-xs text-meta">{props.pos}</span>
        </Show>
        <StatusDot word={props.row.glyph} pulse={props.row.alive} title={props.row.label} />
        <span class="grid min-w-0 flex-1 gap-0.5">
          <b class="truncate text-sm font-medium">{props.row.title || "Untitled"}</b>
          <span class="truncate text-xs text-muted">
            <span class="font-mono">{props.row.ref}</span> · {props.line}
          </span>
        </span>
      </a>
    </li>
  );
}

function FeatureWaves(props: { feature: FeatureWavesView }) {
  return (
    <li>
      <a class={`${rowClass} grid gap-1.5`} href={props.feature.path}>
        <span class="flex items-baseline gap-2 text-sm">
          <b class="font-medium">{props.feature.name}</b>
          <span class="ml-auto text-xs text-muted">{props.feature.line}</span>
        </span>
        <Progress word="done" percent={props.feature.pct} label={`${props.feature.name} merged`} />
        <span class="flex flex-wrap gap-x-3 gap-y-1 text-xs text-muted">
          <For each={props.feature.waves}>
            {(wave) => (
              <StatusDot word={wave.glyph}>
                {wave.name} · {wave.line}
              </StatusDot>
            )}
          </For>
        </span>
        <Show when={props.feature.next}>
          <span class="text-xs text-muted">{props.feature.next}</span>
        </Show>
      </a>
    </li>
  );
}

export function QueueTab(props: { view: Factory }) {
  return (
    <div class="grid gap-6 min-[1100px]:grid-cols-[minmax(0,1fr)_300px]">
      <div class="grid min-w-0 gap-6">
        <dl class="m-0 grid grid-cols-2 gap-3 min-[761px]:grid-cols-5">
          <For each={props.view.kpis}>
            {(kpi) => (
              <div class="rounded-lg border border-border-soft bg-surface px-3 py-2">
                <dt class="text-xs text-muted">{kpi.label}</dt>
                <dd class="m-0 text-lg font-semibold">{kpi.value}</dd>
                <dd class="m-0 text-xs text-muted">{kpi.sub}</dd>
              </div>
            )}
          </For>
        </dl>
        <section aria-labelledby="fq-up-next">
          <h2 id="fq-up-next" class="mb-1 text-md font-semibold">
            Up next <span class={sectionCount}>{props.view.queue.length}</span>
          </h2>
          <p class="mb-2 text-xs text-muted">
            What the loop launches next, in order. Ready tickets take a free slot; armed ones launch when their
            blockers merge.
          </p>
          <ul class={list}>
            <For
              each={props.view.queue}
              fallback={<li class="text-sm text-muted">Nothing is queued to launch</li>}
            >
              {(item) => <TicketRow row={item.row} pos={item.pos} line={item.line} />}
            </For>
          </ul>
        </section>
        <section aria-labelledby="fq-waiting">
          <h2 id="fq-waiting" class="mb-1 text-md font-semibold">
            Waiting on blockers <span class={sectionCount}>{props.view.waiting.length}</span>
          </h2>
          <p class="mb-2 text-xs text-muted">Each ticket launches once the tickets blocking it have merged.</p>
          <ul class={list}>
            <For
              each={props.view.waiting}
              fallback={<li class="text-sm text-muted">Nothing waiting on a blocker</li>}
            >
              {(row) => <TicketRow row={row} line={row.detail || row.label} />}
            </For>
          </ul>
        </section>
        <section aria-labelledby="fq-waves">
          <h2 id="fq-waves" class="mb-2 text-md font-semibold">
            Waves by feature
          </h2>
          <ul class={list}>
            <For each={props.view.waves} fallback={<li class="text-sm text-muted">No waves in flight</li>}>
              {(feature) => <FeatureWaves feature={feature} />}
            </For>
          </ul>
        </section>
      </div>
      <aside aria-label="Concurrency" class="grid content-start gap-2">
        <h2 class="flex items-baseline justify-between text-md font-semibold">
          Slots <span class="text-xs font-normal text-muted">{props.view.slots.aside}</span>
        </h2>
        <Progress word="running" percent={props.view.slots.pct} label="Agent slots in use" />
        <ul class={list}>
          <For each={props.view.slots.running}>
            {(row) => (
              <li class="flex items-center gap-2 rounded-lg border border-border-soft bg-surface px-3 py-2">
                <StatusDot word={row.glyph} pulse={row.alive} title={row.label} />
                <span class="grid min-w-0 flex-1">
                  <span class="truncate text-sm font-medium">{row.title || "Untitled"}</span>
                  <span class="truncate text-xs text-muted">
                    <span class="font-mono">{row.ref}</span> · {row.project}
                  </span>
                </span>
                <span class="text-xs text-muted">{row.elapsed}</span>
              </li>
            )}
          </For>
          <Show when={props.view.slots.free > 0}>
            <li class="grid gap-0.5 rounded-lg border border-dashed border-border-soft px-3 py-2">
              <span class="text-sm">{props.view.slots.free} free</span>
              <Show when={props.view.slots.free_note}>
                <span class="text-xs text-muted">{props.view.slots.free_note}</span>
              </Show>
            </li>
          </Show>
        </ul>
      </aside>
    </div>
  );
}
