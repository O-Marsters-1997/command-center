import { For, Show } from "solid-js";
import { button } from "@cc/ui/button.tsx";
import { StatusDot } from "@cc/ui/status-dot.tsx";
import { SectionBlocked, SectionReady, type Row, type Section } from "@cc/wire/view.ts";
import { NodeBody, nodeCard } from "./node-card.tsx";

export const plural = (n: number, word: string) => `${n} ${word}${n === 1 ? "" : "s"}`;

function BoardCard(props: { row: Row }) {
  return (
    <li
      class="relative data-[cursor]:[&>a]:border-fg data-[selected]:[&>a]:border-fg"
      data-row
      data-url={props.row.url}
    >
      <Show when={props.row.selectable}>
        <label class="absolute top-1.5 right-1.5 z-1 grid size-6 cursor-pointer place-items-center max-phone:top-0 max-phone:right-0 max-phone:size-11">
          <input
            type="checkbox"
            class="m-0 size-[15px] cursor-pointer accent-fg"
            data-select
            value={props.row.url}
            data-feature={props.row.feature}
            data-armed={props.row.armed ? "" : undefined}
            aria-label={`select ${props.row.ref}`}
          />
        </label>
      </Show>
      <a
        class={[
          nodeCard(props.row.glyph),
          "relative min-h-[78px] w-full",
          props.row.selectable && "[--node-top-pr:calc(var(--spacing)*6)]",
        ]}
        href={props.row.session_path}
        data-ref={props.row.ref}
      >
        <NodeBody node={props.row} />
      </a>
    </li>
  );
}

export function FeatureBoard(props: { columns: Section[] }) {
  return (
    <section id="board" aria-label="Board" data-component="feature-board">
      <div
        data-part="board"
        class="grid grid-cols-[repeat(5,minmax(184px,1fr))] gap-3 overflow-x-auto max-phone:grid-cols-[minmax(0,1fr)] max-phone:overflow-visible"
      >
        <For each={props.columns} keyed={(column) => column.key}>
          {(column) => (
            <section
              data-section={column().key}
              aria-labelledby={`section-${column().key}`}
              class="flex min-w-0 flex-col gap-2"
            >
              <h2
                id={`section-${column().key}`}
                data-part="bcol-head"
                class="m-0 flex h-7 items-center gap-2 text-ui font-semibold"
              >
                <StatusDot word={column().glyph}>{column().title}</StatusDot>
                <Show when={column().key === SectionReady || column().key === SectionBlocked}>
                  <span class="ml-auto flex gap-0.5 font-normal">
                    <button type="button" class={button({ variant: "ghost", small: true })} data-select-all>
                      Select all
                    </button>
                    <button type="button" class={button({ variant: "ghost", small: true })} data-select-clear>
                      Clear
                    </button>
                  </span>
                </Show>
              </h2>
              <ul class="m-0 flex list-none flex-col gap-2 p-0">
                <For
                  each={column().rows}
                  keyed={(row) => row.url}
                  fallback={
                    <li class="rounded-lg border border-dashed border-border px-3 py-3.5 text-sm text-meta">
                      {column().empty}
                    </li>
                  }
                >
                  {(row) => <BoardCard row={row()} />}
                </For>
              </ul>
            </section>
          )}
        </For>
      </div>
      <div
        id="select-bar"
        role="region"
        aria-label="selection"
        hidden
        class="fixed inset-x-0 bottom-4 z-20 mx-auto flex w-fit max-w-[calc(100%-2rem)] flex-wrap items-center gap-3 rounded-lg border border-accent-line bg-surface px-4 py-2 shadow-overlay"
      >
        <span class="text-sm" data-select-summary aria-live="polite" />
        <button type="button" class={button({ small: true })} data-select-reset>
          Clear
        </button>
        <a class={button({ variant: "primary", small: true })} href="/launch" data-select-launch />
      </div>
    </section>
  );
}
