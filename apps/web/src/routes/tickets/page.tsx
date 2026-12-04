import { Errored, For, Loading, Show } from "solid-js";
import { useLocation } from "@solidjs/router";
import { Avatar } from "@cc/ui/avatar.tsx";
import { Alert } from "@cc/ui/alert.tsx";
import { button } from "@cc/ui/button.tsx";
import { Badge } from "@cc/ui/badge.tsx";
import { StatusDot } from "@cc/ui/status-dot.tsx";
import { TabLinks } from "@cc/ui/tabs.tsx";
import { sectionCount } from "../../lib/page-styles.ts";
import { EmptyState } from "@cc/ui/empty-state.tsx";
import { PageHeader } from "@cc/ui/page-header.tsx";
import { Skeleton } from "@cc/ui/skeleton.tsx";
import { useView } from "../../api/views.ts";
import type { Board, FilterTab, Row, Section } from "@cc/wire/view.ts";

const plural = (n: number, one: string, many: string) => (n === 1 ? one : many);

const filterLinks = (tabs: FilterTab[]) =>
  tabs.map((tab) => ({ href: tab.path, label: tab.title, count: tab.count, current: tab.current }));

function spend(row: Row) {
  if (row.elapsed) return row.elapsed;
  if (row.spend_pct_week > 0) return `${row.spend_pct_week.toFixed(2)}% week`;
  return row.spend_tokens ? `${row.spend_tokens} tok` : "";
}

function RowOwner(props: { row: Row; context: Board["context"] }) {
  return (
    <Show when={props.context === "feature"} fallback={props.row.repo}>
      <Badge variant="outline" tone="soft" class="max-w-full">
        <Show when={props.row.project}>
          <Avatar initial={props.row.project_initial} hue={props.row.project_hue} title={props.row.project} />
        </Show>
        <span class="truncate">{props.row.feature_title}</span>
      </Badge>
    </Show>
  );
}

function TicketRow(props: { row: Row; context: Board["context"] }) {
  return (
    <div
      class="flex items-stretch hover:bg-surface-2 data-[cursor]:shadow-[inset_2px_0_0_var(--color-accent)] data-[selected]:bg-accent-soft"
      data-row=""
    >
      <Show
        when={props.row.selectable}
        fallback={<span class="w-8 shrink-0 border-b border-border-soft" aria-hidden="true" />}
      >
        <label class="flex w-8 shrink-0 cursor-pointer items-center justify-center border-b border-border-soft">
          <input
            type="checkbox"
            data-select=""
            value={props.row.url}
            data-feature={props.row.feature}
            data-armed={props.row.armed ? "" : undefined}
            aria-label={`select ${props.row.ref}`}
          />
        </label>
      </Show>
      <a
        class="min-w-0 flex-1 grid min-h-[46px] grid-cols-[auto_minmax(0,1fr)_auto] items-center gap-x-3 gap-y-1 border-b border-border-soft px-2 py-1 text-inherit no-underline hover:bg-surface-2 md:grid-cols-[auto_4rem_minmax(0,1fr)_9rem_3.5rem_3.5rem_7rem]"
        href={props.row.session_path}
        data-ref={props.row.ref}
      >
        <StatusDot word={props.row.glyph} pulse={props.row.alive} title={props.row.label} />
        <span class="hidden font-mono text-xs text-meta md:inline">{props.row.ref}</span>
        <span class="grid min-w-0">
          <b class="truncate text-sm font-medium">{props.row.title || "untitled"}</b>
          <span class="truncate text-xs text-muted">
            <Show when={props.row.protected.length > 0}>
              <Badge variant="warning">protected</Badge>{" "}
            </Show>
            {props.row.queued ? props.row.label : props.row.detail}
            <Show when={props.row.locked_behind > 0}>
              {" "}
              <b class="text-fg-2">
                Locks {props.row.locked_behind} {plural(props.row.locked_behind, "ticket", "tickets")}.
              </b>
            </Show>
          </span>
        </span>
        <span class="hidden truncate text-xs text-fg-2 md:block">
          <RowOwner row={props.row} context={props.context} />
        </span>
        <span class="hidden font-mono text-xs md:inline">
          <Show when={props.row.checks_total}>
            {props.row.checks_passed}/{props.row.checks_total}
          </Show>
        </span>
        <span class="hidden font-mono text-xs md:inline">
          <Show when={props.row.pr_number}>#{props.row.pr_number}</Show>
        </span>
        <span class="justify-self-end font-mono text-xs text-fg-2">{spend(props.row)}</span>
      </a>
    </div>
  );
}

function BoardSection(props: { section: Section; context: Board["context"] }) {
  const id = () => `section-${props.section.key}`;
  return (
    <section data-section={props.section.key} aria-labelledby={id()}>
      <h2
        id={id()}
        class="flex h-[34px] items-center gap-2 border-b border-border-soft px-2 text-sm font-medium text-fg-2"
      >
        {props.section.title} <span class={sectionCount}>{props.section.rows.length}</span>
        <Show when={props.section.key === "ready" || props.section.key === "blocked"}>
          <span class="ml-auto flex gap-2 text-xs font-normal">
            <button type="button" class={button({ small: true })} data-select-all="">
              Select all
            </button>
            <button type="button" class={button({ small: true })} data-select-clear="">
              Clear
            </button>
          </span>
        </Show>
      </h2>
      <For each={props.section.rows}>{(row) => <TicketRow row={row} context={props.context} />}</For>
    </section>
  );
}

export default function Tickets() {
  const location = useLocation();
  const board = useView<Board>(() => `/tickets${location.search}`, "url");

  return (
    <section data-route="tickets">
      <Errored fallback={<Alert word="failed">Tickets failed to load.</Alert>}>
        <Loading fallback={<Skeleton label="Loading tickets" />}>
          <h1>All tickets</h1>
          <PageHeader>
            {board.open_count} open across {board.feature_count} {plural(board.feature_count, "feature", "features")} in{" "}
            {board.project_count} {plural(board.project_count, "project", "projects")}.
          </PageHeader>
          <TabLinks label="ticket filters" links={filterLinks(board.tabs)} />
          <div id="board">
            <For
              each={board.sections}
              fallback={
                <EmptyState class="px-2 py-3 text-sm">
                  {board.ticket_count === 0 && board.repo_scope
                    ? "No tickets in this repo yet"
                    : "No tickets match this view."}
                </EmptyState>
              }
            >
              {(section) => <BoardSection section={section} context={board.context} />}
            </For>
          </div>
        </Loading>
      </Errored>
      <div
        id="select-bar"
        role="region"
        aria-label="selection"
        hidden
        class="fixed inset-x-0 bottom-4 z-20 mx-auto flex w-fit max-w-[calc(100%-2rem)] flex-wrap items-center gap-3 rounded-lg border border-accent-line bg-surface px-4 py-2 shadow-lg"
      >
        <span class="text-sm" data-select-summary="" aria-live="polite" />
        <button type="button" class={button({ small: true })} data-select-reset="">
          Clear
        </button>
        <a class={button({ variant: "primary", small: true })} href="/launch" data-select-launch="" />
      </div>
    </section>
  );
}
