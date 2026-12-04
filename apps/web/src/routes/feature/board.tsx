import { For, Show } from "solid-js";
import { shortAge } from "../../primitives/clock.ts";
import { button } from "@cc/ui/button.tsx";
import { Badge } from "@cc/ui/badge.tsx";
import { sectionCount } from "../../lib/page-styles.ts";
import { StatusDot } from "@cc/ui/status-dot.tsx";
import { SectionBlocked, SectionReady, type Row, type Section } from "@cc/wire/view.ts";

function trailing(row: Row): string {
  if (row.started) return shortAge(row.started);
  if (row.spend_pct_week > 0) return `${row.spend_pct_week.toFixed(2)}% week`;
  if (row.spend_tokens) return `${row.spend_tokens} tok`;
  return "";
}

export const plural =(n: number, word: string) => `${n} ${word}${n === 1 ? "" : "s"}`;

function BoardRow(props: { row: Row }) {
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
            <Show when={props.row.protected.length > 0}>
              <Badge variant="warning">protected</Badge>{" "}
            </Show>
            {props.row.queued ? props.row.label : props.row.detail}
            <Show when={props.row.locked_behind > 0}>
              {" "}
              <b class="text-fg-2">Locks {plural(props.row.locked_behind, "ticket")}.</b>
            </Show>
          </span>
        </span>
        <span class="hidden truncate text-xs text-fg-2 md:block">{props.row.repo}</span>
        <span class="hidden font-mono text-xs md:inline">
          <Show when={props.row.checks_total > 0}>
            {props.row.checks_passed}/{props.row.checks_total}
          </Show>
        </span>
        <span class="hidden font-mono text-xs md:inline">
          <Show when={props.row.pr_number > 0}>#{props.row.pr_number}</Show>
        </span>
        <span class="justify-self-end font-mono text-xs text-fg-2">{trailing(props.row)}</span>
      </a>
    </div>
  );
}

export function FeatureBoard(props: { sections: Section[] }) {
  return (
    <div id="board">
      <For
        each={props.sections}
        keyed={(section) => section.key}
        fallback={<p class="px-2 py-3 text-sm text-muted">No tickets match this view.</p>}
      >
        {(section) => (
          <section data-section={section().key} aria-labelledby={`section-${section().key}`}>
            <h2
              id={`section-${section().key}`}
              class="flex h-[34px] items-center gap-2 border-b border-border-soft px-2 text-sm font-medium text-fg-2"
            >
              {section().title} <span class={sectionCount}>{section().rows.length}</span>
              <Show when={section().key === SectionReady || section().key === SectionBlocked}>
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
            <For each={section().rows} keyed={(row) => row.url}>
              {(row) => <BoardRow row={row()} />}
            </For>
          </section>
        )}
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
