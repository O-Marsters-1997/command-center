import { For, Show } from "solid-js";
import { Card } from "@cc/ui/card.tsx";
import { Icon } from "@cc/ui/icon.tsx";
import { Kpi } from "@cc/ui/kpi.tsx";
import { KpiStrip } from "@cc/ui/kpi-strip.tsx";
import { ListRow } from "@cc/ui/list-row.tsx";
import { Progress } from "@cc/ui/progress.tsx";
import { StatusDot } from "@cc/ui/status-dot.tsx";
import { SectionHead } from "@cc/ui/section-head.tsx";
import type { Factory, FeatureWaves as FeatureWavesView, Row } from "@cc/wire/view.ts";

const list =
  "m-0 list-none overflow-hidden rounded-lg bg-raised p-0 shadow-[0_0_0_1px_var(--color-border)] [&>li+li]:border-t [&>li+li]:border-border-soft";
const note = "-mt-1 mb-2 max-w-[70ch] text-sm text-muted";
const column = "flex min-w-0 flex-col gap-8";
const empty = "px-3.5 py-3 text-sm text-muted";
const slot = "flex min-h-10 items-center gap-2.5 py-1";

function TicketRow(props: { row: Row; pos?: number; line: string }) {
  return (
    <li>
      <ListRow
        href={props.row.session_path}
        class="gap-2.5!"
        lead={
          <span class="flex items-center gap-2.5">
            <span data-part="q-pos" class="w-3 flex-none text-right text-sm text-meta tabular-nums">
              {props.pos || ""}
            </span>
            <StatusDot word={props.row.glyph} pulse={props.row.alive} title={props.row.label} />
          </span>
        }
        title={props.row.title || "Untitled"}
        reference={props.row.ref}
        meta={[props.row.label, props.line, props.row.feature_title].filter(Boolean)}
      />
    </li>
  );
}

function FeatureWaves(props: { feature: FeatureWavesView }) {
  return (
    <li>
      <a
        class="flex flex-col gap-2 px-3.5 py-3 text-inherit no-underline transition-colors duration-(--motion-fast) ease-(--ease-out) hover:bg-hover hover:no-underline"
        href={props.feature.path}
      >
        <span class="flex min-w-0 justify-between gap-2">
          <b class="min-w-0 truncate font-medium">{props.feature.name}</b>
          <span class="text-sm whitespace-nowrap text-meta">{props.feature.line}</span>
        </span>
        <Progress word="done" percent={props.feature.pct} label={`${props.feature.name} merged`} />
        <span data-part="fw-waves" class="flex flex-wrap gap-x-4 gap-y-1 text-sm">
          <For each={props.feature.waves}>
            {(wave) => (
              <StatusDot word={wave.glyph}>
                {wave.name} · {wave.line}
              </StatusDot>
            )}
          </For>
        </span>
        <span class="flex items-center gap-1.5 text-sm text-muted">
          <Icon name="chev" class="size-3 text-meta" />
          {props.feature.next}
        </span>
      </a>
    </li>
  );
}

export function QueueTab(props: { view: Factory }) {
  return (
    <div class="flex flex-col gap-6">
      <KpiStrip class="[--kpi-cols:5] max-phone:[--kpi-cols:2]">
        <For each={props.view.kpis}>{(kpi) => <Kpi label={kpi.label} value={kpi.value} sub={kpi.sub} />}</For>
      </KpiStrip>
      <div
        data-part="queue-cols"
        class="grid grid-cols-[minmax(0,1fr)_320px] items-start gap-8 max-phone:grid-cols-[minmax(0,1fr)] max-phone:gap-6"
      >
        <div class={column}>
          <section aria-label="Up next">
            <SectionHead title="Up next" count={props.view.queue.length} />
            <p class={note}>
              What the loop launches next, in order. Ready tickets take a free slot; armed ones launch when their
              blockers merge.
            </p>
            <ul class={list}>
              <For each={props.view.queue} fallback={<li class={empty}>Nothing is queued to launch</li>}>
                {(item) => <TicketRow row={item.row} pos={item.pos} line={item.line} />}
              </For>
            </ul>
          </section>
          <section aria-label="Waiting on blockers">
            <SectionHead title="Waiting on blockers" count={props.view.waiting.length} />
            <p class={note}>Each ticket launches once the tickets blocking it have merged.</p>
            <ul class={list}>
              <For each={props.view.waiting} fallback={<li class={empty}>Nothing waiting on a blocker</li>}>
                {(row) => <TicketRow row={row} line={row.detail} />}
              </For>
            </ul>
          </section>
          <section aria-label="Waves by feature">
            <SectionHead title="Waves by feature" />
            <ul data-part="fw" class={list}>
              <For each={props.view.waves} fallback={<li class={empty}>No waves in flight</li>}>
                {(feature) => <FeatureWaves feature={feature} />}
              </For>
            </ul>
          </section>
        </div>
        <aside aria-label="Concurrency" class={`${column} sticky top-0 max-phone:static`}>
          <Card class="rounded-lg bg-raised px-4 py-3.5 shadow-[0_0_0_1px_var(--color-border)]">
            <div class="mb-2.5 flex items-baseline gap-2">
              <h2 class="m-0 text-ui font-semibold">Slots</h2>
              <span class="ml-auto text-sm text-meta">{props.view.slots.aside}</span>
            </div>
            <Progress word="running" percent={props.view.slots.pct} label="Agent slots in use" />
            <ul data-part="slots" class="m-0 mt-2.5 flex list-none flex-col p-0 [&>li+li]:border-t [&>li+li]:border-border-soft">
              <For each={props.view.slots.running}>
                {(row) => (
                  <li data-part="slot" class={slot}>
                    <StatusDot word={row.glyph} pulse={row.alive} title={row.label} />
                    <span class="flex min-w-0 flex-1 flex-col">
                      <span class="truncate text-fg-2">{row.title || "Untitled"}</span>
                      <span class="truncate text-sm text-meta">
                        {row.ref} · {row.project}
                      </span>
                    </span>
                    <span class="text-sm text-meta tabular-nums">{row.elapsed}</span>
                  </li>
                )}
              </For>
              <Show when={props.view.slots.free > 0}>
                <li data-part="slot" class={slot}>
                  <span
                    class="size-3.5 flex-none rounded-full border-[1.5px] border-dashed border-border-strong"
                    aria-hidden="true"
                  />
                  <span class="flex min-w-0 flex-1 flex-col">
                    <span class="truncate text-muted">{props.view.slots.free} free</span>
                    <Show when={props.view.slots.free_note}>
                      <span class="truncate text-sm text-meta">{props.view.slots.free_note}</span>
                    </Show>
                  </span>
                </li>
              </Show>
            </ul>
          </Card>
        </aside>
      </div>
    </div>
  );
}
