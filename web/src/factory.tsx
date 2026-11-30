import { createSignal, Errored, For, Loading, Show } from "solid-js";
import { useLocation } from "@solidjs/router";
import { shortAge } from "./clock.ts";
import { Avatar } from "./ui/avatar.tsx";
import { Banner } from "./ui/banner.tsx";
import { Button } from "./ui/button.tsx";
import { Dialog } from "./ui/dialog.tsx";
import { Glyph } from "./ui/glyph.tsx";
import { Icon } from "./ui/icon.tsx";
import { Segbar } from "./ui/segbar.tsx";
import { useView } from "./view.ts";
import { postLaunch, postVerb } from "./verbs.ts";
import type { Age as AgeValue, Card as CardValue, Factory, ProjectMark, ScopeTab } from "./wire/view.ts";

type Ask = { ticket: string; verb: string; text: string };

const items = <T,>(list: T[] | null): T[] => list ?? [];

const plural = (n: number, one: string, many: string) => (n === 1 ? one : many);

function Mark(props: { mark: ProjectMark }) {
  return (
    <Show when={props.mark.name}>
      <Avatar initial={props.mark.name.charAt(0).toUpperCase()} hue={props.mark.hue as 1 | 2 | 3} />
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
    <a class="pill-tab" href={props.tab.path} aria-current={props.tab.current ? "page" : undefined}>
      <Mark mark={props.tab.mark} />
      {props.tab.label}
      <Show when={props.tab.count}>
        {" "}
        <span class="section-count">{props.tab.count}</span>
      </Show>
    </a>
  );
}

function Chip(props: { tab: ScopeTab }) {
  return (
    <a
      class="chip factory-chip"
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
        <p class="factory-card-line">
          <b class="font-medium text-fg">{props.card.label}.</b> {props.card.detail}
        </p>
      </Show>
      <Show when={!props.card.flagged && items(props.card.after).length > 0}>
        <p class="factory-card-line">
          After <span class="font-mono">{items(props.card.after).join(", ")}</span>
        </p>
      </Show>
      <Show when={!props.card.flagged && items(props.card.after).length === 0 && props.card.pr_number > 0}>
        <p class="factory-card-line">
          <span class="font-mono">PR #{props.card.pr_number}</span>
          <Show when={props.card.checks_total}>
            {" "}
            · {props.card.checks_passed}/{props.card.checks_total} checks
          </Show>
        </p>
      </Show>
      <Show when={!props.card.flagged && items(props.card.after).length === 0 && !props.card.pr_number && props.card.detail}>
        <p class="factory-card-line">{props.card.detail}</p>
      </Show>
    </Show>
  );
}

function Card(props: {
  card: CardValue;
  onVerb: (ask: Ask, confirm: boolean) => void;
  onLaunch: (ticket: string) => void;
}) {
  const selectable = () => props.card.launchable && !items(props.card.pending_verbs).includes("launch");
  return (
    <article
      class="factory-card"
      data-flagged={props.card.flagged ? props.card.glyph : undefined}
      data-blocked={props.card.glyph === "blocked" ? "" : undefined}
      data-calm={props.card.flagged || props.card.launchable ? undefined : ""}
    >
      <a class="grid gap-1 text-inherit no-underline" href={props.card.session_path}>
        <span class="flex items-center gap-1.5">
          <Glyph word={props.card.glyph} pulse={props.card.alive} />
          <span class="font-mono text-xs text-meta">{props.card.ref}</span>
          <Show when={props.card.in_stage}>
            {(age) => (
              <span class="ml-auto font-mono text-xs text-meta" title="Time in this stage">
                <Age age={age()} />
              </span>
            )}
          </Show>
        </span>
        <b class="factory-card-title">{props.card.title || "Untitled"}</b>
      </a>
      <span class="flex min-w-0 items-center gap-1.5 text-xs text-muted">
        <Mark mark={{ name: props.card.project, hue: props.card.project_hue }} />
        <span class="truncate">
          {props.card.feature.replace(/^project:/, "") || props.card.repo} · {props.card.repo}
        </span>
      </span>
      <Show when={props.card.alive && props.card.step}>
        <p class="factory-card-line flex items-center gap-1.5">
          <span class="chip h-[18px] shrink-0 px-1.5 font-mono text-[11px]">{props.card.step}</span>
          <Show when={props.card.last}>
            <span class="factory-live truncate" title={props.card.last}>
              {props.card.last}
            </span>
          </Show>
        </p>
      </Show>
      <Subline card={props.card} />
      <Show when={props.card.pr_url || props.card.spend_pct_week > 0}>
        <span class="flex items-center gap-2">
          <Show when={props.card.spend_pct_week > 0}>
            <span class="font-mono text-xs text-meta" title="Share of this week's usage">
              {props.card.spend_pct_week.toFixed(1)}% wk
            </span>
          </Show>
          <Show when={props.card.pr_url}>
            <a class="ml-auto text-xs text-muted" href={props.card.pr_url} target="_blank" rel="noopener">
              PR #{props.card.pr_number}
            </a>
          </Show>
        </span>
      </Show>
      <Show when={items(props.card.buttons).length > 0 || props.card.launchable}>
        <div class="factory-card-verbs">
          <For each={props.card.buttons}>
            {(button) => (
              <form onSubmit={(e) => e.preventDefault()}>
                <Button
                  small
                  disabled={button.pending}
                  onClick={() =>
                    props.onVerb(
                      { ticket: props.card.url, verb: button.verb, text: button.confirm },
                      button.confirm !== "",
                    )
                  }
                >
                  {button.label}
                </Button>
                <Show when={button.pending}>
                  <span class="pending-mark" data-glyph="pending">
                    queued
                  </span>
                </Show>
              </form>
            )}
          </For>
          <Show
            when={selectable()}
            fallback={
              <Show when={props.card.launchable}>
                <span class="pending-mark" data-glyph="pending">
                  queued
                </span>
              </Show>
            }
          >
            <Button small variant="primary" onClick={() => props.onLaunch(props.card.url)}>
              {props.card.glyph === "blocked" ? "Arm" : "Launch"}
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
  const onLaunch = (ticket: string) => void run(postLaunch(ticket));

  return (
    <section data-route="factory" class="factory">
      <Errored fallback={<Banner word="failed">The factory failed to load.</Banner>}>
        <Loading fallback={<p>Loading the factory…</p>}>
          <header class="mb-5">
            <h1>Factory</h1>
            <p class="page-purpose flex flex-wrap gap-x-4 gap-y-1">
              <Glyph word="running" pulse={view.counts.working > 0}>
                {view.counts.working} {plural(view.counts.working, "agent", "agents")} working
              </Glyph>
              <Show when={view.counts.needs_you}>
                <Glyph word="failed">
                  {view.counts.needs_you} {plural(view.counts.needs_you, "needs", "need")} you
                </Glyph>
              </Show>
              <Glyph word="attention">{view.counts.reviewing} to review</Glyph>
              <Glyph word="done">{view.counts.merged} merged</Glyph>
            </p>
          </header>

          <nav class="mb-4" aria-label="Factory scope">
            <div class="flex flex-wrap items-center justify-between gap-x-4 gap-y-2">
              <div class="pill-tabs factory-tabs" aria-label="Project">
                <Tab tab={view.scope.all_projects} />
                <For each={view.scope.projects}>{(tab) => <Tab tab={tab} />}</For>
              </div>
              <div class="flex items-center gap-2">
                <span class="text-xs font-medium text-muted">Group by</span>
                <div class="pill-tabs factory-tabs" aria-label="Group by">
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
                  <a class="btn btn-sm btn-ghost ml-1" href={view.scope.clear}>
                    Clear
                  </a>
                </Show>
              </div>
            </Show>
          </nav>

          <Show when={failure()}>
            <Banner word="failed">{failure()}</Banner>
          </Show>

          <Show when={view.expand_all}>
            <p class="mb-2 flex items-center justify-end gap-1">
              <a class="btn btn-sm btn-ghost" href={view.expand_all}>
                Expand all
              </a>
              <a class="btn btn-sm btn-ghost" href={view.collapse_all}>
                Collapse all
              </a>
            </p>
          </Show>
          <For each={view.lanes}>
            {(lane) => (
              <div class="factory-lane">
                <Show when={lane.key}>
                  <a class="factory-lane-head" href={lane.toggle} aria-expanded={lane.open ? "true" : "false"}>
                    <Icon name="chev" />
                    <Mark mark={lane.mark} />
                    <b class="truncate font-medium text-fg">{lane.name}</b>
                    <span class="section-count">{lane.count}</span>
                    <Show when={lane.working}>
                      <Glyph word="running" pulse>
                        {lane.working} working
                      </Glyph>
                    </Show>
                    <Show when={lane.needs_you}>
                      <Glyph word="failed">
                        {lane.needs_you} {plural(lane.needs_you, "needs", "need")} you
                      </Glyph>
                    </Show>
                    <span class="ml-auto">
                      <Segbar segments={items(lane.segments).map((s) => ({ word: s.glyph, count: s.count, title: s.title }))} />
                    </span>
                  </a>
                </Show>
                <Show when={lane.open}>
                  <div class="factory-floor">
                    <For each={lane.columns}>
                      {(col) => (
                        <section
                          class="factory-col"
                          data-stage={col.stage}
                          data-pressure={col.pressure ? "" : undefined}
                          aria-label={`${col.title}, ${col.total}`}
                        >
                          <h3 class="factory-col-head flex h-[30px] items-center gap-2 px-1 text-sm font-medium text-fg-2">
                            <Glyph word={col.glyph} />
                            {col.title} <span class="section-count">{col.total}</span>
                            <Show when={col.oldest}>
                              {(age) => (
                                <span
                                  class="ml-auto font-mono text-xs font-normal text-meta"
                                  title="Longest time in Review me"
                                >
                                  oldest <Age age={age()} />
                                </span>
                              )}
                            </Show>
                          </h3>
                          <For each={col.cards} fallback={<p class="factory-empty">{col.empty}</p>}>
                            {(card) => <Card card={card} onVerb={onVerb} onLaunch={onLaunch} />}
                          </For>
                          <Show when={col.more}>
                            <a class="btn btn-sm btn-ghost w-full" href={col.more}>
                              Show {col.hidden} more
                            </a>
                          </Show>
                          <Show when={col.fewer}>
                            <a class="btn btn-sm btn-ghost w-full" href={col.fewer}>
                              Show fewer
                            </a>
                          </Show>
                          <Show when={col.see_all}>
                            <a class="btn btn-sm btn-ghost w-full" href={col.see_all}>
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
        </Loading>
      </Errored>
      <Dialog open={ask() !== undefined} title={`Confirm ${ask()?.verb ?? ""}`} onClose={() => setAsk(undefined)}>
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
