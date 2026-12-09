import { Errored, For, Loading, onCleanup, Show } from "solid-js";
import { useLocation, useNavigate } from "@solidjs/router";
import { activitySearch, clockTime } from "../../lib/activity-query.ts";
import { Memory } from "./memory/memory.tsx";
import { InProgress } from "./in-progress.tsx";
import { Alert } from "@cc/ui/alert.tsx";
import { button } from "@cc/ui/button.tsx";
import { barTab, barTabs } from "@cc/ui/tabs.tsx";
import { Badge } from "@cc/ui/badge.tsx";
import { Icon } from "@cc/ui/icon.tsx";
import { Progress } from "@cc/ui/progress.tsx";
import { SearchInput } from "@cc/ui/search-input.tsx";
import { SectionHead } from "@cc/ui/section-head.tsx";
import { Select } from "@cc/ui/select.tsx";
import { StatusDot } from "@cc/ui/status-dot.tsx";
import { Collapsible } from "@cc/ui/collapsible.tsx";
import { ToggleGroup } from "@cc/ui/toggle-group.tsx";
import { LaunchConsole } from "../../primitives/launch-console.tsx";
import { PageBar } from "@cc/ui/page-header.tsx";
import { Skeleton } from "@cc/ui/skeleton.tsx";
import { useView } from "../../api/views.ts";
import type { ActivityPage as ActivityView, ActivityRow } from "@cc/wire/view.ts";

function Row(props: { row: ActivityRow }) {
  return (
    <Collapsible
      id={`act-${props.row.id}`}
      class="group border-b border-border-soft last:border-b-0"
      data-row
      summaryClass="grid min-h-[46px] list-none grid-cols-[auto_minmax(0,1fr)_auto] items-center gap-x-3 px-3 py-1.5 hover:bg-surface-2 md:grid-cols-[3.5rem_auto_7rem_minmax(0,1fr)_9rem_5rem_4rem_auto] [&::-webkit-details-marker]:hidden"
      summary={
        <>
          <time class="hidden text-xs text-muted md:block" datetime={props.row.queued}>
            {clockTime(props.row.queued)}
          </time>
          <span class="glyph" data-glyph={props.row.glyph} title={props.row.outcome_label} />
          <span class="hidden min-w-0 truncate font-medium md:block">
            {props.row.action}
            <Show when={props.row.auto}>
              {" "}
              <Badge variant="flag">auto</Badge>
            </Show>
          </span>
          <span class="min-w-0">
            <span class="flex min-w-0 items-baseline gap-2">
              <span class="min-w-0 truncate md:hidden">
                <b class="font-medium">{props.row.action}</b>{" "}
              </span>
              <span class="min-w-0 truncate">{props.row.title}</span>
              <span class="font-mono text-xs text-muted">{props.row.ref}</span>
            </span>
            <span
              class={[
                "block truncate text-sm",
                props.row.outcome === "failed" ? "text-[var(--color-s-failed)]" : "text-muted",
              ]}
            >
              {props.row.detail}
            </span>
          </span>
          <span class="hidden truncate text-xs text-muted md:block">{props.row.feature}</span>
          <span class="text-right text-xs md:text-left">{props.row.outcome_label}</span>
          <span class="hidden text-right text-xs text-muted md:block">{props.row.duration}</span>
          <Icon name="chev" class="hidden text-muted transition-transform group-open:rotate-90 md:block" />
        </>
      }
    >
      <div class="px-3 pb-3 pl-[4.5rem] text-sm">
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
        <p class="m-0 mt-2 flex gap-4">
          <Show when={props.row.session}>
            <a href={props.row.session}>Open session ›</a>
          </Show>
          <Show when={props.row.feature_path}>
            <a href={props.row.feature_path}>Open {props.row.feature} ›</a>
          </Show>
        </p>
      </div>
    </Collapsible>
  );
}

function Older(props: { page: ActivityView }) {
  return (
    <nav class="mt-3 flex items-center gap-3 text-sm text-muted" aria-label="pages">
      <Show when={props.page.newer_path}>
        {(path) => (
          <a class={button({ small: true })} href={path()}>
            ‹ Newer
          </a>
        )}
      </Show>
      <span>{props.page.older_note}</span>
      <Show when={props.page.older_path}>
        {(path) => (
          <a class={button({ small: true })} href={path()}>
            Load older
          </a>
        )}
      </Show>
    </nav>
  );
}

function Results(props: { page: ActivityView }) {
  return (
    <div id="activity-results" class="flex flex-col gap-6" data-part="ac-feed">
      <Show when={props.page.empty}>{(state) => <LaunchConsole state={state()} />}</Show>
      <For each={props.page.days}>
        {(day) => (
          <section id={`day-${day.key}`}>
            <SectionHead
              title={day.label}
              count={day.sub || undefined}
              aside={
                <>
                  <Progress
                    segments={day.tallies
                      .filter((t) => t.count > 0)
                      .map((t) => ({ word: t.glyph, count: t.count }))}
                  />
                  <For each={day.tallies.filter((t) => t.count > 0)}>
                    {(t) => (
                      <StatusDot word={t.glyph}>
                        {t.count} {t.label}
                      </StatusDot>
                    )}
                  </For>
                </>
              }
            />
            <div class="rounded-md border border-border-soft bg-surface">
              <For each={day.rows}>{(row) => <Row row={row} />}</For>
            </div>
          </section>
        )}
      </For>
      <Show when={props.page.total > 0}>
        <Older page={props.page} />
      </Show>
    </div>
  );
}

function Filters(props: { page: ActivityView }) {
  const navigate = useNavigate();
  let timer: ReturnType<typeof setTimeout> | undefined;
  let rangeInput: HTMLInputElement | undefined;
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
        sub={props.page.sub}
        tabs={
          <div class={barTabs({ class: "w-fit" })} role="radiogroup" aria-label="Outcome" data-part="ac-tabs">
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
      <div data-part="ac-page" class="flex flex-col gap-6">
        <InProgress items={props.page.tray.in_progress} progress={props.page.progress} />
        <Memory />
        <div data-part="ac-toolbar" class="flex flex-wrap items-center gap-2">
          <SearchInput
            id="activity-q"
            class="min-w-48 flex-1 px-2"
            name="q"
            value={props.page.params.query}
            placeholder={props.page.search_placeholder}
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
            options={[
              { value: "", label: "All features" },
              ...props.page.features.map((f) => ({ value: f, label: f })),
            ]}
          />
          <input ref={rangeInput} type="hidden" name="range" value={props.page.params.range} />
          <ToggleGroup
            label="Time"
            options={props.page.ranges.map((r) => ({ value: r.value, label: r.label }))}
            value={props.page.params.range}
            onChange={(value) => {
              if (rangeInput?.form) {
                rangeInput.value = value;
                apply(rangeInput.form);
              }
            }}
          />
        </div>
        <Results page={props.page} />
      </div>
    </form>
  );
}

export default function Activity() {
  const location = useLocation();
  const view = useView<ActivityView>(() => `/activity${location.search}`, "id");

  return (
    <section data-route="activity">
      <Errored fallback={<Alert word="failed">Activity failed to load.</Alert>}>
        <Loading fallback={<Skeleton label="Loading activity" />}>
          <Show when={view.read_error}>
            <Alert word="failed">{view.read_error}</Alert>
          </Show>
          <Filters page={view} />
        </Loading>
      </Errored>
    </section>
  );
}
