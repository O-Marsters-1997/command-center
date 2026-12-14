import { createEffect, createSignal, Errored, For, Loading, onSettled, Show } from "solid-js";
import type { JSX } from "@solidjs/web";
import { useLocation, useNavigate } from "@solidjs/router";
import { Alert } from "@cc/ui/alert.tsx";
import { Icon } from "@cc/ui/icon.tsx";
import { brushSpan, move, settleMs, spanPath, unix } from "./memory-chart-logic.ts";
import { isField } from "../../../primitives/keys.ts";
import { useView } from "../../../api/views.ts";
import type { MemoryChart } from "@cc/wire/view.ts";

const stepClass = "inline-grid size-7 place-items-center rounded-sm text-icon no-underline hover:bg-hover hover:text-fg";
const barSelector = "#mem a[data-bar]";

function Step(props: { path: string | null; label: string; children: JSX.Element }) {
  return (
    <Show
      when={props.path}
      fallback={
        <span class={`${stepClass} opacity-40 hover:bg-transparent`} aria-disabled="true" aria-label={props.label}>
          {props.children}
        </span>
      }
    >
      {(path) => (
        <a class={stepClass} href={path()} aria-label={props.label}>
          {props.children}
        </a>
      )}
    </Show>
  );
}

const captionClass = "m-0 mt-2.5 flex flex-wrap items-baseline gap-x-2.5 gap-y-1 text-fg-2";

type Caption = NonNullable<MemoryChart["caption"]>;

function CaptionLine(props: { caption: Caption }) {
  return (
    <>
      <span class="text-sm tabular-nums text-muted">{props.caption.label}</span>
      <Show when={props.caption.gb} fallback="No samples.">
        <b class={["font-semibold tabular-nums", { "text-[var(--color-s-failed)]": props.caption.spike }]}>
          {props.caption.gb}
        </b>
        <Show when={props.caption.culprit} fallback="No agents running.">
          {(culprit) => (
            <span>
              Mostly <code class="font-mono text-[0.9em]">{culprit().Name}</code> across {culprit().Runs} run
              {culprit().Runs === 1 ? "" : "s"}.
            </span>
          )}
        </Show>
      </Show>
    </>
  );
}

function Chart(props: { chart: MemoryChart }) {
  const navigate = useNavigate();
  const location = useLocation();
  const [pending, setPending] = createSignal<number | null>(null);
  const selectedIndex = () => props.chart.bars.findIndex((bar) => bar.selected);
  const shown = () => pending() ?? selectedIndex();
  let timer: ReturnType<typeof setTimeout> | undefined;
  let dragFrom: number | null = null;

  createEffect(selectedIndex, () => {
    setPending(null);
  });

  const settle = (path: string) => {
    clearTimeout(timer);
    timer = setTimeout(() => navigate(path), settleMs);
  };

  const step = (dir: -1 | 1) => {
    const bars = props.chart.bars;
    const m = move(Math.max(shown(), 0), dir, bars.length);
    if (m.kind === "select") {
      const bar = bars[m.index];
      if (!bar) return;
      setPending(m.index);
      settle(bar.path);
      return;
    }
    const panPath = m.dir < 0 ? props.chart.pan_prev_path : props.chart.pan_next_path;
    if (panPath) settle(panPath);
  };

  const barIndex = (e: PointerEvent): number | null => {
    const bar = e.target instanceof Element ? e.target.closest<HTMLElement>(barSelector) : null;
    return bar ? Number(bar.dataset.bar) : null;
  };

  onSettled(() => {
    const onKey = (e: KeyboardEvent) => {
      const dir = e.key === "ArrowLeft" ? -1 : e.key === "ArrowRight" ? 1 : 0;
      if (dir === 0 || e.altKey || e.ctrlKey || e.metaKey || e.shiftKey) return;
      if (e.target instanceof Element && isField(e.target)) return;
      if (props.chart.bars.length === 0) return;
      e.preventDefault();
      step(dir);
    };
    const onDown = (e: PointerEvent) => {
      dragFrom = e.pointerType === "touch" || e.button !== 0 ? null : barIndex(e);
    };
    const onCancel = () => {
      dragFrom = null;
    };
    const onUp = (e: PointerEvent) => {
      const start = dragFrom;
      dragFrom = null;
      const end = barIndex(e);
      if (start === null || end === null || start === end) return;
      const spans = props.chart.bars.map((bar) => ({ from: unix(bar.start), to: unix(bar.end) }));
      const span = brushSpan(spans, start, end);
      const first = spans[0];
      const last = spans[spans.length - 1];
      if (first?.from === span.from && last?.to === span.to) return;
      navigate(spanPath(location.pathname, location.search, span));
    };
    document.addEventListener("keydown", onKey);
    document.addEventListener("pointerdown", onDown);
    document.addEventListener("pointercancel", onCancel);
    document.addEventListener("pointerup", onUp);
    return () => {
      clearTimeout(timer);
      document.removeEventListener("keydown", onKey);
      document.removeEventListener("pointerdown", onDown);
      document.removeEventListener("pointercancel", onCancel);
      document.removeEventListener("pointerup", onUp);
    };
  });

  return (
    <>
      <div class="mb-2.5 flex flex-wrap items-baseline gap-2">
        <h3 id="mem-h" class="m-0 text-ui font-semibold text-fg">
          {props.chart.title}
        </h3>
        <span class="ml-auto text-sm text-meta">{props.chart.note}</span>
      </div>
      <div class="mb-3 flex items-center gap-2">
        <nav class="inline-flex gap-0.5 rounded-sm bg-hover p-0.5" aria-label="Time range">
          <For each={props.chart.presets}>
            {(preset) => (
              <a
                class={[
                  "inline-flex h-[26px] items-center rounded-xs px-2.5 font-[510] no-underline",
                  preset.current
                    ? "bg-raised text-fg shadow-[0_0_0_1px_var(--color-border),0_1px_2px_oklch(0.2_0.01_90/0.05)]"
                    : "text-muted hover:text-fg",
                ]}
                href={preset.path}
                aria-current={preset.current ? "true" : undefined}
              >
                {preset.label}
              </a>
            )}
          </For>
        </nav>
        <Show when={props.chart.bars.length > 0}>
          <nav class="ml-auto flex items-center gap-0.5" aria-label="Zoom and step">
            <Step path={props.chart.prev_path} label="Previous bucket">
              <Icon name="back" />
            </Step>
            <Step path={props.chart.next_path} label="Next bucket">
              <Icon name="chev" />
            </Step>
            <Step path={props.chart.zoom_out_path} label="Zoom out">
              −
            </Step>
            <Step path={props.chart.zoom_in_path} label="Zoom in">
              +
            </Step>
          </nav>
        </Show>
      </div>
      <Show when={props.chart.read_error}>
        {(message) => (
          <div class="mt-2">
            <Alert word="failed">{message()}</Alert>
          </div>
        )}
      </Show>
      <Show when={props.chart.bars.length > 0}>
        <div
          class="relative flex h-24 items-end"
          role="group"
          aria-label="Peak memory over time"
          data-part="ac-chart"
        >
          <span
            class="pointer-events-none absolute inset-x-0 border-t border-dashed border-border"
            style={{ bottom: `${props.chart.threshold}%` }}
          />
          <span
            class="pointer-events-none absolute right-0 -translate-y-0.5 bg-raised pl-1 text-xs text-meta"
            style={{ bottom: `${props.chart.threshold}%` }}
          >
            {props.chart.limit_label}
          </span>
          <For each={props.chart.bars}>
            {(bar, i) => (
              <a
                class="group flex h-full min-w-0 flex-1 flex-col justify-end"
                draggable="false"
                href={bar.path}
                data-bar={i()}
                title={bar.title}
                aria-label={bar.title}
                aria-current={shown() === i() ? "true" : undefined}
              >
                <span
                  class={[
                    "mx-[15%] block group-aria-[current]:bg-chart-1",
                    bar.spike ? "bg-[var(--color-s-failed)]" : "bg-chart-2 group-hover:opacity-50",
                  ]}
                  style={{ height: `${bar.pct}%` }}
                />
              </a>
            )}
          </For>
        </div>
        <div
          class="relative h-5 border-t border-border-soft text-xs tabular-nums text-meta"
          aria-hidden="true"
          data-part="ac-ticks"
        >
          <For each={props.chart.ticks}>
            {(tick) => (
              <span
                class="absolute top-1 border-l border-border-soft pl-1 leading-none whitespace-nowrap"
                style={{ left: `${tick.left.toFixed(2)}%` }}
              >
                {tick.label}
              </span>
            )}
          </For>
        </div>
      </Show>
      <Show when={props.chart.caption}>
        {(caption) => (
          <>
            <Show
              when={caption().breakdown}
              fallback={
                <p class={captionClass} aria-live="polite">
                  <CaptionLine caption={caption()} />
                </p>
              }
            >
              {(breakdown) => (
                <details class="group mt-2.5 text-sm">
                  <summary
                    class={`${captionClass} cursor-pointer list-none [&::-webkit-details-marker]:hidden`}
                    aria-live="polite"
                  >
                    <CaptionLine caption={caption()} />
                    <span class="ml-auto inline-flex items-center gap-1 text-sm text-muted">
                      Breakdown <Icon name="down" class="size-3 text-meta group-open:rotate-180" />
                    </span>
                  </summary>
                  <ul class="m-0 mt-2.5 flex list-none flex-col border-t border-border-soft p-0">
                    <For each={breakdown().runs}>
                      {(run) => (
                        <li>
                          <details>
                            <summary class="flex cursor-pointer items-baseline gap-2">
                              <span class="font-mono text-xs text-fg-2">{run.ref}</span>
                              <span class="min-w-0 flex-1 truncate">{run.title}</span>
                              <span class="font-mono text-xs tabular-nums">{run.gb}</span>
                            </summary>
                            <ul class="m-0 list-none py-1 pl-4">
                              <For each={run.procs}>
                                {(proc) => (
                                  <li class="flex items-baseline gap-2">
                                    <code class="min-w-0 flex-1 truncate font-mono text-xs">{proc.args}</code>
                                    <span class="font-mono text-xs tabular-nums text-fg-2">{proc.gb}</span>
                                  </li>
                                )}
                              </For>
                            </ul>
                          </details>
                        </li>
                      )}
                    </For>
                    <li class="flex items-baseline gap-2">
                      <span class="min-w-0 flex-1">Everything else on the machine</span>
                      <span class="font-mono text-xs tabular-nums">{breakdown().other_gb}</span>
                    </li>
                  </ul>
                </details>
              )}
            </Show>
          </>
        )}
      </Show>
    </>
  );
}

export function Memory() {
  const location = useLocation();
  const view = useView<MemoryChart>(() => `/memory${location.search}`, "path");
  return (
    <section
      id="mem"
      class="rounded-lg bg-raised px-4 py-3.5 shadow-[0_0_0_1px_var(--color-border)]"
      aria-labelledby="mem-h"
      data-part="ac-mem"
    >
      <Errored
        fallback={(err) => (
          <Alert word="failed">
            Could not load memory: {err instanceof Error ? err.message : String(err)}
          </Alert>
        )}
      >
        <Loading
          fallback={
            <p class="text-muted" role="status">
              Loading memory…
            </p>
          }
        >
          <Chart chart={view} />
        </Loading>
      </Errored>
    </section>
  );
}
