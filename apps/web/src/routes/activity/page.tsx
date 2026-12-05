import { Errored, For, Loading, onCleanup, Show } from "solid-js";
import { useLocation, useNavigate } from "@solidjs/router";
import { activitySearch, clockTime } from "../../lib/activity-query.ts";
import { Memory } from "./memory/memory.tsx";
import { InProgress } from "./in-progress.tsx";
import { Alert } from "@cc/ui/alert.tsx";
import { button } from "@cc/ui/button.tsx";
import { barTab, barTabs } from "@cc/ui/tabs.tsx";
import { Badge } from "@cc/ui/badge.tsx";
import { Progress } from "@cc/ui/progress.tsx";
import { SearchInput } from "@cc/ui/search-input.tsx";
import { Select } from "@cc/ui/select.tsx";
import { StatusDot } from "@cc/ui/status-dot.tsx";
import { Collapsible } from "@cc/ui/collapsible.tsx";
import { EmptyState } from "@cc/ui/empty-state.tsx";
import { PageBar } from "@cc/ui/page-header.tsx";
import { Skeleton } from "@cc/ui/skeleton.tsx";
import { useView } from "../../api/views.ts";
import type { ActivityPage as ActivityView, ActivityRow } from "@cc/wire/view.ts";

const ranges = [
  ["", "Any time"],
  ["today", "Today"],
  ["7d", "Last 7 days"],
  ["30d", "Last 30 days"],
] as const;

function Row(props: { row: ActivityRow }) {
  return (
    <Collapsible
      id={`act-${props.row.id}`}
      class="border-b border-border-soft"
      data-row
      summaryClass="grid min-h-[46px] grid-cols-[auto_minmax(0,1fr)_auto] items-center gap-x-3 gap-y-0 px-2 py-1 hover:bg-surface-2 md:grid-cols-[3.5rem_auto_9rem_9rem_minmax(0,1fr)_9rem_5rem_4rem] md:gap-y-1"
      summary={
        <>
          <time class="hidden text-xs text-muted md:block" datetime={props.row.queued}>
            {clockTime(props.row.queued)}
          </time>
          <span class="glyph" data-glyph={props.row.glyph} title={props.row.outcome} />
          <span class="min-w-0 truncate font-medium md:col-auto">
            {props.row.action}
            <Show when={props.row.auto}>
              {" "}
              <Badge variant="flag">auto</Badge>
            </Show>{" "}
            <span class="font-mono text-xs text-muted md:hidden">{props.row.ref}</span>
          </span>
          <span class="hidden truncate font-mono text-xs text-muted md:block">{props.row.ref}</span>
          <span class="col-span-3 col-start-1 row-start-2 min-w-0 truncate text-sm md:col-span-1 md:col-start-auto md:row-start-auto">
            {props.row.title}
            <Show when={props.row.detail}>
              {" "}
              <span class={props.row.outcome === "failed" ? "text-[var(--color-s-failed)]" : "text-muted"}>
                {props.row.detail}
              </span>
            </Show>
          </span>
          <span class="hidden truncate text-xs text-muted md:block">{props.row.feature}</span>
          <span class="col-start-3 row-start-1 text-right text-xs md:col-start-auto md:row-start-auto">
            {props.row.outcome}
          </span>
          <span class="hidden text-right text-xs text-muted md:block">{props.row.duration}</span>
        </>
      }
    >
      <div class="px-2 pb-3 pl-10 text-sm">
        <ol class="m-0 list-none p-0">
          <For each={props.row.trail}>
            {(step) => (
              <li class="flex gap-3">
                <span class="w-12 text-right font-mono text-xs text-muted">{step.offset}</span>
                <span>
                  {step.phase}
                  <Show when={step.outcome}> · {step.outcome}</Show>
                </span>
              </li>
            )}
          </For>
        </ol>
        <Show when={props.row.peak_note}>
          <p class={["mt-1 text-xs", props.row.peak_heavy ? "text-[var(--color-s-failed)]" : "text-muted"]}>
            {props.row.peak_note}
          </p>
        </Show>
        <Show when={props.row.session}>
          <a class="mt-2 inline-block" href={props.row.session}>
            Open session ›
          </a>
        </Show>
      </div>
    </Collapsible>
  );
}

function Pager(props: { page: ActivityView }) {
  return (
    <nav class="mt-3 flex items-center gap-3 text-sm" aria-label="pages">
      <Show
        when={props.page.newer_path}
        fallback={
          <span class={button({ small: true, class: "cursor-not-allowed opacity-50" })} aria-disabled="true">
            ‹ Newer
          </span>
        }
      >
        {(path) => (
          <a class={button({ small: true })} href={path()}>
            ‹ Newer
          </a>
        )}
      </Show>
      <span class="text-muted">
        {props.page.first}–{props.page.last} of {props.page.total} · page {props.page.page} of{" "}
        {props.page.pages}
      </span>
      <Show
        when={props.page.older_path}
        fallback={
          <span class={button({ small: true, class: "cursor-not-allowed opacity-50" })} aria-disabled="true">
            Older ›
          </span>
        }
      >
        {(path) => (
          <a class={button({ small: true })} href={path()}>
            Older ›
          </a>
        )}
      </Show>
    </nav>
  );
}

function Results(props: { page: ActivityView }) {
  return (
    <div id="activity-results">
      <Show when={props.page.days.length === 0}>
        <EmptyState>
          <span role="status">
            {props.page.empty}
            <Show when={props.page.filtered}>
              {" "}
              <a href={props.page.clear_path}>Clear filters</a>
            </Show>
          </span>
        </EmptyState>
      </Show>
      <For each={props.page.days}>
        {(day) => (
          <section id={`day-${day.key}`} aria-labelledby={`day-h-${day.key}`}>
            <h2
              id={`day-h-${day.key}`}
              class="flex h-[34px] items-center gap-3 border-b border-border-soft px-2 text-sm font-medium text-fg-2"
            >
              {day.label}
              <Show when={day.sub}>
                <span class="font-normal text-muted">{day.sub}</span>
              </Show>
              <Progress
                segments={day.tallies
                  .filter((t) => t.count > 0)
                  .map((t) => ({ word: t.glyph, count: t.count }))}
              />
              <span class="ml-auto flex gap-3 text-xs font-normal">
                <For each={day.tallies.filter((t) => t.count > 0)}>
                  {(t) => (
                    <StatusDot word={t.glyph}>
                      {t.count} {t.label}
                    </StatusDot>
                  )}
                </For>
              </span>
            </h2>
            <For each={day.rows}>{(row) => <Row row={row} />}</For>
          </section>
        )}
      </For>
      <Show when={props.page.total > 0}>
        <Pager page={props.page} />
      </Show>
    </div>
  );
}

function Filters(props: { page: ActivityView }) {
  const navigate = useNavigate();
  let timer: ReturnType<typeof setTimeout> | undefined;
  onCleanup(() => clearTimeout(timer));
  const apply = (form: HTMLFormElement) => navigate(activitySearch(new FormData(form)));

  return (
    <form
      id="activity-filters"
      role="search"
      onSubmit={(e) => {
        e.preventDefault();
        apply(e.currentTarget);
      }}
      onChange={(e) => apply(e.currentTarget)}
    >
      <PageBar
        title="Activity"
        sub="What was asked of command centre and how it ended, over the last 30 days."
        tabs={
          <div class={barTabs()} role="radiogroup" aria-label="Outcome">
            <For each={props.page.tabs}>
              {(tab) => (
                <label class={barTab()} aria-current={tab.current ? "page" : undefined}>
                  <input class="sr-only" type="radio" name="outcome" value={tab.value} checked={tab.current} />
                  {tab.label} <span class="font-normal text-meta tabular-nums">{tab.count}</span>
                </label>
              )}
            </For>
          </div>
        }
      />
      <div class="sticky top-[calc(var(--bar-h)+2.25rem)] z-10 flex flex-wrap items-center gap-2 border-b border-border-soft bg-surface py-2">
        <SearchInput
          id="activity-q"
          class="flex-1 px-2"
          name="q"
          value={props.page.params.query}
          placeholder="Search ref, title, feature, detail  /"
          aria-label="Search activity"
          data-key="/"
          onInput={(e) => {
            const form = e.currentTarget.form;
            clearTimeout(timer);
            timer = setTimeout(() => form && apply(form), 250);
          }}
        />
        <Select
          name="verb"
          label="Action"
          value={props.page.params.verb}
          options={[{ value: "", label: "All actions" }, ...props.page.verbs.map((v) => ({ value: v, label: v }))]}
        />
        <Select
          name="project"
          label="Project"
          value={props.page.params.project}
          options={[
            { value: "", label: "All projects" },
            ...props.page.projects.map((p) => ({ value: p, label: p })),
          ]}
        />
        <Select
          name="feature"
          label="Feature"
          value={props.page.params.feature}
          options={[{ value: "", label: "All features" }, ...props.page.features.map((f) => ({ value: f, label: f }))]}
        />
        <Select
          name="range"
          label="Time"
          value={props.page.params.range}
          options={ranges.map(([value, label]) => ({ value, label }))}
        />
      </div>
      <Results page={props.page} />
    </form>
  );
}

export default function Activity() {
  const location = useLocation();
  const view = useView<ActivityView>(() => `/activity${location.search}`, "id");

  return (
    <>
      <Errored fallback={<Alert word="failed">Activity failed to load.</Alert>}>
        <Loading fallback={<Skeleton label="Loading activity" />}>
          <Show when={view.read_error}>
            <Alert word="failed">{view.read_error}</Alert>
          </Show>
          <InProgress items={view.tray.in_progress} />
          <Memory />
          <Filters page={view} />
        </Loading>
      </Errored>
    </>
  );
}
