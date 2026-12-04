import { useLocation } from "@solidjs/router";
import type { JSX } from "@solidjs/web";
import { createSignal, Errored, For, Loading, onCleanup, onSettled, Show } from "solid-js";
import { ActivityTray } from "./activity-tray.tsx";
import { shortAge } from "../../primitives/clock.ts";
import { elapsed } from "../../lib/elapsed.ts";
import { KeySheet } from "./key-sheet.tsx";
import { Skeleton } from "@cc/ui/skeleton.tsx";
import { persisted } from "../../primitives/persisted.ts";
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
import {
  failedInk,
  navCount,
  navLabel,
  navLink,
  navList,
  railHeading,
  railLink,
  railMeta,
  railNote,
  railTitle,
  scopeCount,
  scopeLink,
  scopeList,
  scopeMenu,
  scopeSummary,
} from "./styles.ts";
import { Avatar } from "@cc/ui/avatar.tsx";
import { Alert } from "@cc/ui/alert.tsx";
import { Badge } from "@cc/ui/badge.tsx";
import { Button, button } from "@cc/ui/button.tsx";
import { Icon, type IconName } from "@cc/ui/icon.tsx";
import { Progress } from "@cc/ui/progress.tsx";
import { StatusDot } from "@cc/ui/status-dot.tsx";
import { useView } from "../../api/views.ts";
import { postVerb } from "../../api/actions.ts";
import type { NavItem, Rail, RailFeature, RailItem, RailNav } from "@cc/wire/view.ts";
import type { ProjectMark } from "@cc/wire/viewkit.ts";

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

const railGroup = "[&+&]:mt-[14px]";
const itemRef ="min-w-[3ch] flex-none font-mono text-2xs tabular-nums text-meta";

function ItemLink(props: { item: RailItem; kind?: "working" | "waiting" | "card"; children: JSX.Element }) {
  return (
    <a
      class={railLink({ kind: props.kind })}
      data-rail-link
      href={props.item.path}
      aria-current={props.item.selected ? "page" : undefined}
    >
      <StatusDot word={props.item.glyph} />
      {props.children}
    </a>
  );
}

function WorkingItem(props: { item: RailItem; tick: number }) {
  return (
    <ItemLink item={props.item} kind="working">
      <span class={itemRef}>{props.item.ref}</span>
      <span class={railTitle} data-rail="title">
        {props.item.title}
      </span>
      <Show when={props.item.protected}>
        <Badge variant="warning">protected</Badge>
      </Show>
      <span class="sr-only">{props.item.label}</span>
      <Show when={props.item.started !== ""}>
        <span class={railMeta} data-rail="timer">
          {elapsed(props.tick - Date.parse(props.item.started))}
        </span>
      </Show>
    </ItemLink>
  );
}

function WaitingItem(props: { item: RailItem }) {
  return (
    <ItemLink item={props.item} kind="waiting">
      <span class={itemRef}>{props.item.ref}</span>
      <span class={`${railTitle} text-muted`} data-rail="title">
        {props.item.title}
      </span>
      <Show when={props.item.protected}>
        <Badge variant="warning">protected</Badge>
      </Show>
      <span class="order-3 flex-none text-2xs whitespace-nowrap text-meta">{props.item.label}</span>
    </ItemLink>
  );
}

const cardAct = "relative z-1 pt-[6px] pl-[22px]";
const refusal = `flex items-center gap-[6px] pt-[6px] pl-[22px] text-xs [overflow-wrap:anywhere] ${failedInk}`;

function ItemVerb(props: { item: RailItem }) {
  const verb = useVerb(() => props.item);
  return (
    <>
      <Show when={!props.item.pending}>
        <form
          class={cardAct}
          onSubmit={(e) => {
            e.preventDefault();
            void verb.run(props.item.verb);
          }}
        >
          <Button small type="submit" disabled={verb.busy()}>
            {props.item.verb}
          </Button>
        </form>
      </Show>
      <Show when={props.item.refusal !== ""}>
        <p class={refusal} data-rail="refusal">
          {props.item.refusal}
        </p>
      </Show>
      <Show when={verb.error() !== ""}>
        <p class={refusal} data-rail="refusal" role="alert">
          {verb.error()}
        </p>
      </Show>
    </>
  );
}

function NeedsYouCard(props: { item: RailItem; at: number }) {
  return (
    <div
      class="group/card relative mb-1 grid gap-[3px] rounded-lg border border-border bg-surface px-[10px] pt-[9px] pb-[10px] hover:border-border-strong has-[a[aria-current=page]]:border-accent-line has-[a[aria-current=page]]:shadow-[0_0_0_3px_var(--color-accent-soft)] has-[[data-rail-link]:focus-visible]:shadow-focus"
      data-rail="card"
      data-glyph={props.item.glyph}
    >
      <ItemLink item={props.item} kind="card">
        <span class={railTitle}>{props.item.title}</span>
        <Show when={props.item.protected}>
          <Badge variant="warning">protected</Badge>
        </Show>
        <Show when={props.item.updated.stamp !== ""}>
          <time class={railMeta} datetime={props.item.updated.stamp}>
            {shortAge(props.item.updated.stamp, props.at)}
          </time>
        </Show>
      </ItemLink>
      <p class="flex min-w-0 items-center gap-[6px] truncate pl-[22px] text-xs text-muted">
        <Mark mark={props.item.project} />
        <span>{props.item.feature}</span>
        <span aria-hidden="true">·</span>
        <span class="flex-none font-mono text-xs text-meta">{props.item.ref}</span>
      </p>
      <p
        class="mt-0.5 line-clamp-2 pl-[22px] text-xs whitespace-normal text-fg-2 [overflow-wrap:anywhere]"
        data-rail="reason"
      >
        <b class="font-medium group-data-[glyph=attention]/card:text-accent group-data-[glyph=failed]/card:text-[color-mix(in_oklab,var(--color-s-failed),var(--color-ink)_12%)]">
          {props.item.label}.
        </b>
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
        <a class={`${cardAct} max-[759px]:min-h-(--hit-min)`} href={props.item.path}>
          Reply
        </a>
      </Show>
    </div>
  );
}

const featureSummary =
  "flex min-h-[28px] cursor-pointer list-none items-center gap-[7px] rounded-sm pr-2 text-sm font-medium text-fg-2 hover:bg-surface-3 max-[759px]:min-h-(--hit-min) [&::-webkit-details-marker]:hidden";
const chevron =
  "ml-[5px] size-3 flex-none text-meta transition-[rotate] duration-(--motion-fast) group-open/feature:rotate-90";
const featureCount =
  "ml-auto inline-flex items-center gap-2 text-xs font-normal whitespace-nowrap text-meta";
const tally = "inline-flex items-center gap-1 before:size-1.5 before:rounded-full before:content-['']";

function FeatureGroup(props: { feature: RailFeature; state: SidebarState; forced: boolean; tick: number }) {
  const key = () => props.feature.key;
  return (
    <details
      class="group/feature"
      data-rail-key={key()}
      data-rail-forced={props.forced ? "" : undefined}
      open={props.forced || !props.state.closed().includes(key())}
      onToggle={(e) => {
        if (!props.forced) props.state.setClosed(withOpen(props.state.closed(), key(), e.currentTarget.open));
      }}
    >
      <summary class={featureSummary}>
        <Icon name="chev" class={chevron} />
        <For each={props.feature.marks}>{(mark) => <Mark mark={mark} />}</For>
        <span class="min-w-0 truncate">{props.feature.name}</span>{" "}
        <span class={featureCount}>
          <span class={`${tally} before:bg-(--glyph)`} data-glyph="running">
            {props.feature.working.length} working
          </span>
          <span
            class={`${tally} before:bg-transparent before:shadow-[inset_0_0_0_1.5px_var(--color-meta)]`}
            data-rail="waiting"
          >
            {waitingCount(props.feature)} waiting
          </span>
          <span title="merged">
            {props.feature.merged}/{props.feature.total}
          </span>
        </span>
      </summary>
      <Show when={props.feature.working.length > 0}>
        <div class="flex flex-col" role="group" aria-label="Working">
          <For each={props.feature.working}>{(item) => <WorkingItem item={item} tick={props.tick} />}</For>
        </div>
      </Show>
      <Show when={waitingCount(props.feature) > 0}>
        <div class="flex flex-col" role="group" aria-labelledby={`waiting-${key()}`}>
          <p class="mt-[6px] mb-0.5 pl-[31px] text-2xs font-medium text-meta" id={`waiting-${key()}`}>
            Waiting
          </p>
          <For each={props.feature.waiting}>{(item) => <WaitingItem item={item} />}</For>
          <Show when={waitingLine(props.feature) !== ""}>
            <p class="mt-0.5 mb-1 pr-2 pl-[31px] text-xs text-meta" data-rail="waiting-line">
              {waitingLine(props.feature)}
            </p>
          </Show>
        </div>
      </Show>
    </details>
  );
}

const settledTitle = `${railTitle} text-muted no-underline hover:text-fg-2 hover:underline`;

function SettledRow(props: { item: RailItem }) {
  const verb = useVerb(() => props.item);
  const label = () => (props.item.title !== "" ? props.item.title : props.item.ref);
  const refused = () => props.item.refusal !== "";
  return (
    <div
      class="flex min-h-[30px] items-center gap-2 pr-1 pl-2 text-sm [&_.glyph]:flex-none"
      data-glyph={props.item.glyph}
    >
      <StatusDot word={props.item.glyph} />
      <Show
        when={props.item.prurl !== ""}
        fallback={
          <a class={settledTitle} href={props.item.path}>
            {label()}
          </a>
        }
      >
        <a
          class={settledTitle}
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
          class="flex-none"
          onSubmit={(e) => {
            e.preventDefault();
            void verb.run(props.item.verb);
          }}
        >
          <button
            class="inline-flex size-6 flex-none cursor-pointer items-center justify-center rounded-sm border-0 bg-transparent p-0 text-meta hover:bg-surface-3 hover:text-fg-2 data-[refused]:text-[color-mix(in_oklab,var(--color-s-failed),var(--color-ink)_12%)]"
            type="submit"
            disabled={verb.busy()}
            data-refused={refused() ? "" : undefined}
            aria-label={`Remove the worktree for ${props.item.ref}${refused() ? `. Refused: ${props.item.refusal}` : ""}`}
            title={refused() ? `Refused: ${props.item.refusal}` : "Remove the worktree"}
          >
            <Icon name="broom" class="size-[14px]" />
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
        fallback={<p class={railNote}>Nothing matches “{props.view.query}”.</p>}
      >
        <Show when={props.view.needs_you.length > 0}>
          <section class={railGroup} data-group="needs-you" aria-label="Needs you">
            <h2 class={railHeading}>Needs you</h2>
            <For each={props.view.needs_you}>{(item) => <NeedsYouCard item={item} at={props.tick} />}</For>
          </section>
        </Show>
        <section class={railGroup} data-group="in-flight" aria-label="In flight">
          <h2 class={railHeading}>In flight</h2>
          <For
            each={props.view.features}
            fallback={<p class={railNote}>{forced() ? "No match." : "Nothing in flight."}</p>}
          >
            {(feature) => (
              <FeatureGroup feature={feature} state={props.state} forced={forced()} tick={props.tick} />
            )}
          </For>
        </section>
        <Show when={props.view.settled.items.length > 0 || forced()}>
          <section class={railGroup} data-group="settled" aria-label="Settled">
            <details
              class="group/feature"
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
              <summary class={featureSummary}>
                <Icon name="chev" class={chevron} />
                <span class="min-w-0 truncate">Settled</span>{" "}
                <span class={featureCount}>{props.view.settled.items.length}</span>
              </summary>
              <For each={props.view.settled.items} fallback={<p class={railNote}>No match.</p>}>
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
    <footer
      class="flex flex-col gap-2 px-2 pt-2 pb-1 empty:hidden min-[760px]:group-data-[collapsed]/app:hidden"
      id="rail-footer"
    >
      <For each={props.view.gauges}>
        {(gauge) => (
          <span class="grid grid-cols-[4.5rem_1fr_auto] items-center gap-2 text-xs text-muted [&_.meter]:w-auto">
            <span>{gauge.label}</span>
            <Progress percent={gauge.pct} stale={gauge.stale} label={gauge.label} />
            <span class="tabular-nums text-meta" data-rail="pct">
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
    </footer>
  );
}

function SidebarHead(props: { state: SidebarState; view: Rail }) {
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
      <Errored fallback={null}>
        <Loading>
          <a
            class={button({
              variant: "ghost",
              small: true,
              class:
                "ml-auto w-6 px-0 text-meta hover:text-fg min-[760px]:group-data-[collapsed]/app:ml-0",
            })}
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
        class={button({
          variant: "ghost",
          small: true,
          class:
            "w-6 px-0 text-meta hover:text-fg max-[759px]:hidden min-[760px]:group-data-[collapsed]/app:order-first min-[760px]:group-data-[collapsed]/app:ml-0 min-[760px]:group-data-[collapsed]/app:[&_svg]:-scale-x-100",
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

function ScopeMenu(props: { nav: RailNav }) {
  return (
    <details class={scopeMenu}>
      <summary class={scopeSummary}>
        <Show when={props.nav.project}>{(project) => <Mark mark={project()} />}</Show>
        {props.nav.scope}
        <Show when={props.nav.running > 0}>
          <span class={scopeCount}>{props.nav.running} running</span>
        </Show>
      </summary>
      <nav
        class={scopeList}
        aria-label="scope"
        onClick={(e) => e.currentTarget.closest("details")?.removeAttribute("open")}
      >
        <a
          class={scopeLink}
          href="/tickets"
          data-key="g 0"
          aria-current={props.nav.unscoped ? "true" : undefined}
        >
          All projects
        </a>
        <For each={props.nav.scopes}>
          {(scope) => (
            <a
              class={scopeLink}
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
      class={navLink}
      href={props.item.path}
      data-key={props.item.key}
      aria-current={props.item.current ? "page" : undefined}
    >
      <Icon name={props.item.icon as IconName} />
      <span class={navLabel}>{props.item.label}</span>
      <Show when={props.item.badge}>
        <span class={navCount({ warn: props.item.warn })}>{props.item.badge}</span>
      </Show>
    </a>
  );
}

function SidebarNav(props: { view: Rail }) {
  return (
    <>
      <ScopeMenu nav={props.view.nav} />
      <nav class={navList} id="sidebar-nav" aria-label="pages">
        <For each={props.view.nav.items}>{(item) => <NavLink item={item} />}</For>
      </nav>
    </>
  );
}

function RailSearch(props: { state: SidebarState; onQuery: (query: string) => void }) {
  let timer: ReturnType<typeof setTimeout> | undefined;
  onCleanup(() => clearTimeout(timer));
  return (
    <form
      class="relative mx-2 mb-1 flex-none min-[760px]:group-data-[collapsed]/app:sr-only"
      role="search"
      onSubmit={(e) => e.preventDefault()}
    >
      <input
        id="rail-search"
        class="box-border h-[30px] w-full rounded-sm border border-border bg-surface pr-10 pl-[30px] text-sm text-fg placeholder:text-muted"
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
      <Icon name="search" class="pointer-events-none absolute top-2 left-[9px] text-meta" />
      <kbd class="absolute top-[6px] right-[7px]" aria-hidden="true">
        ⌘K
      </kbd>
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
      class="sticky top-0 flex h-screen w-[var(--sidebar-w)] flex-none flex-col gap-1 overflow-y-auto bg-canvas px-2 max-[759px]:hidden max-[759px]:group-has-[[data-route=home]]/app:flex max-[759px]:group-has-[[data-route=home]]/app:h-auto max-[759px]:group-has-[[data-route=home]]/app:min-h-screen max-[759px]:group-has-[[data-route=home]]/app:w-full min-[760px]:group-data-[collapsed]/app:w-[var(--sidebar-strip)] min-[760px]:group-data-[collapsed]/app:overflow-x-hidden min-[760px]:group-data-[collapsed]/app:px-[6px]"
      id="sidebar"
      aria-label="sections"
    >
      <SidebarHead state={props.state} view={view} />
      <RailSearch state={props.state} onQuery={setQuery} />
      <Errored fallback={null}>
        <Loading>
          <SidebarNav view={view} />
        </Loading>
      </Errored>
      <div
        class="min-h-0 flex-1 overflow-x-hidden overflow-y-auto min-[760px]:group-data-[collapsed]/app:hidden"
        id="rail"
      >
        <Errored
          fallback={
            <p class={railNote} role="alert">
              The rail failed to load.
            </p>
          }
        >
          <Loading fallback={<Skeleton label="Loading the rail" />}>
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
      class="group/app flex min-h-screen"
      style={{ "--sidebar-w": `${shown()}px` }}
      data-collapsed={state.collapsed() ? "" : undefined}
    >
      <Sidebar state={state} />
      <Resizer state={state} width={shown()} />
      {props.children}
    </div>
  );
}
