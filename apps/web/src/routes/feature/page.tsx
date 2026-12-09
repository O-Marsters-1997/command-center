import { Errored, For, Loading, Match, Show, Switch } from "solid-js";
import { useNavigate, useParams } from "@solidjs/router";
import { DropdownMenu } from "@cc/ui/dropdown-menu.tsx";
import { shortAge } from "../../primitives/clock.ts";
import { Alert } from "@cc/ui/alert.tsx";
import { button } from "@cc/ui/button.tsx";
import { Icon } from "@cc/ui/icon.tsx";
import { Kbd } from "@cc/ui/kbd.tsx";
import { barTab, barTabs } from "@cc/ui/tabs.tsx";
import { PageBar } from "@cc/ui/page-header.tsx";
import { Progress } from "@cc/ui/progress.tsx";
import { SectionHead } from "@cc/ui/section-head.tsx";
import { StatusDot } from "@cc/ui/status-dot.tsx";
import { useView } from "../../api/views.ts";
import type { Board } from "@cc/wire/view.ts";
import { FeatureBoard, plural } from "./board.tsx";
import { FeatureGraph } from "./graph.tsx";

function ago(stamp: string): string {
  const age = shortAge(stamp);
  return age === "now" ? age : `${age} ago`;
}

function FeatureStrip(props: { board: Board }) {
  const spent = () => props.board.facts.find((fact) => fact.label === "Spent")?.value;
  return (
    <div data-part="fh-strip" class="flex flex-wrap items-center gap-x-5 gap-y-2 text-sm">
      <span class="hidden basis-full flex-col gap-1.5 text-fg-2 max-phone:flex">
        <span>{props.board.sub}</span>
        <Progress class="w-full" percent={props.board.pct} label={`${props.board.pct}% merged`} />
      </span>
      <span data-part="fh-sum" class="flex flex-wrap gap-x-4 gap-y-1">
        <For each={props.board.columns.filter((c) => c.rows.length > 0)} keyed={(column) => column.key}>
          {(column) => (
            <StatusDot word={column().glyph}>
              {column().rows.length} {column().stat}
            </StatusDot>
          )}
        </For>
      </span>
      <span data-part="fh-facts" class="ml-auto text-meta max-phone:ml-0">
        <Show when={props.board.launched}>
          {(launched) => (
            <>
              Launched <time datetime={launched().stamp}>{ago(launched().stamp)}</time> ·{" "}
            </>
          )}
        </Show>
        {plural(props.board.ticket_count, "ticket")} in {plural(props.board.wave_count, "wave")}
        <Show when={spent()}>{(value) => <> · {value()} spent</>}</Show>
      </span>
    </div>
  );
}

function Recent(props: { events: Board["recent"] }) {
  return (
    <section aria-labelledby="h-recent">
      <SectionHead
        title={<span id="h-recent">Recent</span>}
        aside={
          <a class="inline-flex items-center gap-1" href="/activity">
            Activity ›
          </a>
        }
      />
      <ul class="m-0 list-none p-0 text-fg" data-recent>
        <For
          each={props.events}
          keyed={(event) => `${event.at.stamp} ${event.text}`}
          fallback={<li class="text-muted">Nothing yet.</li>}
        >
          {(event) => (
            <li class="grid text-fg-2 grid-cols-[14px_minmax(0,1fr)_auto] items-center gap-2 border-t border-border-soft py-1.5 first:border-t-0">
              <StatusDot word={event().glyph} />
              <span class="truncate">{event().text}</span>
              <span class="text-sm text-meta">{ago(event().at.stamp)}</span>
            </li>
          )}
        </For>
      </ul>
    </section>
  );
}

function FeatureWaves(props: { board: Board }) {
  return (
    <div class="grid gap-5" data-waves>
      <For
        each={props.board.waves}
        keyed={(wave) => wave.name}
        fallback={<p class="text-sm text-muted">No waves yet.</p>}
      >
        {(wave) => (
          <section class="grid gap-1" aria-label={wave().name}>
            <h2 class="flex flex-wrap items-center gap-x-3 text-sm">
              <StatusDot word={wave().glyph}>
                <b class="font-medium">{wave().name}</b> {wave().word}
              </StatusDot>
              <span class="text-xs font-normal text-muted">{wave().line}</span>
              <Show when={wave().note}>
                <span class="text-xs font-normal text-muted">{wave().note}</span>
              </Show>
            </h2>
            <ul class="m-0 grid list-none p-0">
              <For each={wave().tickets} keyed={(row) => row.url}>
                {(row) => (
                  <li>
                    <a
                      class="flex min-h-[38px] items-center gap-3 border-b border-border-soft px-2 text-sm text-inherit no-underline hover:bg-surface-2"
                      href={row().session_path}
                    >
                      <StatusDot word={row().glyph} pulse={row().alive} title={row().label} />
                      <span class="font-mono text-xs text-meta">{row().ref}</span>
                      <span class="min-w-0 flex-1 truncate">{row().title || "untitled"}</span>
                      <span class="truncate text-xs text-muted">{row().label}</span>
                    </a>
                  </li>
                )}
              </For>
            </ul>
          </section>
        )}
      </For>
    </div>
  );
}

const views = [
  { mode: "graph", label: "Graph", path: "" },
  { mode: "board", label: "Board", path: "/board" },
  { mode: "waves", label: "Waves", path: "/waves" },
] as const;

type Mode = (typeof views)[number]["mode"];

function nextView(mode: Mode): Mode {
  return views[(views.findIndex((v) => v.mode === mode) + 1) % views.length]?.mode ?? "graph";
}

export function FeaturePage(props: { mode: Mode }) {
  const params = useParams<{ feature: string }>();
  const navigate = useNavigate();
  const feature = () => encodeURIComponent(params.feature ?? "");
  const board = useView<Board>(() => `/f/${feature()}`, "url");

  return (
    <section data-route="feature">
      <Errored fallback={(err) => <Alert word="failed">Feature failed to load: {String(err())}</Alert>}>
        <Loading fallback={<Alert word="pending">Loading feature</Alert>}>
          <PageBar
            title={
              <DropdownMenu
                label={board.feature_scope}
                chevron
                triggerClass="m-0 inline-flex cursor-pointer items-center border-0 bg-transparent p-0 font-[inherit] text-[length:inherit] tracking-[inherit] text-fg"
                items={board.features.map((f) => ({
                  label: f.name,
                  hint: f.line,
                  onSelect: () => navigate(f.path),
                }))}
              />
            }
            crumb={
              <Show when={board.project_scope}>
                <a href={`/tickets?project=${encodeURIComponent(board.project_scope)}`}>
                  {board.project_scope}
                </a>{" "}
                ›
              </Show>
            }
            sub={board.sub}
            actions={
              <>
                <Show when={board.wave_line}>
                  <span class="text-sm whitespace-nowrap text-meta max-phone:hidden">{board.wave_line}</span>
                </Show>
                <Progress class="max-phone:hidden" percent={board.pct} label={`${board.pct}% merged`} />
                <a
                  class={button({ variant: "primary" })}
                  data-component="button"
                  data-variant="primary"
                  href={`/f/${feature()}/launch`}
                  data-key="c"
                >
                  <Icon name="launch" class="size-3.5" />
                  <span class="max-phone:sr-only">
                    Launch
                    {board.launch_count > 0 ? ` · ${board.launch_count}` : ""}
                  </span>
                  <Kbd class="max-phone:hidden" aria-hidden="true">
                    C
                  </Kbd>
                </a>
              </>
            }
            tabs={
              <>
                <nav data-component="tab-links" class={barTabs()} aria-label="feature views">
                  <For each={views}>
                    {(view) => (
                      <a
                        class={barTab({ class: "max-phone:min-h-0" })}
                        href={`/f/${feature()}${view.path}`}
                        data-key={nextView(props.mode) === view.mode ? "v" : undefined}
                        aria-current={props.mode === view.mode ? "page" : undefined}
                      >
                        <Icon name={view.mode} class="size-3.5" />
                        {view.label}
                      </a>
                    )}
                  </For>
                </nav>
                <span data-part="keys" class="ml-auto flex items-center gap-1.5 text-sm text-meta max-phone:hidden">
                  <Kbd>V</Kbd>
                  <span class="mr-2">graph or board</span>
                  <Kbd>J</Kbd>
                  <Kbd>K</Kbd>
                  <span class="mr-2">move</span>
                  <Kbd>↵</Kbd>
                  <span>open</span>
                </span>
              </>
            }
          />
          <div class="grid gap-6">
            <FeatureStrip board={board} />
            <Switch>
              <Match when={props.mode === "graph"}>
                <FeatureGraph groups={board.groups} waves={board.waves} />
              </Match>
              <Match when={props.mode === "waves"}>
                <FeatureWaves board={board} />
              </Match>
              <Match when={props.mode === "board"}>
                <FeatureBoard columns={board.columns} />
              </Match>
            </Switch>
            <Recent events={board.recent} />
          </div>
        </Loading>
      </Errored>
    </section>
  );
}
