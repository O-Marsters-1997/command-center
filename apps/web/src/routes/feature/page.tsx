import { Errored, For, Loading, Match, Show, Switch } from "solid-js";
import { useParams } from "@solidjs/router";
import { shortAge } from "../../primitives/clock.ts";
import { Alert } from "@cc/ui/alert.tsx";
import { button } from "@cc/ui/button.tsx";
import { Kbd } from "@cc/ui/kbd.tsx";
import { pillTab, pillTabs } from "@cc/ui/tabs.tsx";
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
  postUndo({ ticket: item.ticket, verb: item.verb, intent: String(item.id), from: "tray" });

function ago(stamp: string): string {
  const age = shortAge(stamp);
  return age === "now" ? age : `${age} ago`;
}

function FeatureHead(props: { board: Board }) {
  return (
    <header class="mb-[22px] max-w-[1100px]">
      <h1 class="mb-1 text-display font-semibold tracking-display">{props.board.feature_scope}</h1>
      <p class="mb-3.5 text-sm text-muted">
        <Show when={props.board.project_scope}>{props.board.project_scope} · </Show>
        <Show when={props.board.launched}>
          {(launched) => (
            <>
              launched <time datetime={launched().stamp}>{ago(launched().stamp)}</time> ·{" "}
            </>
          )}
        </Show>
        {plural(props.board.ticket_count, "ticket")} in {plural(props.board.wave_count, "wave")} ·{" "}
        <Kbd>V</Kbd> switches view
      </p>
      <div class="flex flex-wrap items-center gap-x-4 gap-y-2 text-xs text-fg-2">
        <Progress segments={props.board.sections.map((s) => ({ word: s.glyph, count: s.rows.length }))} />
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

function WaveSummaries(props: { board: Board }) {
  return (
    <ol class="mb-4 flex max-w-[1100px] flex-col gap-1 text-xs text-fg-2" aria-label="waves">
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

export function FeaturePage(props: { mode: "board" | "graph" }) {
  const params = useParams<{ feature: string }>();
  const feature = () => encodeURIComponent(params.feature ?? "");
  const board = useView<Board>(() => `/f/${feature()}`, "url");

  return (
    <section data-route={props.mode === "graph" ? "feature-graph" : "feature"} class={hasRightbar}>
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
          <div class={rbMain}>
            <div class="flex items-center justify-between gap-2">
              <nav class={pillTabs()} aria-label="feature views">
                <a
                  class={pillTab()}
                  href={`/f/${feature()}/graph`}
                  data-key={props.mode === "board" ? "v" : undefined}
                  aria-current={props.mode === "graph" ? "page" : undefined}
                >
                  Graph
                </a>
                <a
                  class={pillTab()}
                  href={`/f/${feature()}`}
                  data-key={props.mode === "graph" ? "v" : undefined}
                  aria-current={props.mode === "board" ? "page" : undefined}
                >
                  Board
                </a>
              </nav>
              <a class={button()} href={`/f/${feature()}/launch`} data-key="c">
                Launch{board.launch_count > 0 ? ` · ${board.launch_count}` : ""}
              </a>
            </div>
            <FeatureHead board={board} />
            <WaveSummaries board={board} />
            <Switch>
              <Match when={props.mode === "graph"}>
                <FeatureGraph groups={board.groups} />
              </Match>
              <Match when={props.mode === "board"}>
                <FeatureBoard sections={board.sections} />
              </Match>
            </Switch>
          </div>
          <Rightbar
            inProgress={board.tray.in_progress.length}
            details={<FeatureDetails board={board} />}
            activity={<TrayPanel tray={board.tray} age={shortAge} onUndo={undo} />}
          />
        </Loading>
      </Errored>
    </section>
  );
}
