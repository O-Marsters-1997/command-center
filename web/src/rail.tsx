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
import { Button } from "./ui/button.tsx";
import { Flag } from "./ui/flag.tsx";
import { Glyph } from "./ui/glyph.tsx";
import { Icon, type IconName } from "./ui/icon.tsx";
import { Meter } from "./ui/meter.tsx";
import { useView } from "./view.ts";
import { postVerb } from "./verbs.ts";
import type { NavItem, ProjectMark, Rail, RailFeature, RailItem, RailNav } from "./wire/view.ts";

function createSidebarState() {
  const [width, setWidth] = persisted<number>("rail-width", sidebar.initial);
  const [collapsed, setCollapsed] = persisted<boolean>("rail-collapsed", false);
  const [closed, setClosed] = persisted<string[]>("rail-closed", []);
  const [drag, setDrag] = createSignal<number | null>(null);
  return { width, setWidth, collapsed, setCollapsed, closed, setClosed, drag, setDrag };
}

type SidebarState = ReturnType<typeof createSidebarState>;

const railKey = (row: { url?: string; path?: string; key?: string }) => row.url ?? row.path ?? row.key;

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
        <Icon name="chev" />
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
            <Icon name="broom" />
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
                <Icon name="chev" />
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
            <Banner word="attention" class="rail-health">
              last good observe: {stampAgo(props.view.health.observe.stamp, props.at)}
            </Banner>
          </Show>
        }
      >
        {(error) => (
          <Banner word="failed" class="rail-health">
            tick failed {stampAgo(error().age.stamp, props.at)}: {error().message}
          </Banner>
        )}
      </Show>
    </footer>
  );
}

function SidebarHead(props: { state: SidebarState; view: Rail }) {
  return (
    <div class="sidebar-head" id="sidebar-head">
      <a class="sidebar-brand" href="/" data-key="g h">
        <span class="sidebar-mark" aria-hidden="true">
          <Icon name="term" />
        </span>
        <b>Command Centre</b>
      </a>
      <Errored fallback={null}>
        <Loading>
          <a
            class="btn btn-ghost btn-sm btn-icon"
            href={props.view.nav.launch.path}
            data-key={props.view.nav.launch.key}
            aria-label="Launch a feature"
            title="Launch a feature  C"
            aria-current={props.view.nav.launch.current ? "page" : undefined}
          >
            <Icon name="plus" />
          </a>
        </Loading>
      </Errored>
      <button
        type="button"
        class="btn btn-ghost btn-sm btn-icon sidebar-toggle"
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

function ScopeMenu(props: { nav: RailNav }) {
  return (
    <details class="scope-menu mx-2">
      <summary class="flex min-h-7 cursor-pointer items-center gap-2 px-2">
        <Show when={props.nav.project}>{(project) => <Mark mark={project()} />}</Show>
        {props.nav.scope}
        <Show when={props.nav.running > 0}>
          <span class="rail-count">{props.nav.running} running</span>
        </Show>
      </summary>
      <nav
        class="flex flex-col gap-0.5"
        aria-label="scope"
        onClick={(e) => e.currentTarget.closest("details")?.removeAttribute("open")}
      >
        <a class="rail-link" href="/tickets" data-key="g 0" aria-current={props.nav.unscoped ? "true" : undefined}>
          All projects
        </a>
        <For each={props.nav.scopes}>
          {(scope) => (
            <a
              class="rail-link"
              href={scope.path}
              data-key={scope.key || undefined}
              aria-current={scope.current ? "true" : undefined}
            >
              <Show when={scope.avatar}>
                <Avatar initial={scope.initial} hue={scope.hue} />
              </Show>
              {scope.label}
            </a>
          )}
        </For>
      </nav>
    </details>
  );
}

function NavLink(props: { item: NavItem }) {
  return (
    <a
      class="sidebar-item"
      href={props.item.path}
      data-key={props.item.key}
      aria-current={props.item.current ? "page" : undefined}
    >
      <Icon name={props.item.icon as IconName} />
      <span>{props.item.label}</span>
      <Show when={props.item.badge}>
        <span class={{ "sidebar-count": true, "sidebar-count-warn": props.item.warn }}>{props.item.badge}</span>
      </Show>
    </a>
  );
}

function SidebarNav(props: { view: Rail }) {
  return (
    <>
      <ScopeMenu nav={props.view.nav} />
      <nav class="sidebar-nav" id="sidebar-nav" aria-label="pages">
        <For each={props.view.nav.items}>{(item) => <NavLink item={item} />}</For>
      </nav>
    </>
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
    <aside class="sidebar" id="sidebar" aria-label="sections">
      <SidebarHead state={props.state} view={view} />
      <RailSearch state={props.state} onQuery={setQuery} />
      <Errored fallback={null}>
        <Loading>
          <SidebarNav view={view} />
        </Loading>
      </Errored>
      <div class="rail-slot" id="rail">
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
      <div class="sidebar-foot">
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
      class="sidebar-resizer"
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
      class="app"
      style={{ "--sidebar-w": `${shown()}px` }}
      data-collapsed={state.collapsed() ? "" : undefined}
    >
      <Sidebar state={state} />
      <Resizer state={state} width={shown()} />
      {props.children}
    </div>
  );
}
