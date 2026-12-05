import { Errored, For, Loading, Match, Show, Switch } from "solid-js";
import { useNavigate, useParams } from "@solidjs/router";
import { DropdownMenu } from "@cc/ui/dropdown-menu.tsx";
import { Icon } from "@cc/ui/icon.tsx";
import { shortAge } from "../../primitives/clock.ts";
import { Alert } from "@cc/ui/alert.tsx";
import { button } from "@cc/ui/button.tsx";
import { Kbd } from "@cc/ui/kbd.tsx";
import { barTab, barTabs } from "@cc/ui/tabs.tsx";
import { PageBar } from "@cc/ui/page-header.tsx";
import { Progress } from "@cc/ui/progress.tsx";
import { StatusDot } from "@cc/ui/status-dot.tsx";
import { Rightbar } from "../../components/layout/rightbar.tsx";
import { TrayPanel } from "../../components/layout/tray-panel.tsx";
import { useView } from "../../api/views.ts";
import { postUndo } from "../../api/actions.ts";
import type { Board, TrayItem } from "@cc/wire/view.ts";
import { FeatureBoard, plural } from "./board.tsx";
import { FeatureGraph } from "./graph.tsx";
import { hasRightbar, rbMain, stackTitle } from "../../lib/page-styles.ts";
import { DescriptionList } from "@cc/ui/description-list.tsx";

const undo = (item: TrayItem) =>
  postUndo({
    ticket: item.ticket,
    verb: item.verb,
    intent: String(item.id),
    from: "tray",
  });

function ago(stamp: string): string {
  const age = shortAge(stamp);
  return age === "now" ? age : `${age} ago`;
}

function FeatureSub(props: { board: Board }) {
  return (
    <>
      <Show when={props.board.launched}>
        {(launched) => (
          <>
            launched{" "}
            <time datetime={launched().stamp}>{ago(launched().stamp)}</time>{" "}
            ·{" "}
          </>
        )}
      </Show>
      {props.board.sub} · {plural(props.board.ticket_count, "ticket")} in{" "}
      {plural(props.board.wave_count, "wave")} · <Kbd>V</Kbd> switches view
    </>
  );
}

function FeatureHead(props: { board: Board }) {
  return (
    <header class="mb-[22px] max-w-[1100px]">
      <div class="flex flex-wrap items-center gap-x-4 gap-y-2 text-xs text-fg-2">
        <Progress
          segments={props.board.sections.map((s) => ({
            word: s.glyph,
            count: s.rows.length,
          }))}
        />
        <For each={props.board.sections} keyed={(section) => section.key}>
          {(section) => (
            <StatusDot word={section().glyph}>
              {section().rows.length} {section().stat}
            </StatusDot>
          )}
        </For>
      </div>
    </header>
  );
}

function Recent(props: { events: Board["recent"] }) {
  return (
    <section class="mt-6 max-w-[1100px]" aria-labelledby="h-recent" data-recent>
      <div class="mb-1 flex items-baseline justify-between">
        <h2 id="h-recent" class="m-0 text-sm font-medium">
          Recent
        </h2>
        <a class="text-xs" href="/activity">
          Activity
        </a>
      </div>
      <ul class="m-0 grid list-none p-0 text-sm text-fg-2">
        <For
          each={props.events}
          keyed={(event) => `${event.at.stamp} ${event.text}`}
          fallback={<li class="text-muted">Nothing yet.</li>}
        >
          {(event) => (
            <li class="grid grid-cols-[14px_minmax(0,1fr)_auto] items-center gap-2 border-t border-border-soft py-1.5 first:border-t-0">
              <StatusDot word={event().glyph} />
              <span class="truncate">{event().text}</span>
              <span class="text-xs text-meta">{ago(event().at.stamp)}</span>
            </li>
          )}
        </For>
      </ul>
    </section>
  );
}

function WaveSummaries(props: { board: Board }) {
  return (
    <ol
      class="mb-4 flex max-w-[1100px] flex-col gap-1 text-xs text-fg-2"
      aria-label="waves"
    >
      <For each={props.board.waves} keyed={(wave) => wave.name}>
        {(wave) => (
          <li class="flex flex-wrap items-center gap-x-3">
            <StatusDot word={wave().glyph}>
              <b class="font-medium">{wave().name}</b> {wave().word}
            </StatusDot>
            <span class="text-muted">{wave().line}</span>
            <Show when={wave().note}>
              <span class="text-muted">{wave().note}</span>
            </Show>
          </li>
        )}
      </For>
    </ol>
  );
}

function FeatureWaves(props: { board: Board }) {
  return (
    <div class="grid max-w-[1100px] gap-5" data-waves>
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
                <span class="text-xs font-normal text-muted">
                  {wave().note}
                </span>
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
                      <StatusDot
                        word={row().glyph}
                        pulse={row().alive}
                        title={row().label}
                      />
                      <span class="font-mono text-xs text-meta">
                        {row().ref}
                      </span>
                      <span class="min-w-0 flex-1 truncate">
                        {row().title || "untitled"}
                      </span>
                      <span class="truncate text-xs text-muted">
                        {row().label}
                      </span>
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
  return (
    views[(views.findIndex((v) => v.mode === mode) + 1) % views.length]?.mode ??
    "graph"
  );
}

function FeatureDetails(props: { board: Board }) {
  return (
    <>
      <h2 class={stackTitle}>{props.board.feature_scope}</h2>
      <DescriptionList>
        <Show when={props.board.project_scope}>
          <dt>Project</dt>
          <dd>{props.board.project_scope}</dd>
        </Show>
        <dt>Tickets</dt>
        <dd>{props.board.ticket_count}</dd>
        <dt>Waves</dt>
        <dd>{props.board.wave_count}</dd>
        <For each={props.board.sections} keyed={(section) => section.key}>
          {(section) => (
            <>
              <dt>{section().title}</dt>
              <dd>{section().rows.length}</dd>
            </>
          )}
        </For>
      </DescriptionList>
    </>
  );
}

export function FeaturePage(props: { mode: Mode }) {
  const params = useParams<{ feature: string }>();
  const navigate = useNavigate();
  const feature = () => encodeURIComponent(params.feature ?? "");
  const board = useView<Board>(() => `/f/${feature()}`, "url");

  return (
    <section data-route="feature" class={hasRightbar}>
      <Errored
        fallback={(err) => (
          <div class={rbMain}>
            <Alert word="failed">Feature failed to load: {String(err())}</Alert>
          </div>
        )}
      >
        <Loading
          fallback={
            <div class={rbMain}>
              <Alert word="pending">Loading feature</Alert>
            </div>
          }
        >
          <PageBar
            class="col-span-full"
            title={
              <span class="inline-flex items-center gap-1">
                <DropdownMenu
                  label={board.feature_scope}
                  triggerClass="m-0 cursor-pointer border-0 bg-transparent p-0 font-[inherit] text-[length:inherit] tracking-[inherit] text-fg"
                  items={board.features.map((f) => ({
                    label: f.name,
                    hint: f.line,
                    onSelect: () => navigate(f.path),
                  }))}
                />
                <span aria-hidden="true" class="text-meta">
                  <Icon name="down" />
                </span>
              </span>
            }
            crumb={
              <Show when={board.project_scope}>
                <a
                  href={`/tickets?project=${encodeURIComponent(board.project_scope)}`}
                >
                  {board.project_scope}
                </a>{" "}
                ›
              </Show>
            }
            sub={<FeatureSub board={board} />}
            actions={
              <>
                <Show when={board.wave_line}>
                  <span class="text-sm whitespace-nowrap text-meta max-phone:hidden">
                    {board.wave_line}
                  </span>
                </Show>
                <Progress percent={board.pct} label={`${board.pct}% merged`} />
                <a
                  class={button({ variant: "primary" })}
                  href={`/f/${feature()}/launch`}
                  data-key="c"
                >
                  Launch
                  {board.launch_count > 0 ? ` · ${board.launch_count}` : ""}
                </a>
              </>
            }
            tabs={
              <nav class={barTabs()} aria-label="feature views">
                <For each={views}>
                  {(view) => (
                    <a
                      class={barTab()}
                      href={`/f/${feature()}${view.path}`}
                      data-key={
                        nextView(props.mode) === view.mode ? "v" : undefined
                      }
                      aria-current={
                        props.mode === view.mode ? "page" : undefined
                      }
                    >
                      {view.label}
                    </a>
                  )}
                </For>
              </nav>
            }
          />
          <div class={rbMain}>
            <FeatureHead board={board} />
            <Show when={props.mode !== "waves"}>
              <WaveSummaries board={board} />
            </Show>
            <Switch>
              <Match when={props.mode === "graph"}>
                <FeatureGraph groups={board.groups} />
              </Match>
              <Match when={props.mode === "waves"}>
                <FeatureWaves board={board} />
              </Match>
              <Match when={props.mode === "board"}>
                <FeatureBoard sections={board.sections} />
              </Match>
            </Switch>
            <Show when={props.mode === "graph"}>
              <Recent events={board.recent} />
            </Show>
          </div>
          <Rightbar
            inProgress={board.tray.in_progress.length}
            details={<FeatureDetails board={board} />}
            activity={
              <TrayPanel tray={board.tray} age={shortAge} onUndo={undo} />
            }
          />
        </Loading>
      </Errored>
    </section>
  );
}
