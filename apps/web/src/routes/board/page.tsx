import { Errored, For, Loading, Show } from "solid-js";
import { now, shortAge } from "../../primitives/clock.ts";
import { button } from "@cc/ui/button.tsx";
import { Badge } from "@cc/ui/badge.tsx";
import { StatusDot } from "@cc/ui/status-dot.tsx";
import { sectionCount } from "../../lib/page-styles.ts";
import { Skeleton } from "@cc/ui/skeleton.tsx";
import { useView } from "../../api/views.ts";
import type { Board as BoardView, Row, Section } from "@cc/wire/view.ts";

const selectable = new Set(["ready", "blocked"]);

function spendOf(row: Row): string {
  if (row.started) return shortAge(row.started, now());
  if (row.spend_pct_week > 0) return `${row.spend_pct_week.toFixed(2)}% week`;
  if (row.spend_tokens) return `${row.spend_tokens} tok`;
  return "";
}

function BoardRow(props: { row: Row; context: string }) {
  return (
    <div
      class="flex items-stretch hover:bg-surface-2 data-[cursor]:shadow-[inset_2px_0_0_var(--color-accent)] data-[selected]:bg-accent-soft"
      data-row
    >
      <Show
        when={props.row.selectable}
        fallback={<span class="w-8 shrink-0 border-b border-border-soft" aria-hidden="true" />}
      >
        <label class="flex w-8 shrink-0 cursor-pointer items-center justify-center border-b border-border-soft">
          <input
            type="checkbox"
            data-select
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
            <Show when={props.row.protected?.length}>
              <Badge variant="warning">protected</Badge>
            </Show>
            {props.row.queued ? props.row.label : props.row.detail}
            <Show when={props.row.locked_behind}>
              <b class="text-fg-2">
                {" "}
                Locks {props.row.locked_behind} ticket{props.row.locked_behind === 1 ? "" : "s"}.
              </b>
            </Show>
          </span>
        </span>
        <span class="hidden truncate text-xs text-fg-2 md:block">
          {props.context === "feature" ? props.row.feature : props.row.repo}
        </span>
        <span class="hidden font-mono text-xs md:inline">
          <Show when={props.row.checks_total}>
            {props.row.checks_passed}/{props.row.checks_total}
          </Show>
        </span>
        <span class="hidden font-mono text-xs md:inline">
          <Show when={props.row.pr_number}>#{props.row.pr_number}</Show>
        </span>
        <span class="justify-self-end font-mono text-xs text-fg-2">{spendOf(props.row)}</span>
      </a>
    </div>
  );
}

function BoardSection(props: { section: Section; context: string }) {
  return (
    <section data-section={props.section.key} aria-labelledby={`section-${props.section.key}`}>
      <h2
        id={`section-${props.section.key}`}
        class="flex h-[34px] items-center gap-2 border-b border-border-soft px-2 text-sm font-medium text-fg-2"
      >
        {props.section.title} <span class={sectionCount}>{props.section.rows.length}</span>
        <Show when={selectable.has(props.section.key)}>
          <span class="ml-auto flex gap-2 text-xs font-normal">
            <button type="button" class={button({ small: true })} data-select-all>
              Select all
            </button>
            <button type="button" class={button({ small: true })} data-select-clear>
              Clear
            </button>
          </span>
        </Show>
      </h2>
      <For each={props.section.rows}>{(row) => <BoardRow row={row} context={props.context} />}</For>
    </section>
  );
}

export function BoardSections(props: { board: BoardView }) {
  return (
    <div id="board">
      <For each={props.board.sections} fallback={<EmptyBoard board={props.board} />}>
        {(section) => <BoardSection section={section} context={props.board.context} />}
      </For>
      <div
        id="select-bar"
        role="region"
        aria-label="selection"
        hidden
        class="fixed inset-x-0 bottom-4 z-20 mx-auto flex w-fit max-w-[calc(100%-2rem)] flex-wrap items-center gap-3 rounded-lg border border-accent-line bg-surface px-4 py-2 shadow-lg"
      >
        <span class="text-sm" data-select-summary aria-live="polite" />
        <button type="button" class={button({ small: true })} data-select-reset>
          Clear
        </button>
        <a class={button({ variant: "primary", small: true })} href="/launch" data-select-launch />
      </div>
    </div>
  );
}

function EmptyBoard(props: { board: BoardView }) {
  return (
    <p class="px-2 py-3 text-sm text-muted">
      {!props.board.ticket_count && props.board.repo_scope
        ? "No tickets in this repo yet"
        : "No tickets match this view."}
    </p>
  );
}

export function BoardPage(props: { path: string }) {
  const board = useView<BoardView>(() => props.path, "url");
  return (
    <Errored fallback={<p role="alert">The board failed to load.</p>}>
      <Loading fallback={<Skeleton label="Loading tickets" />}>
        <BoardSections board={board} />
      </Loading>
    </Errored>
  );
}
