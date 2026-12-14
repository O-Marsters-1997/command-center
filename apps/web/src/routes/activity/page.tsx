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

const pick =
  "h-7 min-h-0 border-0 bg-raised px-2.5 text-sm font-[510] shadow-[inset_0_0_0_1px_var(--color-border)] hover:shadow-[inset_0_0_0_1px_var(--color-border-strong)] [&_svg]:text-meta";

function Row(props: { row: ActivityRow }) {
  return (
    <Collapsible
      id={`act-${props.row.id}`}
      class="group border-b border-border-soft last:border-b-0"
      data-row
      summaryClass="grid min-h-[52px] list-none grid-cols-[auto_minmax(0,1fr)_auto] items-center gap-x-3 px-3.5 py-2 hover:bg-hover md:grid-cols-[40px_14px_120px_minmax(0,1fr)_160px_72px_56px_14px] [&::-webkit-details-marker]:hidden"
      summary={
        <>
          <time class="hidden text-sm text-meta tabular-nums md:block" datetime={props.row.queued}>
            {clockTime(props.row.queued)}
          </time>
          <span class="glyph" data-glyph={props.row.glyph} title={props.row.outcome_label} />
          <span class="hidden min-w-0 items-center gap-1.5 truncate font-[510] md:flex">
            {props.row.action}
            <Show when={props.row.auto}>
              <Badge variant="flag">auto</Badge>
            </Show>
          </span>
          <span class="flex min-w-0 flex-col gap-0.5">
            <span class="flex min-w-0 items-baseline gap-2 text-fg-2">
              <span class="min-w-0 truncate md:hidden">
                <b class="font-medium">{props.row.action}</b>{" "}
              </span>
              <span class="min-w-0 truncate">{props.row.title}</span>
              <span class="flex-none text-sm tabular-nums text-meta">{props.row.ref}</span>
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
          <span class="hidden truncate text-sm text-meta md:block">{props.row.feature}</span>
          <span class="text-right text-sm text-fg-2 md:text-left">{props.row.outcome_label}</span>
          <span class="hidden text-right text-sm text-meta tabular-nums md:block">{props.row.duration}</span>
          <Icon name="chev" class="hidden size-3 text-meta transition-transform group-open:rotate-90 md:block" />
        </>
      }
    >
      <div class="px-3.5 pt-0.5 pb-3.5 text-sm md:pl-[92px]">
        <ol class="m-0 flex list-none flex-col gap-0.5 p-0 text-fg-2">
          <For each={props.row.trail}>
            {(step) => (
              <li class="grid grid-cols-[64px_1fr] gap-2.5">
                <span class="text-right text-xs leading-[18px] text-meta tabular-nums">{step.offset}</span>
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
    <nav class="flex items-center gap-3 text-sm text-meta" aria-label="pages">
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
                <div class="flex items-center gap-3 text-muted">
                  <For each={day.tallies.filter((t) => t.count > 0)}>
                    {(t) => (
                      <StatusDot word={t.glyph}>
                        {t.count} {t.label}
                      </StatusDot>
                    )}
                  </For>
                </div>
              }
            />
            <div class="overflow-hidden rounded-lg bg-raised shadow-[0_0_0_1px_var(--color-border)]">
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
  let formEl: HTMLFormElement | undefined;
  onCleanup(() => clearTimeout(timer));
  const apply = (form: HTMLFormElement) => navigate(activitySearch(new FormData(form)));

  return (
    <>
      <PageBar
        title="Activity"
        sub={props.page.sub}
        actions={
          <a class={button()} href="/logs">
            <Icon name="log" class="size-3.5" />
            Logs
          </a>
        }
        tabs={
          <div
            class={barTabs({ class: "w-fit" })}
            role="radiogroup"
            aria-label="Outcome"
            data-part="ac-tabs"
            onChange={() => formEl && apply(formEl)}
          >
            <For each={props.page.tabs}>
              {(tab) => (
                <label class={barTab()} aria-current={tab.current ? "page" : undefined}>
                  <input
                    class="sr-only"
                    type="radio"
                    name="outcome"
                    form="activity-filters"
                    value={tab.value}
                    checked={tab.current}
                  />
                  {tab.label} <span class="font-normal text-meta tabular-nums">{tab.count}</span>
                </label>
              )}
            </For>
          </div>
        }
      />
      <form
        ref={formEl}
        id="activity-filters"
        role="search"
        onSubmit={(e) => {
          e.preventDefault();
          apply(e.currentTarget);
        }}
        onChange={(e) => apply(e.currentTarget)}
      >
        <div data-part="ac-page" class="flex flex-col gap-6">
          <InProgress items={props.page.tray.in_progress} progress={props.page.progress} />
          <Memory />
          <div data-part="ac-toolbar" class="flex flex-wrap items-center gap-2">
            <div class="w-80">
              <SearchInput
                id="activity-q"
                shortcut="/"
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
            </div>
            <Select
              name="verb"
              label="Action"
              class={pick}
              value={props.page.params.verb}
              options={[{ value: "", label: "All actions" }, ...props.page.verbs.map((v) => ({ value: v, label: v }))]}
            />
            <Select
              name="project"
              label="Project"
              class={pick}
              value={props.page.params.project}
              options={[
                { value: "", label: "All projects" },
                ...props.page.projects.map((p) => ({ value: p, label: p })),
              ]}
            />
            <Select
              name="feature"
              label="Feature"
              class={pick}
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
    </>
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
