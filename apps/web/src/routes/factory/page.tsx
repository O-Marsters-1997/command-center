import { createSignal, Errored, For, Loading, Show } from "solid-js";
import { useLocation } from "@solidjs/router";
import { shortAge } from "../../primitives/clock.ts";
import { pendingMark } from "../../lib/launch-styles.ts";
import { Avatar } from "@cc/ui/avatar.tsx";
import { Alert } from "@cc/ui/alert.tsx";
import { Button, button as buttonClass } from "@cc/ui/button.tsx";
import { pillTab, pillTabs } from "@cc/ui/tabs.tsx";
import { Badge, badge } from "@cc/ui/badge.tsx";
import { Dialog } from "@cc/ui/dialog.tsx";
import { StatusDot } from "@cc/ui/status-dot.tsx";
import { Icon } from "@cc/ui/icon.tsx";
import { Progress } from "@cc/ui/progress.tsx";
import { useView } from "../../api/views.ts";
import { sectionCount } from "../../lib/page-styles.ts";
import { LaunchConsole } from "../../primitives/launch-console.tsx";
import { PageBar } from "@cc/ui/page-header.tsx";
import { Skeleton } from "@cc/ui/skeleton.tsx";
import { Tooltip } from "@cc/ui/tooltip.tsx";
import { postLaunch, postPause, postVerb } from "../../api/actions.ts";
import { TabLinks } from "@cc/ui/tabs.tsx";
import { QueueTab } from "./queue.tsx";
import { TabPipeline, TabQueue } from "@cc/wire/view.ts";
import type { Age as AgeValue, Card as CardValue, Factory } from "@cc/wire/view.ts";
import type { ProjectMark, ScopeTab } from "@cc/wire/viewkit.ts";

type Ask = { ticket: string; verb: string; text: string };

const items = <T,>(list: T[] | null): T[] => list ?? [];

const tabHref = (search: string, tab: string) => {
  const q = new URLSearchParams(search);
  q.set("tab", tab);
  return `/factory?${q}`;
};

const plural = (n: number, one: string, many: string) => (n === 1 ? one : many);

const cardLine = "m-0 line-clamp-2 text-xs leading-[1.45] text-muted";
const ghostLink = buttonClass({ variant: "ghost", small: true, class: "w-full" });
const scopeTabs = pillTabs({ class: "max-w-full overflow-x-auto [scrollbar-width:none]" });

function Mark(props: { mark: ProjectMark }) {
  return (
    <Show when={props.mark.name}>
      <Avatar initial={props.mark.name.charAt(0).toUpperCase()} />
    </Show>
  );
}

function Age(props: { age: AgeValue }) {
  return (
    <Show when={props.age.stamp}>
      <time datetime={props.age.stamp}>{shortAge(props.age.stamp)}</time>
    </Show>
  );
}

function Tab(props: { tab: ScopeTab }) {
  return (
    <a class={pillTab()} href={props.tab.path} aria-current={props.tab.current ? "page" : undefined}>
      <Mark mark={props.tab.mark} />
      {props.tab.label}
      <Show when={props.tab.count}>
        {" "}
        <span class={sectionCount}>{props.tab.count}</span>
      </Show>
    </a>
  );
}

function Chip(props: { tab: ScopeTab }) {
  return (
    <a
      class={badge({
        variant: "outline",
        class:
          "max-w-64 no-underline transition-[background,border-color] duration-(--motion-fast) ease-out hover:bg-surface-2 hover:no-underline aria-[current=true]:border-accent-line aria-[current=true]:bg-accent-soft aria-[current=true]:text-fg [&_svg]:size-3 [&_svg]:stroke-2",
      })}
      href={props.tab.path}
      aria-current={props.tab.current ? "true" : undefined}
      title={props.tab.current ? "Remove this filter" : undefined}
    >
      <Mark mark={props.tab.mark} />
      <span class="truncate">{props.tab.label}</span>
      <Show when={props.tab.current} fallback={<span class="text-meta">{props.tab.count}</span>}>
        <Icon name="x" />
      </Show>
    </a>
  );
}

function Subline(props: { card: CardValue }) {
  return (
    <Show when={!props.card.alive}>
      <Show when={props.card.flagged}>
        <p class={cardLine}>
          <b class="font-medium text-fg">{props.card.label}.</b> {props.card.detail}
        </p>
      </Show>
      <Show when={!props.card.flagged && items(props.card.after).length > 0}>
        <p class={cardLine}>
          After <span class="font-mono">{items(props.card.after).join(", ")}</span>
        </p>
      </Show>
      <Show when={!props.card.flagged && items(props.card.after).length === 0 && props.card.pr_number > 0}>
        <p class={cardLine}>
          <span class="font-mono">PR #{props.card.pr_number}</span>
          <Show when={props.card.checks_total}>
            {" "}
            · {props.card.checks_passed}/{props.card.checks_total} checks
          </Show>
        </p>
      </Show>
      <Show
        when={
          !props.card.flagged &&
          items(props.card.after).length === 0 &&
          !props.card.pr_number &&
          props.card.detail
        }
      >
        <p class={cardLine}>{props.card.detail}</p>
      </Show>
    </Show>
  );
}

function Card(props: {
  card: CardValue;
  onVerb: (ask: Ask, confirm: boolean) => void;
  onLaunch: (ticket: string) => void;
}) {
  return (
    <article
      class="group/card grid gap-1.5 rounded-lg border border-border-soft bg-surface p-2.5 transition-[border-color] duration-(--motion-fast) ease-out [view-transition-class:factory-card] hover:border-border-strong data-blocked:border-dashed data-blocked:border-border data-blocked:bg-transparent data-[flagged=attention]:border-accent-line data-[flagged=attention]:bg-accent-soft data-[flagged=failed]:border-[color-mix(in_oklab,var(--color-s-failed)_35%,var(--color-surface))] data-[flagged=failed]:bg-s-failed-soft"
      data-flagged={props.card.flagged ? props.card.glyph : undefined}
      data-blocked={props.card.glyph === "blocked" ? "" : undefined}
      data-calm={props.card.flagged || props.card.launchable ? undefined : ""}
    >
      <a class="grid gap-1 text-inherit no-underline" href={props.card.session_path}>
        <span class="flex items-center gap-1.5">
          <StatusDot word={props.card.glyph} pulse={props.card.alive} title={props.card.label} />
          <span class="font-mono text-xs text-meta">{props.card.ref}</span>
          <Show when={props.card.in_stage}>
            {(age) => (
              <Tooltip content="Time in this stage" class="ml-auto font-mono text-xs text-meta">
                <Age age={age()} />
              </Tooltip>
            )}
          </Show>
        </span>
        <b class="line-clamp-2 text-sm leading-[1.35] font-medium">{props.card.title || "Untitled"}</b>
      </a>
      <span class="flex min-w-0 items-center gap-1.5 text-xs text-muted">
        <Mark mark={{ name: props.card.project }} />
        <span class="truncate">
          {props.card.feature_title} ·{props.card.repo}
        </span>
      </span>
      <Show when={props.card.alive && props.card.step}>
        <p class="m-0 flex items-center gap-1.5 overflow-hidden text-xs leading-[1.45] text-muted">
          <Badge variant="outline" size="compact" class="shrink-0">
            {props.card.step}
          </Badge>
          <Show when={props.card.last}>
            <span class="truncate font-mono text-[11px] text-fg-2" title={props.card.last}>
              {props.card.last}
            </span>
          </Show>
        </p>
      </Show>
      <Subline card={props.card} />
      <Show when={props.card.pr_url || props.card.spend_pct_week > 0}>
        <span class="flex items-center gap-2">
          <Show when={props.card.spend_pct_week > 0}>
            <Tooltip content="Share of this week's usage" class="font-mono text-xs text-meta">
              {props.card.spend_pct_week.toFixed(1)}% wk
            </Tooltip>
          </Show>
          <Show when={props.card.pr_url}>
            <a class="ml-auto text-xs text-muted" href={props.card.pr_url} target="_blank" rel="noopener">
              PR #{props.card.pr_number}
            </a>
          </Show>
        </span>
      </Show>
      <Show when={items(props.card.buttons).some((b) => b.available) || props.card.launchable}>
        <div class="flex flex-wrap items-center gap-1.5 fine-desktop:[&_:is(button,a)]:min-h-0 fine-desktop:group-data-calm/card:[&_:is(button,a)]:opacity-0 fine-desktop:group-data-calm/card:[&_:is(button,a)]:transition-opacity fine-desktop:group-data-calm/card:group-hover/card:[&_:is(button,a)]:opacity-100 fine-desktop:group-data-calm/card:group-focus-within/card:[&_:is(button,a)]:opacity-100 [&_:is(button,a)]:min-h-9 [&_form]:contents">
          <For each={items(props.card.buttons).filter((b) => b.available)}>
            {(button) => (
              <form onSubmit={(e) => e.preventDefault()}>
                <Button
                  small
                  disabled={button.pending}
                  onClick={() =>
                    props.onVerb(
                      { ticket: props.card.url, verb: button.verb, text: button.confirm?.body ?? "" },
                      button.confirm !== null,
                    )
                  }
                >
                  {button.label}
                </Button>
                <Show when={button.pending}>
                  <span class={pendingMark} data-glyph="pending">
                    queued
                  </span>
                </Show>
              </form>
            )}
          </For>
          <Show
            when={props.card.selectable}
            fallback={
              <Show when={props.card.launchable}>
                <span class={pendingMark} data-glyph="pending">
                  queued
                </span>
              </Show>
            }
          >
            <Button small variant="primary" onClick={() => props.onLaunch(props.card.url)}>
              {props.card.will_arm ? "Arm" : "Launch"}
            </Button>
          </Show>
        </div>
      </Show>
    </article>
  );
}

export function FactoryPage() {
  const location = useLocation();
  const view = useView<Factory>(() => `/factory${location.search}`, "url");
  const [ask, setAsk] = createSignal<Ask>();
  const [failure, setFailure] = createSignal("");

  const run = async (work: Promise<void>) => {
    try {
      await work;
      setFailure("");
    } catch (e) {
      setFailure(e instanceof Error ? e.message : "Request failed");
    }
  };
  const onVerb = (a: Ask, confirm: boolean) => {
    if (confirm) setAsk(a);
    else void run(postVerb({ ticket: a.ticket, verb: a.verb }));
  };
  const [pausing, setPausing] = createSignal(false, { name: "factory-pausing" });
  const togglePause = async (path: string) => {
    setPausing(true);
    try {
      await postPause(path);
    } finally {
      setPausing(false);
    }
  };
  const onLaunch = (ticket: string) => void run(postLaunch(new URLSearchParams({ ticket })));

  return (
    <section data-route="factory" class="factory">
      <Errored fallback={<Alert word="failed">The factory failed to load.</Alert>}>
        <Loading fallback={<Skeleton label="Loading the factory" />}>
          <PageBar
            title="Factory"
            sub={
              <span class="inline-flex gap-x-4">
                <StatusDot word="running" pulse={view.counts.working > 0}>
                  {view.counts.working} {plural(view.counts.working, "agent", "agents")} working
                </StatusDot>
                <Show when={view.counts.needs_you}>
                  <StatusDot word="failed">
                    {view.counts.needs_you} {plural(view.counts.needs_you, "needs", "need")} you
                  </StatusDot>
                </Show>
                <StatusDot word="attention">{view.counts.reviewing} to review</StatusDot>
                <StatusDot word="done">{view.counts.merged} merged</StatusDot>
              </span>
            }
            actions={
              <Button
                variant={view.pause.action.primary ? "primary" : "default"}
                disabled={pausing()}
                onClick={() => void run(togglePause(view.pause.action.path))}
              >
                {view.pause.action.label}
              </Button>
            }
            tabs={
              <TabLinks
                label="Factory view"
                links={[
                  { href: tabHref(location.search, TabQueue), label: "Queue", current: view.tab === TabQueue },
                  {
                    href: tabHref(location.search, TabPipeline),
                    label: "Pipeline",
                    current: view.tab === TabPipeline,
                  },
                ]}
              />
            }
          />

          <Show when={view.paused}>
            {(pause) => (
              <Alert word="attention" class="mb-4">
                {pause().line}
              </Alert>
            )}
          </Show>

          <Show when={view.empty}>{(state) => <LaunchConsole state={state()} />}</Show>

          <Show when={!view.empty && view.tab === TabQueue}>
            <QueueTab view={view} />
          </Show>

          <Show when={!view.empty && view.tab === TabPipeline}>
            <nav class="mb-4" aria-label="Factory scope">
              <div class="flex flex-wrap items-center justify-between gap-x-4 gap-y-2">
                <div class={scopeTabs} aria-label="Project">
                  <Tab tab={view.scope.all_projects} />
                  <For each={view.scope.projects}>{(tab) => <Tab tab={tab} />}</For>
                </div>
                <div class="flex items-center gap-2">
                  <span class="text-xs font-medium text-muted">Group by</span>
                  <div class={scopeTabs} aria-label="Group by">
                    <For each={view.lane_tabs}>{(tab) => <Tab tab={tab} />}</For>
                  </div>
                </div>
              </div>
              <Show when={items(view.scope.features).length > 1 || items(view.scope.repos).length > 1}>
                <div class="mt-3 flex flex-wrap items-center gap-1.5">
                  <Show when={items(view.scope.features).length > 1}>
                    <span class="mr-1 text-xs font-medium text-muted">Feature</span>
                    <For each={view.scope.features}>{(tab) => <Chip tab={tab} />}</For>
                  </Show>
                  <Show when={items(view.scope.repos).length > 1}>
                    <span class="mx-1 ml-3 text-xs font-medium text-muted">Repo</span>
                    <For each={view.scope.repos}>{(tab) => <Chip tab={tab} />}</For>
                  </Show>
                  <Show when={view.scope.clear}>
                    <a
                      class={buttonClass({ variant: "ghost", small: true, class: "ml-1" })}
                      href={view.scope.clear}
                    >
                      Clear
                    </a>
                  </Show>
                </div>
              </Show>
            </nav>

            <Show when={failure()}>
              <Alert word="failed">{failure()}</Alert>
            </Show>

            <Show when={view.expand_all}>
              <p class="mb-2 flex items-center justify-end gap-1">
                <a class={buttonClass({ variant: "ghost", small: true })} href={view.expand_all}>
                  Expand all
                </a>
                <a class={buttonClass({ variant: "ghost", small: true })} href={view.collapse_all}>
                  Collapse all
                </a>
              </p>
            </Show>
            <For each={view.lanes}>
              {(lane) => (
                <div class="[&+&]:mt-3">
                  <Show when={lane.key}>
                    <a
                      class="mb-2 flex min-h-9 flex-wrap items-center gap-x-2 gap-y-1 rounded-lg px-2 py-1 text-sm text-fg-2 no-underline hover:bg-surface-2 hover:no-underline [&_svg]:size-3.5 [&_svg]:stroke-2 [&_svg]:transition-transform [&_svg]:duration-(--motion-fast) [&_svg]:ease-out aria-expanded:[&_svg]:rotate-90"
                      href={lane.toggle}
                      aria-expanded={lane.open ? "true" : "false"}
                    >
                      <Icon name="chev" />
                      <Mark mark={lane.mark} />
                      <b class="truncate font-medium text-fg">{lane.name}</b>
                      <span class={sectionCount}>{lane.count}</span>
                      <Show when={lane.working}>
                        <StatusDot word="running" pulse>
                          {lane.working} working
                        </StatusDot>
                      </Show>
                      <Show when={lane.needs_you}>
                        <StatusDot word="failed">
                          {lane.needs_you} {plural(lane.needs_you, "needs", "need")} you
                        </StatusDot>
                      </Show>
                      <span class="ml-auto">
                        <Progress
                          segments={items(lane.segments).map((s) => ({
                            word: s.glyph,
                            count: s.count,
                            title: s.title,
                          }))}
                        />
                      </span>
                    </a>
                  </Show>
                  <Show when={lane.open}>
                    <div class="grid grid-cols-[minmax(0,1fr)] gap-2 min-[761px]:auto-cols-[minmax(172px,1fr)] min-[761px]:grid-flow-col min-[761px]:grid-cols-none min-[761px]:items-start min-[761px]:overflow-x-auto min-[761px]:pb-2 min-[761px]:[scrollbar-color:var(--color-border-strong)_transparent] min-[761px]:[scrollbar-width:thin]">
                      <For each={lane.columns}>
                        {(col) => (
                          <section
                            class="group/col flex min-w-0 flex-col gap-2 rounded-lg bg-canvas p-1.5"
                            data-stage={col.stage}
                            data-pressure={col.pressure ? "" : undefined}
                            aria-label={`${col.title}, ${col.total}`}
                          >
                            <h3 class="flex h-[30px] items-center gap-2 px-1 text-sm font-medium text-fg-2 group-data-pressure/col:rounded-sm group-data-pressure/col:bg-accent-soft group-data-pressure/col:text-accent">
                              <StatusDot word={col.glyph} />
                              {col.title} <span class={sectionCount}>{col.total}</span>
                              <Show when={col.oldest}>
                                {(age) => (
                                  <Tooltip
                                    content="Longest time in Review me"
                                    class="ml-auto font-mono text-xs font-normal text-meta"
                                  >
                                    oldest <Age age={age()} />
                                  </Tooltip>
                                )}
                              </Show>
                            </h3>
                            <For
                              each={col.cards}
                              fallback={
                                <p class="m-0 rounded-lg border border-dashed border-border-soft px-2 py-3 text-center text-xs text-meta">
                                  {col.empty}
                                </p>
                              }
                            >
                              {(card) => <Card card={card} onVerb={onVerb} onLaunch={onLaunch} />}
                            </For>
                            <Show when={col.more}>
                              <a class={ghostLink} href={col.more}>
                                Show {col.hidden} more
                              </a>
                            </Show>
                            <Show when={col.fewer}>
                              <a class={ghostLink} href={col.fewer}>
                                Show fewer
                              </a>
                            </Show>
                            <Show when={col.see_all}>
                              <a class={ghostLink} href={col.see_all}>
                                See all {col.total} merged
                              </a>
                            </Show>
                          </section>
                        )}
                      </For>
                    </div>
                  </Show>
                </div>
              )}
            </For>
          </Show>
        </Loading>
      </Errored>
      <Dialog
        open={ask() !== undefined}
        title={`Confirm ${ask()?.verb ?? ""}`}
        onClose={() => setAsk(undefined)}
      >
        <p>{ask()?.text}</p>
        <Button
          variant="danger"
          onClick={() => {
            const a = ask();
            setAsk(undefined);
            if (a) void run(postVerb({ ticket: a.ticket, verb: a.verb }));
          }}
        >
          Confirm
        </Button>
        <Button variant="ghost" onClick={() => setAsk(undefined)}>
          Cancel
        </Button>
      </Dialog>
    </section>
  );
}
