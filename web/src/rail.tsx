import { useLocation } from "@solidjs/router";
import type { JSX } from "@solidjs/web";
import { createSignal, Errored, For, Loading, onCleanup, onSettled, Show } from "solid-js";
import { ActivityTray } from "./activity-tray.tsx";
import { shortAge } from "./clock.ts";
import { elapsed } from "./elapsed.ts";
import { KeySheet } from "./key-sheet.tsx";
import { persisted } from "./persisted.ts";
import {
  clampWidth,
  keyedWidth,
  markInitial,
  noMatch,
  railPath,
  sidebar,
  stampAgo,
  waitingCount,
  waitingLine,
  withOpen,
} from "./rail-state.ts";
import { Avatar } from "./ui/avatar.tsx";
import { Banner } from "./ui/banner.tsx";
import { Button, button } from "./ui/button.tsx";
import { Flag } from "./ui/flag.tsx";
import { Glyph } from "./ui/glyph.tsx";
import { Icon } from "./ui/icon.tsx";
import { Meter } from "./ui/meter.tsx";
import { useView } from "./view.ts";
import { postVerb } from "./verbs.ts";
import type { ProjectMark, Rail, RailFeature, RailItem } from "./wire/view.ts";

function createSidebarState() {
  const [width, setWidth] = persisted<number>("rail-width", sidebar.initial);
  const [collapsed, setCollapsed] = persisted<boolean>("rail-collapsed", false);
  const [closed, setClosed] = persisted<string[]>("rail-closed", []);
  const [drag, setDrag] = createSignal<number | null>(null);
  return { width, setWidth, collapsed, setCollapsed, closed, setClosed, drag, setDrag };
}

type SidebarState = ReturnType<typeof createSidebarState>;

const railKey = (row: { url?: string; key?: string }) => row.url ?? row.key;

function useVerb(item: () => RailItem) {
  const [busy, setBusy] = createSignal(false);
  const [error, setError] = createSignal("");
  const run = async (verb: string) => {
    setBusy(true);
    setError("");
    try {
      await postVerb({ verb, ticket: item().url, from: "rail" });
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    } finally {
      setBusy(false);
    }
  };
  return { busy, error, run };
}

function Mark(props: { mark: ProjectMark }) {
  return (
    <Show when={props.mark.name !== ""}>
      <Avatar
        initial={markInitial(props.mark.name)}
        hue={props.mark.hue as 1 | 2 | 3}
        title={props.mark.name}
      />
    </Show>
  );
}

function ItemLink(props: { item: RailItem; children: JSX.Element }) {
  return (
    <a class="rail-link" href={props.item.path} aria-current={props.item.selected ? "page" : undefined}>
      <Glyph word={props.item.glyph} />
      {props.children}
    </a>
  );
}

function WorkingItem(props: { item: RailItem; tick: number }) {
  return (
    <ItemLink item={props.item}>
      <span class="rail-ref">{props.item.ref}</span>
      <span class="rail-title">{props.item.title}</span>
      <Show when={props.item.protected}>
        <Flag warning>protected</Flag>
      </Show>
      <span class="rail-state sr-only">{props.item.label}</span>
      <Show when={props.item.started !== ""}>
        <span class="rail-timer">{elapsed(props.tick - Date.parse(props.item.started))}</span>
      </Show>
    </ItemLink>
  );
}

function WaitingItem(props: { item: RailItem }) {
  return (
    <ItemLink item={props.item}>
      <span class="rail-ref">{props.item.ref}</span>
      <span class="rail-title">{props.item.title}</span>
      <Show when={props.item.protected}>
        <Flag warning>protected</Flag>
      </Show>
      <span class="rail-state">{props.item.label}</span>
    </ItemLink>
  );
}

function ItemVerb(props: { item: RailItem }) {
  const verb = useVerb(() => props.item);
  return (
    <>
      <Show when={!props.item.pending}>
        <form
          onSubmit={(e) => {
            e.preventDefault();
            void verb.run(props.item.verb);
          }}
        >
          <Button small class="rail-verb" type="submit" disabled={verb.busy()}>
            {props.item.verb}
          </Button>
        </form>
      </Show>
      <Show when={props.item.refusal !== ""}>
        <p class="rail-refusal">{props.item.refusal}</p>
      </Show>
      <Show when={verb.error() !== ""}>
        <p class="rail-refusal" role="alert">
          {verb.error()}
        </p>
      </Show>
    </>
  );
}

function NeedsYouCard(props: { item: RailItem; at: number }) {
  return (
    <div class="rail-card" data-glyph={props.item.glyph}>
      <ItemLink item={props.item}>
        <span class="rail-title">{props.item.title}</span>
        <Show when={props.item.protected}>
          <Flag warning>protected</Flag>
        </Show>
        <Show when={props.item.updated.stamp !== ""}>
          <time class="rail-age" datetime={props.item.updated.stamp}>
            {shortAge(props.item.updated.stamp, props.at)}
          </time>
        </Show>
      </ItemLink>
      <p class="rail-context">
        <Mark mark={props.item.project} />
        <span>{props.item.feature}</span>
        <span aria-hidden="true">·</span>
        <span class="rail-ref">{props.item.ref}</span>
      </p>
      <p class={["rail-reason", { "rail-question": props.item.reply }]}>
        <b>{props.item.label}.</b>
        <Show when={props.item.detail !== ""}> {props.item.detail}</Show>
        <Show when={props.item.last !== ""}> {props.item.last}</Show>
      </p>
      <Show
        when={props.item.reply}
        fallback={
          <Show when={props.item.verb !== ""}>
            <ItemVerb item={props.item} />
          </Show>
        }
      >
        <a class="rail-verb" href={props.item.path}>
          Reply
        </a>
      </Show>
    </div>
  );
}

function FeatureGroup(props: { feature: RailFeature; state: SidebarState; forced: boolean; tick: number }) {
  const key = () => props.feature.key;
  return (
    <details
      class="rail-feature"
      data-rail-key={key()}
      data-rail-forced={props.forced ? "" : undefined}
      open={props.forced || !props.state.closed().includes(key())}
      onToggle={(e) => {
        if (!props.forced) props.state.setClosed(withOpen(props.state.closed(), key(), e.currentTarget.open));
      }}
    >
      <summary>
        <Icon name="chev" class="size-3" />
        <For each={props.feature.marks}>{(mark) => <Mark mark={mark} />}</For>
        <span class="rail-name">{props.feature.name}</span>{" "}
        <span class="rail-count">
          <span class="rail-tally" data-glyph="running">
            {props.feature.working.length} working
          </span>
          <span class="rail-tally rail-tally-waiting">{waitingCount(props.feature)} waiting</span>
          <span title="merged">
            {props.feature.merged}/{props.feature.total}
          </span>
        </span>
      </summary>
      <Show when={props.feature.working.length > 0}>
        <div class="rail-sub" role="group" aria-label="Working">
          <For each={props.feature.working}>{(item) => <WorkingItem item={item} tick={props.tick} />}</For>
        </div>
      </Show>
      <Show when={waitingCount(props.feature) > 0}>
        <div class="rail-sub rail-sub-waiting" role="group" aria-labelledby={`waiting-${key()}`}>
          <p class="rail-sub-label" id={`waiting-${key()}`}>
            Waiting
          </p>
          <For each={props.feature.waiting}>{(item) => <WaitingItem item={item} />}</For>
          <Show when={waitingLine(props.feature) !== ""}>
            <p class="rail-waiting">{waitingLine(props.feature)}</p>
          </Show>
        </div>
      </Show>
    </details>
  );
}

function SettledRow(props: { item: RailItem }) {
  const verb = useVerb(() => props.item);
  const label = () => (props.item.title !== "" ? props.item.title : props.item.ref);
  const refused = () => props.item.refusal !== "";
  return (
    <div class="rail-settled" data-glyph={props.item.glyph}>
      <Glyph word={props.item.glyph} />
      <Show
        when={props.item.prurl !== ""}
        fallback={
          <a class="rail-title" href={props.item.path}>
            {label()}
          </a>
        }
      >
        <a
          class="rail-title"
          href={props.item.prurl}
          target="_blank"
          rel="noopener"
          title="Open the merged PR"
        >
          {label()}
        </a>
      </Show>
      <span class="sr-only">{props.item.label}</span>
      <Show when={props.item.verb !== ""}>
        <form
          class="rail-settled-act"
          onSubmit={(e) => {
            e.preventDefault();
            void verb.run(props.item.verb);
          }}
        >
          <button
            class="rail-broom"
            type="submit"
            disabled={verb.busy()}
            data-refused={refused() ? "" : undefined}
            aria-label={`Remove the worktree for ${props.item.ref}${refused() ? `. Refused: ${props.item.refusal}` : ""}`}
            title={refused() ? `Refused: ${props.item.refusal}` : "Remove the worktree"}
          >
            <Icon name="broom" class="size-3.5" />
          </button>
        </form>
      </Show>
    </div>
  );
}

function RailBody(props: { view: Rail; state: SidebarState; tick: number }) {
  const forced = () => props.view.query !== "";
  return (
    <div id="rail-body">
      <Show
        when={!noMatch(props.view)}
        fallback={<p class="rail-empty">Nothing matches “{props.view.query}”.</p>}
      >
        <Show when={props.view.needs_you.length > 0}>
          <section class="rail-group" data-group="needs-you" aria-label="Needs you">
            <h2 class="rail-heading">Needs you</h2>
            <For each={props.view.needs_you}>{(item) => <NeedsYouCard item={item} at={props.tick} />}</For>
          </section>
        </Show>
        <section class="rail-group" data-group="in-flight" aria-label="In flight">
          <h2 class="rail-heading">In flight</h2>
          <For
            each={props.view.features}
            fallback={<p class="rail-empty">{forced() ? "No match." : "Nothing in flight."}</p>}
          >
            {(feature) => (
              <FeatureGroup feature={feature} state={props.state} forced={forced()} tick={props.tick} />
            )}
          </For>
        </section>
        <Show when={props.view.settled.items.length > 0 || forced()}>
          <section class="rail-group" data-group="settled" aria-label="Settled">
            <details
              class="rail-feature"
              data-rail-key={props.view.settled.key}
              data-rail-forced={forced() ? "" : undefined}
              open={forced() || !props.state.closed().includes(props.view.settled.key)}
              onToggle={(e) => {
                if (!forced()) {
                  props.state.setClosed(
                    withOpen(props.state.closed(), props.view.settled.key, e.currentTarget.open),
                  );
                }
              }}
            >
              <summary>
                <Icon name="chev" class="size-3" />
                <span class="rail-name">Settled</span>{" "}
                <span class="rail-count">{props.view.settled.items.length}</span>
              </summary>
              <For each={props.view.settled.items} fallback={<p class="rail-empty">No match.</p>}>
                {(item) => <SettledRow item={item} />}
              </For>
            </details>
          </section>
        </Show>
      </Show>
    </div>
  );
}

function RailFooter(props: { view: Rail; at: number }) {
  return (
    <footer class="rail-footer" id="rail-footer">
      <For each={props.view.gauges}>
        {(gauge) => (
          <span class="rail-gauge">
            <span>{gauge.label}</span>
            <Meter percent={gauge.pct} stale={gauge.stale} label={gauge.label} />
            <span class="rail-pct">
              <Show when={!gauge.no_reading} fallback="no reading">
                {gauge.pct}%<Show when={gauge.stale}> · read {stampAgo(gauge.read_at, props.at)}</Show>
              </Show>
            </span>
          </span>
        )}
      </For>
      <Show
        when={props.view.health.error}
        fallback={
          <Show when={props.view.health.stale}>
            <Banner word="attention" class="text-inherit">
              last good observe: {stampAgo(props.view.health.observe.stamp, props.at)}
            </Banner>
          </Show>
        }
      >
        {(error) => (
          <Banner word="failed" class="text-inherit">
            tick failed {stampAgo(error().age.stamp, props.at)}: {error().message}
          </Banner>
        )}
      </Show>
    </footer>
  );
}

function SidebarHead(props: { state: SidebarState }) {
  return (
    <div
      class="flex h-[var(--topbar-h)] flex-none items-center gap-2 pr-1 pl-2 min-[760px]:group-data-[collapsed]/app:h-auto min-[760px]:group-data-[collapsed]/app:flex-col min-[760px]:group-data-[collapsed]/app:justify-center min-[760px]:group-data-[collapsed]/app:gap-[6px] min-[760px]:group-data-[collapsed]/app:px-0 min-[760px]:group-data-[collapsed]/app:pt-[10px] min-[760px]:group-data-[collapsed]/app:pb-2"
      id="sidebar-head"
    >
      <a
        class="flex min-w-0 items-center gap-2 text-sm font-semibold text-fg no-underline"
        href="/"
        data-key="g h"
      >
        <span
          class="grid size-5 flex-none place-items-center rounded-[5px] bg-fg text-surface [&_svg]:size-[13px] [&_svg]:stroke-2"
          aria-hidden="true"
        >
          <Icon name="term" />
        </span>
        <b class="truncate [font-weight:inherit] min-[760px]:group-data-[collapsed]/app:sr-only">Command Centre</b>
      </a>
      <button
        type="button"
        class={button({
          variant: "ghost",
          small: true,
          class:
            "w-6 px-0 ml-auto text-meta hover:text-fg max-[759px]:hidden min-[760px]:group-data-[collapsed]/app:order-first min-[760px]:group-data-[collapsed]/app:ml-0 min-[760px]:group-data-[collapsed]/app:[&_svg]:-scale-x-100",
        })}
        data-key="["
        aria-controls="sidebar"
        aria-expanded={props.state.collapsed() ? "false" : "true"}
        aria-label="Toggle sidebar"
        title="Toggle sidebar  ["
        onClick={() => props.state.setCollapsed(!props.state.collapsed())}
      >
        <Icon name="panel" />
      </button>
    </div>
  );
}

function RailSearch(props: { state: SidebarState; onQuery: (query: string) => void }) {
  let timer: ReturnType<typeof setTimeout> | undefined;
  onCleanup(() => clearTimeout(timer));
  return (
    <form class="rail-search-wrap" role="search" onSubmit={(e) => e.preventDefault()}>
      <input
        id="rail-search"
        class="rail-search"
        data-key="mod+k"
        type="search"
        name="q"
        placeholder="Search or jump to…"
        aria-label="Search sessions"
        autocomplete="off"
        onFocus={() => props.state.setCollapsed(false)}
        onInput={(e) => {
          const value = e.currentTarget.value.trim();
          clearTimeout(timer);
          timer = setTimeout(() => props.onQuery(value), 150);
        }}
      />
      <Icon name="search" />
      <kbd aria-hidden="true">⌘K</kbd>
    </form>
  );
}

function Sidebar(props: { state: SidebarState }) {
  const location = useLocation();
  const [query, setQuery] = createSignal("");
  const [tick, setTick] = createSignal(Date.now());
  onSettled(() => {
    const id = setInterval(() => setTick(Date.now()), 1000);
    return () => clearInterval(id);
  });
  const view = useView<Rail>(() => railPath(`${location.pathname}${location.search}`, query()), railKey);
  return (
    <aside
      class="sticky top-0 flex h-screen w-[var(--sidebar-w)] flex-none flex-col gap-1 overflow-y-auto bg-canvas px-2 max-[759px]:hidden max-[759px]:group-has-[#main[data-home]]/app:flex max-[759px]:group-has-[#main[data-home]]/app:h-auto max-[759px]:group-has-[#main[data-home]]/app:min-h-screen max-[759px]:group-has-[#main[data-home]]/app:w-full min-[760px]:group-data-[collapsed]/app:w-[var(--sidebar-strip)] min-[760px]:group-data-[collapsed]/app:overflow-x-hidden min-[760px]:group-data-[collapsed]/app:px-[6px]"
      id="sidebar"
      aria-label="sections"
    >
      <SidebarHead state={props.state} />
      <RailSearch state={props.state} onQuery={setQuery} />
      <div
        class="min-h-0 flex-1 overflow-x-hidden overflow-y-auto min-[760px]:group-data-[collapsed]/app:hidden"
        id="rail"
      >
        <Errored
          fallback={
            <p class="rail-empty" role="alert">
              The rail failed to load.
            </p>
          }
        >
          <Loading fallback={<p class="rail-empty">Loading…</p>}>
            <RailBody view={view} state={props.state} tick={tick()} />
          </Loading>
        </Errored>
      </div>
      <div class="flex flex-none flex-col gap-[2px] border-t border-border-soft pt-1 pb-2 min-[760px]:group-data-[collapsed]/app:mt-auto">
        <Errored fallback={null}>
          <Loading>
            <RailFooter view={view} at={tick()} />
          </Loading>
        </Errored>
        <ActivityTray />
        <KeySheet />
      </div>
    </aside>
  );
}

function Resizer(props: { state: SidebarState; width: number }) {
  let origin = { x: 0, width: 0 };
  const commit = () => {
    const dragged = props.state.drag();
    if (dragged === null) return;
    props.state.setDrag(null);
    props.state.setWidth(dragged);
    document.documentElement.removeAttribute("data-sidebar-resizing");
  };
  return (
    <div
      class="sticky top-0 z-5 h-screen w-0 flex-none outline-none before:absolute before:inset-y-0 before:-inset-x-[5px] before:cursor-col-resize before:content-[''] after:absolute after:inset-y-0 after:-left-px after:w-0.5 after:transition-[background] after:duration-[var(--motion-fast)] after:ease-out after:content-[''] hover:after:bg-border-strong focus-visible:shadow-none focus-visible:after:bg-accent-line [[data-sidebar-resizing]_&]:after:bg-border-strong max-[759px]:hidden min-[760px]:group-data-[collapsed]/app:hidden"
      role="separator"
      tabindex="0"
      aria-orientation="vertical"
      aria-controls="sidebar"
      aria-label="Resize sidebar"
      aria-valuemin={sidebar.min}
      aria-valuemax={sidebar.max}
      aria-valuenow={props.width}
      title="Drag to resize · double-click to reset"
      onDblClick={() => props.state.setWidth(sidebar.initial)}
      onKeyDown={(e) => {
        const next = keyedWidth(props.width, e.key);
        if (next === null) return;
        e.preventDefault();
        props.state.setWidth(next);
      }}
      onPointerDown={(e) => {
        if (e.button !== 0) return;
        e.preventDefault();
        e.currentTarget.setPointerCapture(e.pointerId);
        origin = { x: e.clientX, width: props.width };
        document.documentElement.setAttribute("data-sidebar-resizing", "");
        props.state.setDrag(props.width);
      }}
      onPointerMove={(e) => {
        if (props.state.drag() !== null) props.state.setDrag(clampWidth(origin.width + e.clientX - origin.x));
      }}
      onPointerUp={commit}
      onPointerCancel={commit}
    />
  );
}

export function Shell(props: { children?: JSX.Element }) {
  const state = createSidebarState();
  const shown = () => state.drag() ?? clampWidth(state.width());
  return (
    <div
      class="app group/app flex min-h-screen"
      style={{ "--sidebar-w": `${shown()}px` }}
      data-collapsed={state.collapsed() ? "" : undefined}
    >
      <Sidebar state={state} />
      <Resizer state={state} width={shown()} />
      {props.children}
    </div>
  );
}
