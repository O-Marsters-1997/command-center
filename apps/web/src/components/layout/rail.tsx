import { useLocation } from "@solidjs/router";
import type { JSX } from "@solidjs/web";
import { createEffect, createSignal, Errored, For, Loading, onSettled, Show } from "solid-js";
import { ActivityTray } from "./activity-tray.tsx";
import { KeySheet } from "./key-sheet.tsx";
import { PaletteMount } from "./palette.tsx";
import { Skeleton } from "@cc/ui/skeleton.tsx";
import { persisted } from "../../primitives/persisted.ts";
import { railPath, stampAgo } from "./rail-state.ts";
import {
  navCount,
  navLink,
  railFeature,
  railGroupHead,
  railRow,
  railText,
  railTitle,
  railTitleLine,
  railTrail,
  scopeLink,
  scopeList,
  scopeSummary,
} from "./styles.ts";
import { Alert } from "@cc/ui/alert.tsx";
import { button } from "@cc/ui/button.tsx";
import { Icon, type IconName } from "@cc/ui/icon.tsx";
import { Kbd } from "@cc/ui/kbd.tsx";
import { Progress } from "@cc/ui/progress.tsx";
import { StatusDot } from "@cc/ui/status-dot.tsx";
import { useView } from "../../api/views.ts";
import type { NavItem, Rail, RailGroup, RailNav, RailRow } from "@cc/wire/view.ts";

function createRailState() {
  const [collapsed, setCollapsed] = persisted<boolean>("rail-collapsed", false);
  const [open, setOpen] = persisted<Record<string, boolean>>("rail-open", {});
  const [menu, setMenu] = createSignal(false, { name: "rail-menu" });
  const [searching, setSearching] = createSignal(false, { name: "palette-open" });
  return { collapsed, setCollapsed, open, setOpen, menu, setMenu, searching, setSearching };
}

type RailState = ReturnType<typeof createRailState>;

const railKey = (row: { url?: string; path?: string; key?: string; label?: string }) =>
  row.url ?? row.path ?? row.key ?? row.label;

function Row(props: { row: RailRow }) {
  return (
    <a
      class={railRow}
      href={props.row.path}
      data-rail-link
      aria-current={props.row.current ? "page" : undefined}
    >
      <span class={railTitleLine}>
        <StatusDot word={props.row.glyph} />
        <span class={`${railTitle} ${railText}`} data-rail="title">
          {props.row.title !== "" ? props.row.title : props.row.ref}
        </span>
        <Show when={props.row.trail !== ""}>
          <span class={railTrail} data-rail="trail">
            {props.row.trail}
          </span>
        </Show>
      </span>
      <span class={railFeature}>{props.row.feature}</span>
    </a>
  );
}

function Group(props: { group: RailGroup; state: RailState }) {
  const open = () => props.state.open()[props.group.key] ?? props.group.open;
  return (
    <details
      class="group/rg"
      data-rail-key={props.group.key}
      aria-label={props.group.title}
      open={open()}
      onToggle={(e) => {
        const next = e.currentTarget.open;
        if (next !== open()) props.state.setOpen({ ...props.state.open(), [props.group.key]: next });
      }}
    >
      <summary class={railGroupHead}>
        <Icon name="chev" class="size-3 text-meta transition-[rotate] duration-(--motion-fast) group-open/rg:rotate-90" />
        <span>{props.group.title}</span>
        <span class="ml-auto font-normal text-meta" data-rail="count">
          {props.group.count}
        </span>
      </summary>
      <For each={props.group.rows}>{(row) => <Row row={row} />}</For>
    </details>
  );
}

function RailBody(props: { view: Rail; state: RailState }) {
  return (
    <div id="rail-body" class="flex flex-col gap-1">
      <For each={props.view.groups} fallback={<p class="px-2 text-xs text-muted">Nothing here yet.</p>}>
        {(group) => <Group group={group} state={props.state} />}
      </For>
    </div>
  );
}

function NavLink(props: { item: NavItem }) {
  return (
    <a
      class={navLink}
      href={props.item.path}
      data-key={props.item.key}
      aria-current={props.item.current ? "page" : undefined}
    >
      <Icon name={props.item.icon as IconName} />
      <span class={railText}>{props.item.label}</span>
      <Show when={props.item.badge}>
        <span class={navCount(props.item.warn)}>{props.item.badge}</span>
      </Show>
    </a>
  );
}

function Head(props: { state: RailState; nav: RailNav }) {
  return (
    <div
      class="flex flex-none items-center gap-1 pt-2 min-phone:group-data-[collapsed]/app:flex-col"
      id="sidebar-head"
    >
      <details class="relative min-w-0 flex-1 min-phone:group-data-[collapsed]/app:flex-none" data-scope-menu>
        <summary class={scopeSummary}>
          <span
            class="grid size-5 flex-none place-items-center rounded-[5px] bg-fg text-surface [&_svg]:size-[13px] [&_svg]:stroke-2"
            aria-hidden="true"
          >
            <Icon name="term" />
          </span>
          <span class={`truncate ${railText}`}>{props.nav.scope}</span>
          <Show when={props.nav.running !== ""}>
            <span class="ml-auto text-xs font-normal whitespace-nowrap text-meta min-phone:group-data-[collapsed]/app:hidden">
              {props.nav.running}
            </span>
          </Show>
        </summary>
        <nav
          class={scopeList}
          aria-label="scope"
          onClick={(e) => e.currentTarget.closest("details")?.removeAttribute("open")}
        >
          <For each={props.nav.scopes}>
            {(scope) => (
              <a
                class={scopeLink}
                href={scope.path}
                data-key={scope.key || undefined}
                aria-current={scope.current ? "true" : undefined}
              >
                <span class="truncate">{scope.label}</span>
                <Show when={scope.running !== ""}>
                  <span class="ml-auto text-xs whitespace-nowrap text-meta">{scope.running}</span>
                </Show>
                <Show when={scope.key !== ""}>
                  <Kbd class={scope.running === "" ? "ml-auto" : ""}>{scope.key}</Kbd>
                </Show>
              </a>
            )}
          </For>
        </nav>
      </details>
      <button
        type="button"
        class={button({
          variant: "ghost",
          small: true,
          class: "w-6 flex-none px-0 text-meta hover:text-fg max-phone:hidden min-phone:group-data-[collapsed]/app:[&_svg]:-scale-x-100",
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

function RailFoot(props: { view: Rail; at: number }) {
  return (
    <footer class="flex flex-none flex-col gap-1" id="rail-footer">
      <div class="flex flex-col gap-2 px-2 pb-1 empty:hidden min-phone:group-data-[collapsed]/app:hidden">
        <For each={props.view.limits}>
          {(limit) => (
            <span
              class="grid grid-cols-[4.5rem_1fr_auto] items-center gap-2 text-xs text-muted [&_.meter]:w-auto"
              title={limit.reset}
            >
              <span>{limit.label}</span>
              <Show
                when={limit.warn}
                fallback={<Progress percent={limit.pct} label={limit.label} />}
              >
                <Progress percent={limit.pct} word="failed" label={limit.label} />
              </Show>
              <span class="tabular-nums text-meta" data-rail="limit">
                {limit.value}
              </span>
            </span>
          )}
        </For>
        <Show
          when={props.view.health.error}
          fallback={
            <Show when={props.view.health.stale}>
              <Alert word="attention" class="text-inherit">
                last good observe: {stampAgo(props.view.health.observe.stamp, props.at)}
              </Alert>
            </Show>
          }
        >
          {(error) => (
            <Alert word="failed" class="text-inherit">
              tick failed {stampAgo(error().age.stamp, props.at)}: {error().message}
            </Alert>
          )}
        </Show>
      </div>
    </footer>
  );
}

function Sidebar(props: { state: RailState }) {
  const location = useLocation();
  const [tick, setTick] = createSignal(Date.now(), { name: "rail-tick" });
  onSettled(() => {
    const id = setInterval(() => setTick(Date.now()), 1000);
    return () => clearInterval(id);
  });
  const view = useView<Rail>(() => railPath(`${location.pathname}${location.search}`), railKey);
  return (
    <aside
      class="sticky top-0 flex h-screen w-(--rail-w) flex-none flex-col gap-1 overflow-y-auto bg-rail-bg px-2 max-phone:hidden max-phone:h-auto max-phone:min-h-screen max-phone:w-full max-phone:group-data-[menu]/app:flex max-phone:group-has-[[data-route=home]]/app:flex min-phone:group-data-[collapsed]/app:w-(--rail-w-collapsed) min-phone:group-data-[collapsed]/app:overflow-x-hidden min-phone:group-data-[collapsed]/app:px-[6px]"
      id="sidebar"
      aria-label="sections"
    >
      <Errored fallback={null}>
        <Loading>
          <Head state={props.state} nav={view.nav} />
          <nav class="flex flex-none flex-col gap-0.5 py-1" id="sidebar-nav" aria-label="pages">
            <For each={view.nav.items}>{(item) => <NavLink item={item} />}</For>
          </nav>
        </Loading>
      </Errored>
      <button
        type="button"
        class={`${navLink} w-full cursor-pointer border-0 bg-transparent text-left`}
        data-key="mod+k"
        onClick={() => props.state.setSearching(true)}
      >
        <Icon name="search" />
        <span class={railText}>Search</span>
        <Kbd class={navCount(false)}>⌘K</Kbd>
      </button>
      <div class="min-h-0 flex-1 overflow-x-hidden overflow-y-auto" id="rail">
        <Errored
          fallback={
            <p class="px-2 text-xs text-muted" role="alert">
              The rail failed to load.
            </p>
          }
        >
          <Loading fallback={<Skeleton label="Loading the rail" />}>
            <RailBody view={view} state={props.state} />
          </Loading>
        </Errored>
      </div>
      <div class="flex flex-none flex-col gap-1 border-t border-border-soft pt-2 pb-2 min-phone:group-data-[collapsed]/app:mt-auto">
        <Errored fallback={null}>
          <Loading>
            <RailFoot view={view} at={tick()} />
          </Loading>
        </Errored>
        <ActivityTray />
        <KeySheet />
      </div>
    </aside>
  );
}

function MenuButton(props: { state: RailState }) {
  return (
    <button
      type="button"
      class={button({ variant: "ghost", small: true, class: "fixed top-2 right-2 z-30 min-phone:hidden" })}
      aria-controls="sidebar"
      aria-expanded={props.state.menu() ? "true" : "false"}
      aria-label={props.state.menu() ? "Close menu" : "Open menu"}
      onClick={() => props.state.setMenu(!props.state.menu())}
    >
      <Icon name={props.state.menu() ? "x" : "panel"} />
    </button>
  );
}

export function Shell(props: { children?: JSX.Element }) {
  const state = createRailState();
  const location = useLocation();
  createEffect(
    () => location.pathname,
    () => {
      state.setMenu(false);
    },
    { name: "close-menu-on-navigate" },
  );
  return (
    <div
      class="group/app flex min-h-screen"
      data-collapsed={state.collapsed() ? "" : undefined}
      data-menu={state.menu() ? "" : undefined}
    >
      <Sidebar state={state} />
      <MenuButton state={state} />
      <PaletteMount open={state.searching()} onClose={() => state.setSearching(false)} />
      {props.children}
    </div>
  );
}
