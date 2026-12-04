import { Errored, For, Loading, Match, Show, Switch } from "solid-js";
import { useParams } from "@solidjs/router";
import { shortAge } from "../../primitives/clock.ts";
import { Banner } from "@cc/ui/banner.tsx";
import { button } from "@cc/ui/button.tsx";
import { pillTab, pillTabs } from "@cc/ui/pill-nav.tsx";
import { Glyph } from "@cc/ui/glyph.tsx";
import { Rightbar } from "@cc/ui/rightbar.tsx";
import { Segbar } from "@cc/ui/segbar.tsx";
import { TrayPanel } from "@cc/ui/tray-panel.tsx";
import { useView } from "../../api/views.ts";
import { invalidate } from "../../api/stream.ts";
import type { Board, TrayItem } from "@cc/wire/view.ts";
import { FeatureBoard, plural } from "./board.tsx";
import { FeatureGraph } from "./graph.tsx";
import { hasRightbar, rbMain, stackProps, stackTitle } from "../../components/page-styles.ts";

async function undo(item: TrayItem): Promise<void> {
  const body = new URLSearchParams({
    ticket: item.ticket,
    verb: item.verb,
    intent: String(item.id),
    from: "tray",
  });
  const res = await fetch("/api/verb/undo", { method: "POST", body });
  if (!res.ok) throw new Error(`undo ${item.verb}: ${res.status}`);
  invalidate();
}

function ago(stamp: string): string {
  const age = shortAge(stamp);
  return age === "now" ? age : `${age} ago`;
}

function FeatureHead(props: { board: Board }) {
  return (
    <header class="mb-[22px] max-w-[1100px]">
      <h1 class="mb-1 text-xl font-semibold tracking-display">{props.board.feature_scope}</h1>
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
        <kbd>V</kbd> switches view
      </p>
      <div class="flex flex-wrap items-center gap-x-4 gap-y-2 text-xs text-fg-2">
        <Segbar segments={props.board.sections.map((s) => ({ word: s.glyph, count: s.rows.length }))} />
        <For each={props.board.sections} keyed={(section) => section.key}>
          {(section) => (
            <Glyph word={section().glyph}>
              {section().rows.length} {section().stat}
            </Glyph>
          )}
        </For>
      </div>
    </header>
  );
}

function FeatureDetails(props: { board: Board }) {
  return (
    <>
      <h2 class={stackTitle}>{props.board.feature_scope}</h2>
      <dl class={stackProps}>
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
      </dl>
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
            <Banner word="failed">Feature failed to load: {String(err())}</Banner>
          </div>
        )}
      >
        <Loading
          fallback={
            <div class={rbMain}>
              <Banner word="pending">Loading feature</Banner>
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
