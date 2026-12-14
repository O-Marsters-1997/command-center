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
  railHidden,
  railRow,
  railSeeAll,
  railSearch,
  railText,
  railTitle,
  railTrail,
  scopeLink,
  scopeList,
  scopeSeparator,
  scopeSummary,
  scopeTitle,
  footLink,
} from "./styles.ts";
import { Alert } from "@cc/ui/alert.tsx";
import { button } from "@cc/ui/button.tsx";
import { Collapsible } from "@cc/ui/collapsible.tsx";
import { Icon, type IconName } from "@cc/ui/icon.tsx";
import { iconButton } from "@cc/ui/icon-button.tsx";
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
      title={`${props.row.title || props.row.ref} · ${props.row.feature}`}
    >
      <StatusDot word={props.row.glyph} pulse={props.row.glyph === "running"} />
      <span class={`${railTitle} ${railText}`} data-rail="title">
        {props.row.title !== "" ? props.row.title : props.row.ref}
      </span>
      <span class={railTrail} data-rail="trail">
        <span data-rail="time" class={railHidden}>
          {props.row.trail}
        </span>
        <Show when={props.row.unread}>
          <span data-rail="unread" class="size-1.5 flex-none rounded-full bg-s-attention">
            <span class="sr-only">New output</span>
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
    <Collapsible
      keepMounted
      class="group/rg not-first:mt-3.5 min-phone:group-data-[collapsed]/app:not-first:mt-0 min-phone:group-data-[collapsed]/app:not-open:hidden"
      data-rail-key={props.group.key}
      aria-label={props.group.title}
      open={open()}
      onToggle={(e) => {
        const next = e.currentTarget.open;
        if (next !== open()) props.state.setOpen({ ...props.state.open(), [props.group.key]: next });
      }}
      summaryClass={railGroupHead}
      summary={
        <>
          <span>{props.group.title}</span>
          <span class="tabular-nums text-meta" data-rail="count">
            {props.group.count}
          </span>
          <Icon
            name="chev"
            class="ml-auto size-3.5 text-meta transition-[rotate] duration-(--motion-base) ease-out group-open/rg:rotate-90"
          />
        </>
      }
    >
      <div inert={!open()}>
        <For each={props.group.rows}>{(row) => <Row row={row} />}</For>
        <Show when={props.group.see_all !== ""}>
          <a class={railSeeAll} href={props.group.see_all} data-rail-link data-rail="see-all">
            See all done →
          </a>
        </Show>
      </div>
    </Collapsible>
  );
}

function RailBody(props: { view: Rail; state: RailState }) {
  return (
    <div id="rail-body" class="flex flex-col">
      <For each={props.view.groups} fallback={<p class="px-2 text-sm text-meta">Nothing here yet.</p>}>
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
      title={props.item.label}
    >
      <Icon name={props.item.icon as IconName} />
      <span class={`min-w-0 flex-1 truncate ${railText}`}>{props.item.label}</span>
      <Show when={props.item.badge}>
        <span class={navCount(props.item.warn)}>{props.item.badge}</span>
      </Show>
    </a>
  );
}

function FootItem(props: { item: NavItem }) {
  return (
    <Show when={props.item.path !== "" && props.item.path !== "/activity"}>
      <a
        class={footLink}
        href={props.item.path}
        data-key={props.item.key}
        aria-current={props.item.current ? "page" : undefined}
        title={props.item.label}
      >
        <Icon name={props.item.icon as IconName} />
        <span class={`min-w-0 flex-1 truncate ${railText}`}>{props.item.label}</span>
        <Show when={props.item.badge}>
          <span class={navCount(props.item.warn)}>{props.item.badge}</span>
        </Show>
      </a>
    </Show>
  );
}

function Head(props: { state: RailState; nav: RailNav }) {
  return (
    <div
      class="flex h-(--bar-h) flex-none items-center gap-1 pr-2.5 pl-2 min-phone:group-data-[collapsed]/app:h-auto min-phone:group-data-[collapsed]/app:flex-col min-phone:group-data-[collapsed]/app:px-0 min-phone:group-data-[collapsed]/app:pt-3 min-phone:group-data-[collapsed]/app:pb-2"
      id="sidebar-head"
    >
      <details class="group/scope relative mr-auto min-w-0 min-phone:group-data-[collapsed]/app:mr-0" data-scope-menu>
        <summary class={scopeSummary} title="Scope  ⌘0–⌘9">
          <span
            class="size-4 flex-none rounded-xs bg-fg shadow-[inset_0_0_0_4px_var(--color-fg),inset_0_0_0_5.5px_var(--color-rail-bg)]"
            aria-hidden="true"
          />
          <span class={`truncate ${railText}`}>{props.nav.scope}</span>
          <Icon name="down" class={`size-3 text-meta ${railHidden}`} />
        </summary>
        <nav
          class={scopeList}
          aria-label="scope"
          onClick={(e) => e.currentTarget.closest("details")?.removeAttribute("open")}
        >
          <p class={scopeTitle}>Scope</p>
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
                  <span class="ml-auto text-sm whitespace-nowrap text-meta">{scope.running}</span>
                </Show>
                <Show when={scope.key !== ""}>
                  <Kbd class={scope.running === "" ? "ml-auto" : ""}>{scope.key}</Kbd>
                </Show>
              </a>
            )}
          </For>
          <div class={scopeSeparator} role="separator" />
          <a class={scopeLink} href="/projects">
            Manage projects
          </a>
        </nav>
      </details>
      <button
        type="button"
        data-component="icon-button"
        class={[iconButton, "max-phone:hidden min-phone:group-data-[collapsed]/app:[&_svg]:-scale-x-100"]}
        data-key="["
        aria-controls="sidebar"
        aria-expanded={props.state.collapsed() ? "false" : "true"}
        aria-label="Collapse the rail"
        title="Collapse the rail  ["
        onClick={() => props.state.setCollapsed(!props.state.collapsed())}
      >
        <Icon name="panel" class="-scale-x-100" />
      </button>
    </div>
  );
}

function Limits(props: { view: Rail; at: number }) {
  return (
    <div class="flex flex-col gap-1.5 px-2 pt-1 pb-2.5 empty:hidden min-phone:group-data-[collapsed]/app:hidden">
      <For each={props.view.limits}>
        {(limit) => (
          <span
            class="grid grid-cols-[5.5em_minmax(0,1fr)_minmax(3em,auto)] items-center gap-2.5 text-sm text-muted [&_.meter]:w-auto"
            title={limit.reset}
          >
            <span>{limit.label}</span>
            <Show when={limit.warn} fallback={<Progress percent={limit.pct} label={limit.label} />}>
              <Progress percent={limit.pct} word="failed" label={limit.label} />
            </Show>
            <span class="text-right whitespace-nowrap tabular-nums text-fg-2" data-rail="limit">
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
      class="sticky top-0 flex h-screen w-(--rail-w) flex-none flex-col overflow-hidden border-r border-r-border-soft bg-rail-bg max-phone:hidden max-phone:h-auto max-phone:min-h-screen max-phone:w-full max-phone:overflow-y-auto max-phone:border-r-0 max-phone:group-data-[menu]/app:flex min-phone:group-data-[collapsed]/app:w-(--rail-w-collapsed)"
      id="sidebar"
      aria-label="sections"
    >
      <Errored fallback={null}>
        <Loading>
          <Head state={props.state} nav={view.nav} />
        </Loading>
      </Errored>
      <button
        type="button"
        class={railSearch}
        data-key="mod+k"
        onClick={() => props.state.setSearching(true)}
      >
        <Icon name="search" class="size-3.5 text-icon" />
        <span class={`flex-1 ${railText}`}>Search</span>
        <Kbd class={railHidden}>⌘K</Kbd>
      </button>
      <nav
        class="flex flex-none flex-col gap-px border-b border-border-soft px-1.5 pb-2.5 max-phone:order-4 max-phone:border-t max-phone:border-b-0 max-phone:pt-2"
        id="sidebar-nav"
        aria-label="pages"
      >
        <Errored fallback={null}>
          <Loading>
            <For each={view.nav.items}>{(item) => <NavLink item={item} />}</For>
          </Loading>
        </Errored>
      </nav>
      <div
        class="min-h-0 flex-1 overflow-x-hidden overflow-y-auto px-1.5 pt-2 pb-4 max-phone:order-3 max-phone:flex-none max-phone:overflow-visible"
        id="rail"
      >
        <Errored
          fallback={
            <p class="px-2 text-sm text-meta" role="alert">
              The rail failed to load.
            </p>
          }
        >
          <Loading fallback={<Skeleton label="Loading the rail" />}>
            <RailBody view={view} state={props.state} />
          </Loading>
        </Errored>
      </div>
      <footer class="flex-none border-t border-border-soft px-1.5 py-2 max-phone:order-5" id="rail-footer">
        <Errored fallback={null}>
          <Loading>
            <Limits view={view} at={tick()} />
          </Loading>
        </Errored>
        <nav class="flex flex-col gap-px" aria-label="more">
          <ActivityTray />
          <Errored fallback={null}>
            <Loading>
              <For each={view.nav.foot}>{(item) => <FootItem item={item} />}</For>
            </Loading>
          </Errored>
          <KeySheet />
        </nav>
      </footer>
    </aside>
  );
}

function MenuButton(props: { state: RailState }) {
  return (
    <button
      type="button"
      class={button({ variant: "ghost", small: true, class: "fixed top-2 left-1 z-30 min-phone:hidden" })}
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
      class="group/app grid min-h-screen grid-cols-[var(--rail-w)_minmax(0,1fr)] data-[collapsed]:grid-cols-[var(--rail-w-collapsed)_minmax(0,1fr)] max-phone:grid-cols-[minmax(0,1fr)]"
      data-collapsed={state.collapsed() ? "" : undefined}
      data-menu={state.menu() ? "" : undefined}
    >
      <Sidebar state={state} />
      <Show when={!location.pathname.startsWith("/s/") || state.menu()}>
        <MenuButton state={state} />
      </Show>
      <PaletteMount open={state.searching()} onClose={() => state.setSearching(false)} />
      {props.children}
    </div>
  );
}
