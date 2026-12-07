import { createEffect, createSignal, Errored, For, Loading, onSettled, Show } from "solid-js";
import type { JSX } from "@solidjs/web";
import { Button, button } from "@cc/ui/button.tsx";
import { EmptyState } from "@cc/ui/empty-state.tsx";
import { LedgerRow } from "@cc/ui/ledger-row.tsx";
import { PageBar } from "@cc/ui/page-header.tsx";
import { Progress } from "@cc/ui/progress.tsx";
import { Skeleton } from "@cc/ui/skeleton.tsx";
import { StatusDot } from "@cc/ui/status-dot.tsx";
import { Toast } from "@cc/ui/toast.tsx";
import type { Action, Home as HomeView, InboxItem, Recap as RecapView } from "@cc/wire/view.ts";
import { markVisit } from "../../api/actions.ts";
import { post } from "../../api/client.ts";
import { useView } from "../../api/views.ts";
import { shortAge } from "../../primitives/clock.ts";
import { LaunchConsole } from "../../primitives/launch-console.tsx";

const TOAST_MS = 4000;
const VISIT_MS = 5000;

type RowKey = { ref?: string; name?: string; label?: string; title?: string };
const rowKey = (item: RowKey) => item.ref ?? item.name ?? item.label ?? item.title;

function Block(props: { title: string; label: string; aside?: string; children?: JSX.Element }) {
  return (
    <section class="mb-8" data-block={props.label} aria-label={props.title}>
      <div class="mb-2 flex items-baseline justify-between gap-3">
        <h2 class="text-sm font-semibold text-fg">{props.title}</h2>
        <Show when={props.aside}>
          <span class="text-xs text-meta">{props.aside}</span>
        </Show>
      </div>
      {props.children}
    </section>
  );
}

function ActionButton(props: { action: Action; onQueued: () => void }) {
  const [error, setError] = createSignal<string | undefined>(undefined, { name: "home-action-error" });
  const run = async () => {
    setError(undefined);
    try {
      await post(props.action.path, { verb: props.action.verb });
      props.onQueued();
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    }
  };
  return (
    <Button variant={props.action.primary ? "primary" : "default"} error={error() ?? ""} onClick={() => void run()}>
      {props.action.label}
    </Button>
  );
}

function Actions(props: { actions: Action[]; onQueued: () => void }) {
  return (
    <Show when={props.actions.length}>
      <div class="flex flex-wrap items-center gap-2">
        <For each={props.actions}>{(a) => <ActionButton action={a} onQueued={props.onQueued} />}</For>
      </div>
    </Show>
  );
}

function InboxCard(props: { item: InboxItem; entering: boolean; onQueued: () => void }) {
  return (
    <li
      class="flex flex-col gap-2 rounded-md border border-border bg-surface p-3.5 motion-safe:data-[entering]:[&_.glyph]:before:animate-[glyph-pulse_1.2s_ease-in-out_1]"
      data-ref={props.item.ref}
      data-entering={props.entering ? "" : undefined}
    >
      <div class="flex flex-wrap items-center gap-2 text-sm">
        <StatusDot word={props.item.glyph}>{props.item.word}</StatusDot>
        <span class="text-xs text-meta tabular-nums">{props.item.ref}</span>
        <a class="font-medium text-fg max-phone:inline-flex max-phone:min-h-(--hit-min) max-phone:items-center" href={props.item.path}>
          {props.item.title}
        </a>
      </div>
      <Show when={props.item.reason}>
        <p class="text-sm text-fg-2">{props.item.reason}</p>
      </Show>
      <p class="text-xs text-meta">{props.item.meta.join(" · ")}</p>
      <Actions actions={props.item.actions} onQueued={props.onQueued} />
    </li>
  );
}

function Inbox(props: { home: HomeView; onQueued: () => void }) {
  let known: Set<string> | undefined;
  createEffect(
    () => props.home.needs.map((n) => n.ref),
    (refs) => {
      known = new Set(refs);
    },
    { name: "home-known-needs" },
  );
  return (
    <Block title="Needs you" label="needs">
      <Show when={props.home.needs.length} fallback={<EmptyState>{props.home.empty.needs}</EmptyState>}>
        <ul class="flex flex-col gap-2" aria-label="needs you">
          <For each={props.home.needs}>
            {(item) => <InboxCard item={item} entering={known !== undefined && !known.has(item.ref)} onQueued={props.onQueued} />}
          </For>
        </ul>
      </Show>
    </Block>
  );
}

function Running(props: { home: HomeView }) {
  return (
    <Block title="Running" label="running" aside="Newest output first">
      <Show when={props.home.running.length} fallback={<EmptyState>{props.home.empty.running}</EmptyState>}>
        <ul class="flex flex-col divide-y divide-border-soft rounded-md border border-border">
          <For each={props.home.running}>
            {(item) => (
              <li class="flex flex-wrap items-baseline gap-x-3 gap-y-1 px-3.5 py-2 text-sm">
                <a class="font-medium text-fg" href={item.path}>
                  {item.title}
                </a>
                <span class="text-xs text-meta tabular-nums">{item.ref}</span>
                <span class="ml-auto flex gap-3 text-xs text-meta tabular-nums">
                  <Show when={item.cost}>
                    <span>{item.cost}</span>
                  </Show>
                  <span>{item.elapsed}</span>
                </span>
                <Show when={item.tail}>
                  <span class="w-full truncate font-mono text-xs text-muted">{item.tail}</span>
                </Show>
              </li>
            )}
          </For>
        </ul>
      </Show>
    </Block>
  );
}

function Next(props: { home: HomeView; onQueued: () => void }) {
  return (
    <Block title="Up next" label="next">
      <Show when={props.home.next.length} fallback={<EmptyState>{props.home.empty.next}</EmptyState>}>
        <ul class="flex flex-col divide-y divide-border-soft rounded-md border border-border">
          <For each={props.home.next}>
            {(item) => (
              <li class="flex flex-wrap items-center gap-x-3 gap-y-2 px-3.5 py-2 text-sm">
                <StatusDot word={item.glyph}>{item.word}</StatusDot>
                <a class="font-medium text-fg" href={item.path}>
                  {item.title}
                </a>
                <span class="text-xs text-meta">{item.detail}</span>
                <span class="ml-auto">
                  <Actions actions={item.actions} onQueued={props.onQueued} />
                </span>
              </li>
            )}
          </For>
        </ul>
      </Show>
    </Block>
  );
}

function Usage(props: { home: HomeView }) {
  return (
    <Block title="Usage" label="usage">
      <dl class="mb-3 grid grid-cols-2 gap-3 text-sm">
        <For each={props.home.usage.spend}>
          {(figure) => (
            <div>
              <dt class="text-xs text-meta">{figure.label}</dt>
              <dd class="font-medium tabular-nums">{figure.value}</dd>
            </div>
          )}
        </For>
      </dl>
      <div class="flex flex-col gap-2">
        <For each={props.home.usage.limits}>
          {(limit) => (
            <span class="grid grid-cols-[4.5rem_1fr_auto] items-center gap-2 text-xs text-muted [&_.meter]:w-auto" title={limit.reset}>
              <span>{limit.label}</span>
              <Show when={limit.warn} fallback={<Progress percent={limit.pct} label={limit.label} />}>
                <Progress percent={limit.pct} word="failed" label={limit.label} />
              </Show>
              <span class="tabular-nums text-meta">{limit.value}</span>
            </span>
          )}
        </For>
      </div>
    </Block>
  );
}

function Features(props: { home: HomeView }) {
  return (
    <Show when={props.home.features.length}>
      <Block title="Features in flight" label="features">
        <ul class="flex flex-col gap-3">
          <For each={props.home.features}>
            {(f) => (
              <li class="flex flex-col gap-1 text-sm">
                <a class="font-medium text-fg" href={f.path}>
                  {f.name}
                </a>
                <Progress percent={f.pct} label={f.name} />
                <span class="text-xs text-meta">
                  {f.line}
                  <Show when={f.running}> · {f.running}</Show>
                </span>
              </li>
            )}
          </For>
        </ul>
      </Block>
    </Show>
  );
}

function RecapLedger(props: { recap: RecapView }) {
  return (
    <>
      <For each={props.recap.rows} keyed={(row) => row.ref}>
        {(row) => <LedgerRow row={row()} age={shortAge(row().age.stamp)} />}
      </For>
      <div class="flex items-center justify-between gap-3 px-3 py-2 text-sm">
        <a class="text-fg-2 underline" href={props.recap.done_path}>
          {props.recap.done_line}
        </a>
        <a class="text-fg-2 underline" href={props.recap.insights_path}>
          Insights
        </a>
      </div>
    </>
  );
}

function Recap(props: { home: HomeView }) {
  return (
    <Show when={props.home.recap}>
      {(recap) => (
        <Show
          when={props.home.console}
          fallback={
            <details class="mb-8 rounded-md border border-border" data-block="recap">
              <summary class="flex cursor-pointer items-center gap-3 px-3.5 py-2.5 text-sm">
                <StatusDot word="done" />
                <span class="grid min-w-0 gap-0.5">
                  <b class="font-medium text-fg">{recap().title}</b>
                  <span class="text-xs text-meta">{recap().meta}</span>
                </span>
              </summary>
              <RecapLedger recap={recap()} />
            </details>
          }
        >
          <Block title={recap().title} label="recap" aside={recap().since}>
            <RecapLedger recap={recap()} />
          </Block>
        </Show>
      )}
    </Show>
  );
}

export function HomePage() {
  const home = useView<HomeView>(() => "/home", rowKey);
  onSettled(() => {
    const id = setTimeout(() => void markVisit().catch(() => undefined), VISIT_MS);
    return () => clearTimeout(id);
  });
  const [queued, setQueued] = createSignal(false, { name: "home-queued-toast" });
  const onQueued = () => {
    setQueued(true);
    setTimeout(() => setQueued(false), TOAST_MS);
  };
  return (
    <section data-route="home">
      <Errored fallback={<p role="alert">Home failed to load.</p>}>
        <Loading fallback={<Skeleton label="Loading home" />}>
          <PageBar
            title="Home"
            sub={home.sub}
            actions={
              <Show when={!home.launch_in_page}>
                <a class={button()} href="/launch">
                  Launch a feature
                </a>
              </Show>
            }
          />
          <Show
            when={home.console?.kind !== "caught-up" && home.console}
            fallback={
              <div class="grid gap-x-10 min-[1100px]:grid-cols-[minmax(0,1fr)_20rem]">
                <div>
                  <Show
                    when={home.console}
                    fallback={
                      <>
                        <Inbox home={home} onQueued={onQueued} />
                        <Running home={home} />
                        <Next home={home} onQueued={onQueued} />
                      </>
                    }
                  >
                    {(state) => <LaunchConsole state={state()} />}
                  </Show>
                  <Recap home={home} />
                </div>
                <div>
                  <Usage home={home} />
                  <Features home={home} />
                </div>
              </div>
            }
          >
            {(state) => <LaunchConsole state={state()} />}
          </Show>
        </Loading>
      </Errored>
      <Show when={queued()}>
        <Toast>The loop acts on its next tick.</Toast>
      </Show>
    </section>
  );
}
