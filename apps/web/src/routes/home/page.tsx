import { createEffect, createSignal, Errored, For, Loading, onSettled, Show } from "solid-js";
import type { JSX } from "@solidjs/web";
import { Button } from "@cc/ui/button.tsx";
import { Card } from "@cc/ui/card.tsx";
import { ListRow } from "@cc/ui/list-row.tsx";
import { EmptyState } from "@cc/ui/empty-state.tsx";
import { Icon } from "@cc/ui/icon.tsx";
import { LedgerRow } from "@cc/ui/ledger-row.tsx";
import { PageBar } from "@cc/ui/page-header.tsx";
import { Progress } from "@cc/ui/progress.tsx";
import { SectionHead } from "@cc/ui/section-head.tsx";
import { Skeleton } from "@cc/ui/skeleton.tsx";
import { StatusDot } from "@cc/ui/status-dot.tsx";
import { Toast } from "@cc/ui/toast.tsx";
import type { Action, Home as HomeView, InboxItem, Recap as RecapView } from "@cc/wire/view.ts";
import { LaunchLink } from "../../components/layout/launch-link.tsx";
import { markVisit } from "../../api/actions.ts";
import { post } from "../../api/client.ts";
import { useView } from "../../api/views.ts";
import { shortAge } from "../../primitives/clock.ts";
import { LaunchConsole } from "../../primitives/launch-console.tsx";

const TOAST_MS = 4000;
const VISIT_MS = 5000;

const box = "rounded-lg bg-raised shadow-[0_0_0_1px_var(--color-border)]";
const listBox = `m-0 list-none divide-y divide-border-soft overflow-hidden p-0 ${box}`;
const sectionLink = "inline-flex items-center gap-1 text-meta hover:text-fg";

type RowKey = { ref?: string; name?: string; label?: string; title?: string };
const rowKey = (item: RowKey) => item.ref ?? item.name ?? item.label ?? item.title;

function Block(props: {
  title: string;
  label: string;
  count?: number;
  aside?: JSX.Element;
  children?: JSX.Element;
}) {
  return (
    <section data-block={props.label} aria-label={props.title}>
      <SectionHead title={props.title} count={props.count} aside={props.aside} />
      {props.children}
    </section>
  );
}

function ActionButton(props: { action: Action; onQueued: () => void }) {
  const [error, setError] = createSignal<string | undefined>(undefined, {
    name: "home-action-error",
  });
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
    <Button
      small
      variant={props.action.primary ? "primary" : "default"}
      error={error() ?? ""}
      onClick={() => void run()}
    >
      {props.action.label}
    </Button>
  );
}

function Actions(props: { actions: Action[]; onQueued: () => void }) {
  return (
    <Show when={props.actions.length}>
      <div class="flex flex-none flex-wrap items-center gap-1.5 max-phone:flex-col max-phone:items-stretch">
        <For each={props.actions}>
          {(a) => <ActionButton action={a} onQueued={props.onQueued} />}
        </For>
      </div>
    </Show>
  );
}

function InboxCard(props: { item: InboxItem; entering: boolean; onQueued: () => void }) {
  return (
    <li
      class="flex flex-col gap-1 px-4 py-3.5 max-phone:px-3 motion-safe:data-[entering]:[&_.glyph]:before:animate-[glyph-pulse_1.2s_ease-in-out_1]"
      data-ref={props.item.ref}
      data-entering={props.entering ? "" : undefined}
    >
      <div class="flex items-center gap-2 text-sm font-semibold">
        <StatusDot word={props.item.glyph}>{props.item.word}</StatusDot>
        <span class="text-xs font-normal text-meta tabular-nums">{props.item.ref}</span>
      </div>
      <h3 class="m-0 text-md font-semibold tracking-[-0.008em]">
        <a class="text-fg hover:underline" href={props.item.path}>
          {props.item.title}
        </a>
      </h3>
      <Show when={props.item.reason}>
        <p class="m-0 max-w-[68ch] leading-[1.55] text-pretty text-fg-2">{props.item.reason}</p>
      </Show>
      <div class="mt-1.5 flex min-w-0 items-center gap-3 max-phone:flex-col max-phone:items-stretch max-phone:gap-2.5">
        <span class="min-w-0 flex-1 truncate text-xs text-meta">{props.item.meta.join(" · ")}</span>
        <Actions actions={props.item.actions} onQueued={props.onQueued} />
      </div>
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
    <Block title="Needs you" label="needs" count={props.home.counts.needs}>
      <Show
        when={props.home.needs.length}
        fallback={<EmptyState>{props.home.empty.needs}</EmptyState>}
      >
        <ul class={listBox} aria-label="needs you" data-part="needs">
          <For each={props.home.needs}>
            {(item) => (
              <InboxCard
                item={item}
                entering={known !== undefined && !known.has(item.ref)}
                onQueued={props.onQueued}
              />
            )}
          </For>
        </ul>
      </Show>
    </Block>
  );
}

function Running(props: { home: HomeView }) {
  return (
    <Block
      title="Running"
      label="running"
      count={props.home.counts.running}
      aside="Newest output first"
    >
      <Show
        when={props.home.running.length}
        fallback={<EmptyState>{props.home.empty.running}</EmptyState>}
      >
        <ul class={listBox}>
          <For each={props.home.running}>
            {(item) => (
              <li>
                <ListRow
                  href={item.path}
                  lead={
                    <StatusDot word={item.glyph}>
                      <span class="sr-only">{item.word}</span>
                    </StatusDot>
                  }
                  title={item.title}
                  reference={item.ref}
                  tail={<span class="font-mono">{item.tail}</span>}
                  trail={
                    <>
                      <Show when={item.unread}>
                        <span data-part="unread" class="size-1.5 shrink-0 rounded-full bg-s-attention">
                          <span class="sr-only">New output</span>
                        </span>
                      </Show>
                      <Show when={item.cost}>
                        <span>{item.cost}</span>
                      </Show>
                      <span>{item.elapsed}</span>
                    </>
                  }
                />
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
    <Block
      title="Up next"
      label="next"
      count={props.home.counts.next}
      aside={
        <a class={sectionLink} href="/factory">
          Factory <Icon name="right" />
        </a>
      }
    >
      <Show
        when={props.home.next.length}
        fallback={<EmptyState>{props.home.empty.next}</EmptyState>}
      >
        <ul class={listBox}>
          <For each={props.home.next}>
            {(item) => (
              <li>
                <ListRow
                  lead={<StatusDot word={item.glyph} />}
                  title={
                    <a class="text-fg" href={item.path}>
                      {item.title}
                    </a>
                  }
                  reference={item.ref}
                  meta={[item.word, item.detail]}
                  trail={<Actions actions={item.actions} onQueued={props.onQueued} />}
                />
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
    <section data-block="usage" aria-label={props.home.usage.title}>
      <Card class={`px-4 py-3.5 ${box}`}>
        <h3 class="m-0 mb-2.5 text-ui font-semibold">{props.home.usage.title}</h3>
        <ul data-part="usage" class="m-0 flex list-none flex-col gap-3 p-0">
          <For each={props.home.usage.limits}>
            {(limit) => (
              <li class="flex flex-col gap-1.5">
                <div class="flex justify-between text-fg-2">
                  <span>{limit.label}</span>
                  <b class="font-medium text-fg tabular-nums">{limit.value}</b>
                </div>
                <Show
                  when={limit.warn}
                  fallback={<Progress class="w-full" percent={limit.pct} label={limit.label} />}
                >
                  <Progress class="w-full" percent={limit.pct} word="failed" label={limit.label} />
                </Show>
                <span class="text-sm text-meta">{limit.reset}</span>
              </li>
            )}
          </For>
        </ul>
        <div
          data-part="usage-spend"
          class="mt-3.5 grid grid-cols-[1fr_auto] gap-x-2 gap-y-0.5 border-t border-border-soft pt-3 text-fg-2"
        >
          <span>{props.home.usage.spent.label}</span>
          <b class="font-medium text-fg tabular-nums">{props.home.usage.spent.value}</b>
          <span class="col-span-full text-sm text-meta">{props.home.usage.spent.sub}</span>
        </div>
        <p class="m-0 mt-3 text-sm leading-normal text-muted">{props.home.usage.note}</p>
      </Card>
    </section>
  );
}

function Features(props: { home: HomeView }) {
  return (
    <Show when={props.home.features.length}>
      <Block title="Features in flight" label="features">
        <ul data-part="feats" class="-mx-2 m-0 flex list-none flex-col gap-0.5 p-0">
          <For each={props.home.features}>
            {(f) => (
              <li>
                <a class="flex flex-col gap-1.5 rounded-sm p-2 hover:bg-surface-2" href={f.path}>
                  <span class="flex min-w-0 justify-between gap-2">
                    <b class="min-w-0 truncate font-medium">{f.name}</b>
                    <span class="text-sm whitespace-nowrap text-meta">{f.running}</span>
                  </span>
                  <Progress class="w-full" percent={f.pct} word="done" label={f.name} />
                  <span class="text-sm whitespace-nowrap text-meta">{f.line}</span>
                </a>
              </li>
            )}
          </For>
        </ul>
      </Block>
    </Show>
  );
}

function Merged(props: { home: HomeView }) {
  return (
    <Show when={props.home.merged.length}>
      <Block
        title="Recently merged"
        label="merged"
        aside={
          <a class={sectionLink} href="/activity">
            Activity <Icon name="right" />
          </a>
        }
      >
        <ul data-part="merged" class="m-0 list-none p-0">
          <For each={props.home.merged}>
            {(m) => (
              <li class="grid grid-cols-[14px_minmax(0,1fr)] gap-x-2 py-1.5">
                <StatusDot word="done">
                  <span class="sr-only">Merged</span>
                </StatusDot>
                <a class="truncate text-fg-2" href={m.path}>
                  {m.title}
                </a>
                <span class="col-start-2 text-sm text-meta">{m.meta}</span>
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
            <details class="rounded-md border border-border" data-block="recap">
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
                <LaunchLink />
              </Show>
            }
          />
          <Show
            when={home.console?.kind !== "caught-up" && home.console}
            fallback={
              <div
                data-part="home-cols"
                class="grid items-start gap-8 min-[1100px]:grid-cols-[minmax(0,1fr)_320px]"
              >
                <div class="flex min-w-0 flex-col gap-8">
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
                <aside
                  data-part="home-side"
                  aria-label="Overview"
                  class="flex min-w-0 flex-col gap-8"
                >
                  <Usage home={home} />
                  <Features home={home} />
                  <Merged home={home} />
                </aside>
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
