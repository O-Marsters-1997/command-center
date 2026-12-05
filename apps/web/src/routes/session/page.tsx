import { createEffect, createMemo, createSignal, Errored, For, Loading, onSettled, Show } from "solid-js";
import { useLocation, useParams } from "@solidjs/router";
import { composer, composerBar, launchActions, launchFlight, pendingMark, picker } from "../../lib/launch-styles.ts";
import { Separator } from "@cc/ui/separator.tsx";
import { DescriptionList } from "@cc/ui/description-list.tsx";
import { Table } from "@cc/ui/table.tsx";
import { Collapsible } from "@cc/ui/collapsible.tsx";
import { EmptyState } from "@cc/ui/empty-state.tsx";
import { Skeleton } from "@cc/ui/skeleton.tsx";
import { accent, parseTicketWire, spendChart } from "../../lib/chart.ts";
import { settledStreamSeq } from "../../api/stream.ts";
import { Badge } from "@cc/ui/badge.tsx";
import { Alert } from "@cc/ui/alert.tsx";
import { Chart } from "@cc/ui/chart.tsx";
import { Dialog } from "@cc/ui/dialog.tsx";
import { Input } from "@cc/ui/input.tsx";
import { SearchInput } from "@cc/ui/search-input.tsx";
import { Select } from "@cc/ui/select.tsx";
import { Textarea } from "@cc/ui/textarea.tsx";
import { StatusDot } from "@cc/ui/status-dot.tsx";
import { Button, button } from "@cc/ui/button.tsx";
import { pillTab, pillTabs } from "@cc/ui/tabs.tsx";
import { DetailsPanel } from "../../components/layout/details-panel.tsx";
import { ChangesPage } from "../changes/page.tsx";
import { useView } from "../../api/views.ts";
import { postVerb } from "../../api/actions.ts";
import { get } from "../../api/client.ts";
import { openLogStream } from "../../api/log-stream.ts";
import { appendBoundary, appendLive, draftFor, isPinned, saveDraft, type LiveItem } from "./session-log.ts";
import type { LogLine } from "@cc/wire/transcripts.ts";
import type { ChangesPage as ChangesView, Confirm, NeedsCard, SessionPage, StackLink, VerbSection } from "@cc/wire/view.ts";

const verbSections: VerbSection[] = ["run", "pr", "launch", "danger"];

const detailsMarker = "list-none [&::-webkit-details-marker]:hidden";
const skillPill =
  "inline-flex items-center gap-[3px] rounded-full border border-border py-0 pr-1.5 pl-1 text-xs leading-5 font-medium text-ink";
const diffRow: Record<string, string> = {
  add: "bg-s-done-soft shadow-[inset_2px_0_var(--color-s-done)]",
  del: "bg-s-failed-soft shadow-[inset_2px_0_var(--color-s-failed)]",
};
const pulseCard =
  "rounded-lg border border-border bg-surface px-6 py-[22px] max-[560px]:px-4 max-[560px]:py-[18px] [&>h2]:m-0";
const pulseLimits = "mt-4 grid list-none gap-4 p-0";
const pulseLimit = "grid gap-1.5 text-sm [&_.meter]:h-1.5 [&_.meter]:w-auto";
const stackRowBase =
  "flex min-h-[30px] items-center gap-2 rounded-sm px-2 no-underline hover:bg-surface-2 aria-[current=page]:bg-surface-2 aria-[current=page]:font-medium focus-visible:shadow-focus focus-visible:outline-none";
const stackRow = `${stackRowBase} text-fg-2 hover:text-fg aria-[current=page]:text-fg`;
const stackFoldRow = `${stackRowBase} text-muted`;
const stackLink = "max-phone:inline-flex max-phone:min-h-(--hit-min)";
const stackFoldSummary = `flex min-h-7 cursor-pointer items-center gap-1.5 rounded-sm py-0 pr-2 pl-0.5 text-xs text-muted hover:bg-surface-2 hover:text-fg-2 focus-visible:shadow-focus focus-visible:outline-none ${detailsMarker}`;
const stackHeading = "mb-1 flex items-center gap-1.5 text-xs font-medium text-muted";
const stackCount = "font-normal text-meta tabular-nums";
const promptBar = "flex min-h-(--hit-min) items-center gap-2 rounded-[inherit] px-3 py-2 text-xs text-meta";
const promptBox = "m-0 rounded-lg border border-border-soft bg-surface";

function Spans(props: { spans: { text: string; code: boolean; strong?: boolean }[] }) {
  return (
    <For each={props.spans}>
      {(s) => (
        <Show
          when={s.code}
          fallback={
            <Show when={s.strong} fallback={s.text}>
              <strong>{s.text}</strong>
            </Show>
          }
        >
          <code class="rounded-[5px] border border-border bg-surface px-[0.4em] py-[0.08em] text-[0.86em]">
            {s.text}
          </code>
        </Show>
      )}
    </For>
  );
}

export function LogLineView(props: { line: LogLine }) {
  return (
    <Show
      when={props.line.shape === "say"}
      fallback={
        <Show
          when={props.line.shape === "skill"}
          fallback={
            <Show
              when={props.line.shape === "record"}
              fallback={
                <details
                  class="line call group/call"
                  data-glyph={props.line.failed ? "failed" : undefined}
                >
                  <summary
                    class={`group/head flex min-w-0 cursor-pointer items-baseline gap-2 py-[3px] text-xs max-[640px]:flex-wrap ${detailsMarker}`}
                  >
                    <span class="flex-none font-medium text-fg-2 group-data-[glyph=failed]/call:text-s-failed">
                      {props.line.verb}
                    </span>
                    <Show when={props.line.arg}>
                      <code class="min-w-0 flex-1 overflow-hidden text-xs text-ellipsis whitespace-nowrap text-meta group-hover/head:text-fg-2 group-open/call:text-fg-2">
                        {props.line.arg}
                      </code>
                    </Show>
                    <span class="ml-auto flex-none font-mono text-xs whitespace-nowrap text-muted group-data-[glyph=failed]/call:text-s-failed max-[640px]:ml-0">
                      <Show
                        when={!props.line.failed && (props.line.added || props.line.removed)}
                        fallback={props.line.result}
                      >
                        <span class="text-s-done">+{props.line.added}</span>{" "}
                        <span class="text-s-failed">−{props.line.removed}</span>
                      </Show>
                    </span>
                  </summary>
                  <div class="mt-0.5 mb-2">
                    <Show when={props.line.arg}>
                      <pre class="my-1 rounded-sm bg-transparent px-3 py-2 text-xs whitespace-pre-wrap text-fg-2 shadow-[inset_0_0_0_1px_var(--color-border-soft)] [overflow-wrap:anywhere]">
                        {props.line.arg}
                      </pre>
                    </Show>
                    <Show when={props.line.output}>
                      <pre class="my-1 rounded-sm bg-surface-2 px-3 py-2 text-xs whitespace-pre-wrap text-fg-2 group-data-[glyph=failed]/call:text-s-failed [overflow-wrap:anywhere]">
                        {props.line.output}
                      </pre>
                    </Show>
                    <Show when={props.line.diff.length}>
                      <div class="mt-[0.45rem] mb-[0.2rem] overflow-hidden rounded-[9px] border border-border bg-surface font-mono text-[12.5px] leading-[1.7]">
                        <For each={props.line.diff}>
                          {(d) => (
                            <div
                              class={["px-3 whitespace-pre-wrap [overflow-wrap:anywhere]", diffRow[d.op]]}
                            >
                              {d.text}
                            </div>
                          )}
                        </For>
                      </div>
                    </Show>
                  </div>
                </details>
              }
            >
              <div class={["line line-record", { "line-checks": props.line.checks.length > 0 }]}>
                <Show when={props.line.result}>
                  <span class="font-mono">{props.line.result}</span>{" "}
                </Show>
                <span class="line-label">{props.line.verb}</span>
                <Show when={props.line.arg}>
                  {" "}
                  <Show when={props.line.href} fallback={props.line.arg}>
                    <a href={props.line.href} target="_blank" rel="noopener">
                      {props.line.arg}
                    </a>
                  </Show>
                </Show>
                <Show when={props.line.checks.length}>
                  <ul class="mt-2 grid list-none gap-1 p-0 text-sm">
                    <For each={props.line.checks}>
                      {(c) => (
                        <li class="flex items-baseline gap-3" data-glyph={c.conclusion}>
                          <span>{c.name}</span>
                          <span class="font-mono text-xs text-muted">{c.elapsed}</span>
                          <Show when={c.details_url}>
                            <a href={c.details_url} target="_blank" rel="noopener">
                              output
                            </a>
                          </Show>
                        </li>
                      )}
                    </For>
                  </ul>
                </Show>
              </div>
            </Show>
          }
        >
          <div class="line line-skill">
            <span class={skillPill}>{props.line.verb}</span>
            <Show when={props.line.arg}> {props.line.arg}</Show>
          </div>
        </Show>
      }
    >
      <div class="line line-say [&_li::marker]:text-muted [&_p]:mb-[0.9rem] [&_ul]:mb-[0.9rem] [&_ul]:list-disc [&_ul]:pl-5">
        <For each={props.line.blocks}>
          {(b) => (
            <Show
              when={b.list}
              fallback={
                <For each={b.items}>
                  {(item) => (
                    <p>
                      <Spans spans={item} />
                    </p>
                  )}
                </For>
              }
            >
              <ul>
                <For each={b.items}>
                  {(item) => (
                    <li>
                      <Spans spans={item} />
                    </li>
                  )}
                </For>
              </ul>
            </Show>
          )}
        </For>
      </div>
    </Show>
  );
}

function LiveLog(props: { path: string }) {
  const [items, setItems] = createSignal<LiveItem[]>([]);
  let end!: HTMLDivElement;
  let pinned = true;

  const onScroll = () => {
    const el = document.documentElement;
    pinned = isPinned(el.scrollTop, el.clientHeight, el.scrollHeight);
  };
  onSettled(() => {
    window.addEventListener("scroll", onScroll, { passive: true });
    return () => window.removeEventListener("scroll", onScroll);
  });

  createEffect(
    () => props.path,
    (path) =>
      openLogStream(
        path,
        (data) => setItems((prev) => appendLive(prev, JSON.parse(data) as LogLine)),
        () => setItems((prev) => appendBoundary(prev)),
      ),
  );
  createEffect(
    () => items().length,
    () => {
      if (pinned) end.scrollIntoView({ block: "end" });
    },
  );

  return (
    <div>
      <For each={items()}>
        {(item) => (
          <Show when={!item.run} fallback={<hr />}>
            <LogLineView line={(item as { line: LogLine }).line} />
          </Show>
        )}
      </For>
      <div ref={end} />
    </div>
  );
}

function Transcript(props: { page: SessionPage }) {
  const live = () =>
    props.page.turns
      .slice()
      .reverse()
      .find((t) => t.log.stream_path)?.log.stream_path ?? "";
  return (
    <>
      <Show when={props.page.empty}>
        <EmptyState>Nothing to show yet: no run has written a log.</EmptyState>
      </Show>
      <div class="mt-3 font-sans text-read leading-read [&_code]:font-mono [&_code]:tabular-nums [&_pre]:font-mono [&_pre]:tabular-nums">
        <For each={props.page.turns}>
          {(turn) => (
            <>
              <Show when={turn.you}>
                <div class="line line-you">
                  <span class="line-label">you</span> {turn.you}
                </div>
              </Show>
              <div>
                <For each={turn.log.phases}>
                  {(phase) => (
                    <section class="mb-6">
                      <header class="mb-2 flex items-baseline gap-2 text-xs text-muted">
                        <Show
                          when={phase.skill}
                          fallback={<span class="text-xs font-medium text-fg">start</span>}
                        >
                          <span class={skillPill}>{phase.skill}</span>
                        </Show>
                        <Show when={phase.note}>
                          <span>{phase.note}</span>
                        </Show>
                        <span class="h-px flex-1 self-center bg-border" />
                        <span class="tabular-nums">{phase.at}</span>
                      </header>
                      <For each={phase.items}>
                        {(item) => (
                          <Show
                            when={item.folded}
                            fallback={
                              <Show when={!item.first_fail}>
                                <LogLineView line={item.line} />
                              </Show>
                            }
                          >
                            <details class="group/fold mb-2">
                              <summary
                                class={`group/fs flex min-w-0 cursor-pointer items-center gap-2 py-1 text-xs text-muted hover:text-fg before:inline-block before:w-[0.75em] before:content-['›'] before:transition-transform before:duration-(--motion-base) before:ease-out group-open/fold:before:rotate-90 motion-reduce:before:transition-none ${detailsMarker}`}
                              >
                                <span class="flex-none tabular-nums">
                                  {item.group.calls} tool call{item.group.calls === 1 ? "" : "s"}
                                </span>
                                <Show when={item.group.failed}>
                                  {" "}
                                  <span class="flex-none text-s-failed tabular-nums">
                                    · {item.group.failed} failed
                                  </span>
                                </Show>{" "}
                                <span class="min-w-0 flex-[1_1_0] overflow-hidden text-ellipsis whitespace-nowrap text-meta opacity-0 transition-opacity duration-(--motion-fast) ease-out group-hover/fs:opacity-100 group-focus-visible/fs:opacity-100 group-open/fold:opacity-100 motion-reduce:transition-none">
                                  {item.group.mix}
                                </span>
                              </summary>
                              <div class="mb-4 ml-1 border-l border-border pl-4">
                                <For each={item.group.lines}>{(l) => <LogLineView line={l} />}</For>
                              </div>
                            </details>
                          </Show>
                        )}
                      </For>
                    </section>
                  )}
                </For>
              </div>
              <Show when={turn.log.final}>
                <section
                  class="mt-5 mb-2 animate-[result-arrive_420ms_var(--ease-out)_both] border-t border-border-soft pt-4 motion-reduce:animate-none"
                  aria-label="Result"
                >
                  <h2 class="mb-2 flex items-center gap-2 text-xs font-medium text-muted">
                    <StatusDot word={props.page.row.glyph} />
                    Result
                  </h2>
                  <LogLineView line={turn.log.final as LogLine} />
                </section>
              </Show>
              <Show when={turn.ask}>
                <div class="line line-ask">
                  <span class="line-label">ask</span>
                  <span>{turn.ask}</span>
                </div>
              </Show>
            </>
          )}
        </For>
        <Show when={live()} keyed>
          {(path) => <LiveLog path={path} />}
        </Show>
      </div>
    </>
  );
}

function RawLogTable(props: { page: SessionPage }) {
  return (
    <Show when={props.page.raw_log.total} fallback={<EmptyState>No log was kept for this run.</EmptyState>}>
      <form
        class="flex flex-wrap items-center gap-2 mb-3"
        method="get"
        action={props.page.transcript_path}
        role="search"
      >
        <input type="hidden" name="log" value="raw" />
        <Select
          name="kind"
          label="kind"
          value={props.page.raw_log.filter.type}
          options={[{ value: "", label: "all kinds" }, ...props.page.raw_log.types.map((t) => ({ value: t, label: t }))]}
        />
        <SearchInput
          name="q"
          value={props.page.raw_log.filter.query}
          placeholder="Search the log"
          aria-label="search the log"
        />
        <button class={button()} type="submit">
          Filter
        </button>
        <span class="text-muted text-xs">
          {props.page.raw_log.lines.length} of {props.page.raw_log.total} lines
        </span>
      </form>
      <Show
        when={props.page.raw_log.lines.length}
        fallback={<EmptyState>No lines match this filter.</EmptyState>}
      >
        <Table
          label="raw log"
          tableClass="table-fixed [&_td]:pt-2.5 [&_td]:align-top [&_td]:whitespace-nowrap [&_th:nth-child(-n+3)]:w-28"
        >
            <thead>
              <tr>
                <th scope="col">time</th>
                <th scope="col">kind</th>
                <th scope="col">tool</th>
                <th scope="col">summary</th>
              </tr>
            </thead>
            <tbody>
              <For each={props.page.raw_log.lines}>
                {(l) => (
                  <tr id={`raw-${l.N}`}>
                    <td class="font-mono">
                      <Show when={l.Failed}>
                        <StatusDot word="failed" />{" "}
                      </Show>
                      {l.At}
                    </td>
                    <td>{l.Type}</td>
                    <td class="font-mono">{l.Tool}</td>
                    <td>
                      <Collapsible summary={l.Summary} summaryClass="overflow-hidden text-ellipsis">
                        <pre class="mt-2 mb-3 rounded-lg border border-border-soft bg-canvas p-3 font-mono text-xs leading-[1.75] whitespace-pre-wrap [overflow-wrap:anywhere]">
                          {l.JSON}
                        </pre>
                      </Collapsible>
                    </td>
                  </tr>
                )}
              </For>
            </tbody>
        </Table>
      </Show>
    </Show>
  );
}

function SpendChart(props: { src: string }) {
  const definition = createMemo(
    async () => {
      settledStreamSeq();
      return spendChart(parseTicketWire(await get<unknown>(props.src)), accent());
    },
    { name: "spend-chart" },
  );
  return (
    <Errored
      fallback={(err) => (
        <Alert word="failed">Chart out of date: {err instanceof Error ? err.message : String(err)}</Alert>
      )}
    >
      <Loading fallback={<Skeleton label="Loading chart" class="h-40" />}>
        <Chart definition={definition()} label="Ticket spend" aspectRatio={3} />
      </Loading>
    </Errored>
  );
}

function Insights(props: { page: SessionPage }) {
  return (
    <section aria-label="Ticket insights" class="flex flex-col gap-4">
      <div class="grid grid-cols-4 gap-2 max-[560px]:grid-cols-2">
        <For each={props.page.insights.figures}>
          {(f) => (
            <div class="flex flex-col gap-0.5 rounded-lg border border-transparent px-4 py-3.5 text-inherit no-underline hover:bg-surface-2">
              <span class="text-sm text-muted">{f.label}</span>
              <b class="text-[24px] font-[600] tracking-[-0.02em] tabular-nums max-[560px]:text-[20px]">
                {f.value}
              </b>
            </div>
          )}
        </For>
      </div>
      <div class={pulseCard}>
        <h2>Spend</h2>
        <Show when={props.page.insights.spent} fallback={<EmptyState>No run has finished yet.</EmptyState>}>
          <SpendChart src={props.page.insights.chart_src} />
        </Show>
      </div>
      <div class={pulseCard}>
        <h2>Stage share</h2>
        <Show
          when={props.page.insights.stages.length}
          fallback={<EmptyState>Not recorded: this ticket's runs carry no skill phases.</EmptyState>}
        >
          <ul class={pulseLimits} aria-label="stage share">
            <For each={props.page.insights.stages}>
              {(s) => (
                <li class={pulseLimit}>
                  <span class="flex items-baseline justify-between gap-2">
                    <span data-stage={s.hue}>{s.label}</span>
                    <b class="tabular-nums">
                      {s.pct} <span class="text-muted font-normal">{s.tokens}</span>
                    </b>
                  </span>
                  <span class="meter" aria-hidden="true">
                    <span
                      class="meter-fill"
                      data-top={s.top ? "" : undefined}
                      style={{ width: `${s.width}%` }}
                    />
                  </span>
                </li>
              )}
            </For>
          </ul>
        </Show>
      </div>
      <div class={pulseCard}>
        <h2>Tool use</h2>
        <Show
          when={props.page.insights.tools.length}
          fallback={<EmptyState>No tool calls recorded.</EmptyState>}
        >
          <ul class={pulseLimits} aria-label="tool use">
            <For each={props.page.insights.tools}>
              {(t) => (
                <li class={pulseLimit}>
                  <span class="flex items-baseline justify-between gap-2">
                    <span class="font-mono">{t.name}</span>
                    <b class="tabular-nums">{t.calls}</b>
                  </span>
                  <span
                    class="meter"
                    role="meter"
                    aria-valuenow={t.pct}
                    aria-valuemin={0}
                    aria-valuemax={100}
                    aria-label={t.name}
                  >
                    <span class="meter-fill" style={{ width: `${t.pct}%` }} />
                  </span>
                </li>
              )}
            </For>
          </ul>
        </Show>
      </div>
      <div class={pulseCard}>
        <h2>Runs</h2>
        <Show when={props.page.insights.runs.length} fallback={<EmptyState>No runs yet.</EmptyState>}>
          <Table label="runs">
              <thead>
                <tr>
                  <th scope="col">step</th>
                  <th scope="col">start</th>
                  <th scope="col">duration</th>
                  <th scope="col">tokens</th>
                  <th scope="col">cost</th>
                  <th scope="col">tool calls</th>
                  <th scope="col">outcome</th>
                </tr>
              </thead>
              <tbody>
                <For each={props.page.insights.runs}>
                  {(r) => (
                    <tr>
                      <td>
                        <Collapsible summary={r.step}>
                          <p class="text-muted text-xs">{r.mix || "No tool calls."}</p>
                          <a href={`${props.page.transcript_path}?run=${r.id}`}>Open transcript</a>
                        </Collapsible>
                      </td>
                      <td class="font-mono">{r.start}</td>
                      <td class="font-mono">{r.duration}</td>
                      <td class="font-mono">{r.tokens}</td>
                      <td class="font-mono">{r.cost || "—"}</td>
                      <td class="font-mono">{r.tool_calls}</td>
                      <td>{r.outcome}</td>
                    </tr>
                  )}
                </For>
              </tbody>
          </Table>
        </Show>
      </div>
    </section>
  );
}

function StackList(props: { links: StackLink[]; muted?: boolean }) {
  const row = () => (props.muted ? stackFoldRow : stackRow);
  return (
    <ul class="m-0 flex list-none flex-col p-0">
      <For each={props.links}>
        {(l) => (
          <li>
            <Show
              when={l.path}
              fallback={
                <span class={row()}>
                  <StackRow link={l} />
                </span>
              }
            >
              <a class={[row(), stackLink]} href={l.path} aria-current={l.current ? "page" : undefined}>
                <StackRow link={l} />
              </a>
            </Show>
          </li>
        )}
      </For>
    </ul>
  );
}

function StackRow(props: { link: StackLink }) {
  return (
    <>
      <Show when={props.link.glyph}>
        <StatusDot word={props.link.glyph} />
      </Show>
      <span class="flex-none font-mono text-xs text-meta tabular-nums">{props.link.ref}</span>
      <span class="min-w-0 flex-1 overflow-hidden text-ellipsis whitespace-nowrap">
        {props.link.title || props.link.ref}
      </span>
      <span class="flex-none font-mono text-xs text-meta tabular-nums">
        {props.link.metric || (props.link.wave ? `wave ${props.link.wave}` : "")}
      </span>
      <Show when={props.link.label}>
        <span class="sr-only">{props.link.label}</span>
      </Show>
    </>
  );
}

function StackDetails(props: { page: SessionPage }) {
  const stack = () => props.page.stack;
  return (
    <>
      <Show when={stack().feature}>
        <header class="flex flex-col gap-2">
          <h2 class="m-0 flex items-center gap-2 text-md font-semibold tracking-tight">
            <span>{stack().feature}</span>
          </h2>
          <div class="grid grid-cols-[minmax(0,1fr)_auto] items-center gap-3 text-xs text-muted [&_.meter]:w-auto">
            <span
              class="meter"
              data-glyph="done"
              role="meter"
              aria-valuenow={stack().merged_percent}
              aria-valuemin={0}
              aria-valuemax={100}
              aria-label={`${stack().merged} of ${stack().total} merged`}
            >
              <span class="meter-fill" style={{ width: `${stack().merged_percent}%` }} />
            </span>
            <span class="font-mono">
              {stack().merged}/{stack().total} merged
            </span>
          </div>
          <nav
            class="flex gap-3 text-xs [&_a]:text-muted [&_a]:underline-offset-[3px] [&_a:hover]:text-fg"
            aria-label="Feature views"
          >
            <a href={stack().graph_path}>Graph</a>
            <a href={stack().board_path}>Board</a>
          </nav>
        </header>
      </Show>
      <section class="flex flex-col gap-0.5 border-t border-border-soft pt-3" aria-labelledby="stack-this">
        <h3 id="stack-this" class={stackHeading}>
          This ticket
        </h3>
        <Show when={stack().blockers.length}>
          <p class="mt-1.5 text-xs text-meta">Blocked by</p>
          <StackList links={stack().blockers} />
        </Show>
        <Show when={stack().unlocks.length}>
          <p class="mt-1.5 text-xs text-meta">Merging it unlocks</p>
          <StackList links={stack().unlocks} />
        </Show>
        <Show when={!stack().blockers.length && !stack().unlocks.length}>
          <p class="m-0 text-xs text-meta">Nothing blocks it and nothing waits on it.</p>
        </Show>
      </section>
      <DescriptionList>
        <dt>PR</dt>
        <dd>
          <Show when={props.page.prurl} fallback="—">
            <a href={props.page.prurl} target="_blank" rel="noopener">
              #{props.page.row.pr_number}
            </a>
          </Show>
        </dd>
        <dt>Checks</dt>
        <dd>
          <Show when={props.page.row.checks_total} fallback="—">
            {props.page.row.checks_passed}/{props.page.row.checks_total} passing
          </Show>
        </dd>
        <dt>Spend</dt>
        <dd class="font-mono">
          <Show when={props.page.row.spend_pct_week > 0} fallback="—">
            {props.page.row.spend_pct_week.toFixed(2)}% of week
          </Show>
        </dd>
        <dt>Cost</dt>
        <dd class="font-mono">{props.page.row.cost || "—"}</dd>
      </DescriptionList>
      <details>
        <summary class={stackFoldSummary}>Edit blockers</summary>
        <form
          method="post"
          action="/api/ticket"
          class="m-0 mt-2 flex flex-col gap-2 border-0 p-0 max-phone:[&_button]:min-h-(--hit-min) max-phone:[&_input]:min-h-(--hit-min) max-phone:[&_input]:w-full"
        >
          <input type="hidden" name="ticket" value={props.page.row.url} />
          <input type="hidden" name="branch" value={props.page.row.branch} />
          <input type="hidden" name="return" value={props.page.transcript_path} />
          <fieldset class="m-0 flex flex-col gap-2 border-0 p-0">
            <legend class="sr-only">Blockers</legend>
            <For each={props.page.row.blocked_by}>
              {(b) => <Input name="blocked_by" value={b} aria-label="blocked by" />}
            </For>
            <Input name="blocked_by" placeholder="add a blocker URL" aria-label="add a blocker" />
          </fieldset>
          <button type="submit" class={button()}>
            save
          </button>
        </form>
      </details>
    </>
  );
}

function StackActivity(props: { page: SessionPage }) {
  const stack = () => props.page.stack;
  return (
    <Show when={stack().feature} fallback={<p class="m-0 text-xs text-meta">Not part of a feature.</p>}>
      <section class="flex flex-col gap-0.5 pt-3" aria-labelledby="stack-live">
        <h3 id="stack-live" class={stackHeading}>
          In flight <span class={stackCount}>{stack().in_flight.length}</span>
        </h3>
        <Show
          when={stack().in_flight.length}
          fallback={<p class="m-0 text-xs text-meta">Nothing is running in this feature.</p>}
        >
          <StackList links={stack().in_flight} />
        </Show>
        <For each={stack().folds}>
          {(f) => (
            <Show when={f.links.length}>
              <details>
                <summary class={stackFoldSummary}>
                  {f.label}
                  <span class={`${stackCount} ml-auto`}>{f.links.length}</span>
                </summary>
                <StackList links={f.links} muted />
              </details>
            </Show>
          )}
        </For>
      </section>
    </Show>
  );
}

function DiffTab(props: { page: SessionPage }) {
  const changes = useView<ChangesView>(() => props.page.changes_path, "id");
  return (
    <Errored fallback={<p class="m-0 text-xs text-meta">This ticket has no diff to review.</p>}>
      <Loading fallback={<Skeleton label="Loading diff" class="h-24" />}>
        <Show when={changes.ticket}>
          <p class="m-0 font-mono text-xs">
            {changes.files.length} files <span class="text-s-done">+{changes.added}</span>{" "}
            <span class="text-s-failed">−{changes.deleted}</span>
          </p>
          <ul class="m-0 flex list-none flex-col p-0 text-xs">
            <For each={changes.files}>
              {(f) => (
                <li class="flex items-baseline gap-2 py-0.5">
                  <span class="min-w-0 flex-1 overflow-hidden font-mono text-ellipsis whitespace-nowrap">{f.Path}</span>
                  <span class="flex-none font-mono text-s-done">+{f.Added}</span>
                  <span class="flex-none font-mono text-s-failed">−{f.Deleted}</span>
                </li>
              )}
            </For>
          </ul>
          <a class={button()} href={props.page.changes_path}>
            Open review
          </a>
        </Show>
      </Loading>
    </Errored>
  );
}

function StackPanel(props: { page: SessionPage }) {
  return (
    <DetailsPanel
      overview={
        <>
          <StackDetails page={props.page} />
          <StackActivity page={props.page} />
        </>
      }
      diff={<DiffTab page={props.page} />}
    />
  );
}

const cardTone: Record<string, string> = {
  attention: "border-accent-line bg-accent-soft",
  failed: "border-s-failed bg-s-failed-soft",
  quiet: "border-border bg-surface",
};

function NeedsCardView(props: {
  card: NeedsCard;
  onAction: (verb: string) => void;
}) {
  return (
    <section class={["flex flex-col gap-2 rounded-lg border px-4 py-3", cardTone[props.card.tone]]} aria-label={props.card.title}>
      <h2 class="m-0 flex items-center gap-2 text-sm font-semibold">
        <StatusDot word={props.card.word} />
        {props.card.title}
      </h2>
      <Show when={props.card.why}>
        <p class="m-0 text-sm text-fg-2">{props.card.why}</p>
      </Show>
      <div class="flex flex-wrap gap-2">
        <For each={props.card.actions}>
          {(a) => (
            <button
              class={button({ variant: a.primary ? "primary" : "default" })}
              type="button"
              onClick={() => props.onAction(a.verb)}
            >
              {a.label}
            </button>
          )}
        </For>
      </div>
    </section>
  );
}

function ResultCards(props: { page: SessionPage }) {
  return (
    <For each={props.page.results}>
      {(r) => (
        <section class="flex items-center gap-3 rounded-lg border border-border-soft bg-surface px-4 py-3 text-sm" aria-label="Run result">
          <span class="min-w-0 flex-1 font-mono text-xs tabular-nums">{r.summary}</span>
          <Show when={r.prurl}>
            <a class="flex-none rounded-full border border-border px-2 font-mono text-xs" href={r.prurl} target="_blank" rel="noopener">
              {r.pr_label || "PR"}
            </a>
          </Show>
        </section>
      )}
    </For>
  );
}

function Composer(props: { page: SessionPage }) {
  const ticket = () => props.page.row.url;
  const [text, setText] = createSignal(() => draftFor(ticket()));
  const [model, setModel] = createSignal(() => props.page.model);
  const [effort, setEffort] = createSignal("");
  const [error, setError] = createSignal("");

  const send = async () => {
    const prompt = text().trim();
    if (!prompt) return;
    try {
      await postVerb({
        ticket: ticket(),
        from: "session",
        verb: "follow-up",
        prompt,
        model: model(),
        effort: effort(),
      });
      setText("");
      saveDraft(ticket(), "");
      setError("");
    } catch (e) {
      setError((e as Error).message);
    }
  };

  return (
    <Show when={props.page.follow_up}>
      <form
        class={composer}
        onSubmit={(e) => {
          e.preventDefault();
          void send();
        }}
      >
        <Textarea
          rows={2}
          data-key="enter"
          required
          value={text()}
          placeholder={
            props.page.awaiting_input
              ? "Answer the agent's question…"
              : props.page.agent_running
                ? "Send the running agent a message…"
                : "Send this run a follow-up prompt…"
          }
          aria-label={props.page.awaiting_input ? "reply" : "follow-up prompt"}
          onInput={(e) => {
            setText(e.currentTarget.value);
            saveDraft(ticket(), e.currentTarget.value);
          }}
        />
        <div class={composerBar}>
          <span class={picker}>
            <Select
              variant="bare"
              label="Model"
              value={model()}
              onChange={setModel}
              options={props.page.models.map((m) => ({ value: m, label: m }))}
            />
          </span>
          <Separator />
          <span class={picker}>
            <Select
              variant="bare"
              label="Effort"
              value={effort()}
              onChange={setEffort}
              options={[{ value: "", label: "Default effort" }, ...props.page.efforts.map((f) => ({ value: f, label: f }))]}
            />
          </span>
          <Separator />
          <span class={picker} title={props.page.row.worktree}>
            Worktree
          </span>
          <button
            class="ml-auto inline-grid size-[30px] flex-none cursor-pointer place-items-center rounded-full border-0 bg-accent text-md text-accent-on hover:bg-accent-hover focus-visible:shadow-focus max-phone:size-(--hit-min)"
            type="submit"
            aria-label={props.page.awaiting_input ? "Reply" : "Send"}
          >
            Send
          </button>
        </div>
        <Show when={error()}>
          <p class="text-muted" role="alert">
            {error()}
          </p>
        </Show>
      </form>
    </Show>
  );
}

function Actions(props: { page: SessionPage }) {
  const [confirming, setConfirming] = createSignal<{ verb: string; confirm: Confirm } | null>(null);
  const [fixing, setFixing] = createSignal(false);
  const [fixPrompt, setFixPrompt] = createSignal(() => props.page.fix_ci_prompt);
  const [error, setError] = createSignal("");

  const run = async (fields: Record<string, string>) => {
    try {
      await postVerb({ ticket: props.page.row.url, from: "session", ...fields });
      setError("");
    } catch (e) {
      setError((e as Error).message);
    }
  };

  const act = (verb: string) => {
    const confirm = props.page.actions.find((a) => a.verb === verb)?.confirm;
    if (confirm) setConfirming({ verb, confirm });
    else void run({ verb });
  };

  return (
    <div class="flex flex-col gap-3">
      <Show when={props.page.card}>{(card) => <NeedsCardView card={card()} onAction={act} />}</Show>
      <div class="flex flex-wrap gap-2" data-glyph={props.page.row.glyph}>
        <For each={verbSections}>
          {(section) => (
            <Show when={props.page.actions.some((a) => a.section === section)}>
              <div class="flex flex-wrap gap-2" role="group" data-section={section}>
                <For each={props.page.actions.filter((a) => a.section === section)}>
                  {(a) => (
                    <span>
                      <button
                        class={button()}
                        type="button"
                        data-key={a.key || undefined}
                        disabled={a.pending || !a.available}
                        title={a.available ? undefined : a.why}
                        onClick={() => {
                          const confirm = a.confirm;
                          if (confirm) setConfirming({ verb: a.verb, confirm });
                          else void run({ verb: a.verb });
                        }}
                      >
                        {a.label}
                      </button>
                      <Show when={!a.available}>
                        <span class="text-muted text-xs">{a.why}</span>
                      </Show>
                      <Show when={a.pending}>
                        <span class={pendingMark} data-glyph="pending">
                          queued
                        </span>
                      </Show>
                    </span>
                  )}
                </For>
              </div>
            </Show>
          )}
        </For>
        <Show when={props.page.fix_ci}>
          <button type="button" class={button()} data-key="i" onClick={() => setFixing(true)}>
            Fix CI
          </button>
        </Show>
        <Show when={props.page.prurl}>
          <a class={button()} href={props.page.prurl} data-key="o" target="_blank" rel="noopener">
            Open PR
          </a>
        </Show>
        <Show when={props.page.has_log}>
          <a class={button()} href={props.page.raw_path}>
            Open log
          </a>
        </Show>
      </div>
      <Show when={error()}>
        <p class="text-muted" role="alert">
          {error()}
        </p>
      </Show>
      <Show when={props.page.agent_running}>
        <p class="text-muted" data-glyph="running">
          Agent is running
          <Show when={props.page.worked.stats}> · {props.page.worked.stats}</Show>
        </p>
      </Show>
      <For each={props.page.pending_messages}>
        {(m) => (
          <p data-glyph="pending">
            <span class="text-muted">you</span> {m}
          </p>
        )}
      </For>
      <Dialog
        open={confirming() !== null}
        title={confirming()?.confirm.title ?? "Confirm"}
        onClose={() => setConfirming(null)}
      >
        <p>{confirming()?.confirm.body}</p>
        <dl>
          <For each={confirming()?.confirm.risk ?? []}>
            {(r) => (
              <div class="flex gap-2">
                <dt class="text-muted">{r.label}</dt>
                <dd>{r.value}</dd>
              </div>
            )}
          </For>
        </dl>
        <div class={launchActions}>
          <Button variant="ghost" onClick={() => setConfirming(null)}>
            Cancel
          </Button>
          <Button
            variant="danger"
            onClick={() => {
              const c = confirming();
              setConfirming(null);
              if (c) void run({ verb: c.verb });
            }}
          >
            {confirming()?.confirm.action ?? "Confirm"}
          </Button>
        </div>
      </Dialog>
      <Dialog open={fixing()} title="Fix CI" onClose={() => setFixing(false)}>
        <p class="text-muted text-sm">The failed log of each red Actions check is attached when you send.</p>
        <ul class={launchFlight}>
          <For each={props.page.row.red_checks}>
            {(c) => (
              <li>
                <Show when={c.DetailsURL} fallback={c.Name}>
                  <a href={c.DetailsURL} target="_blank" rel="noopener">
                    {c.Name}
                  </a>
                </Show>
              </li>
            )}
          </For>
        </ul>
        <Textarea
          rows={6}
          required
          aria-label="Prompt"
          value={fixPrompt()}
          onInput={(e) => setFixPrompt(e.currentTarget.value)}
        />
        <div class={launchActions}>
          <Button variant="ghost" onClick={() => setFixing(false)}>
            Cancel
          </Button>
          <Button
            variant="primary"
            onClick={() => {
              setFixing(false);
              void run({ verb: "follow-up", prompt: fixPrompt(), model: props.page.model });
            }}
          >
            Send
          </Button>
        </div>
      </Dialog>
    </div>
  );
}

function SessionBody(props: { page: SessionPage }) {
  const row = () => props.page.row;
  return (
    <article class="flex flex-col gap-4" data-session={row().url}>
      <StackPanel page={props.page} />
      <div class={["mx-auto flex w-full min-w-0 flex-col gap-4", props.page.review ? "" : "max-w-[720px]"]}>
        <header class="flex flex-wrap items-baseline gap-x-3 gap-y-1">
          <h1 class="m-0 min-w-0 text-display leading-[1.25] font-semibold tracking-display text-balance">
            {row().title || props.page.ref}
          </h1>
          <p class="m-0 flex flex-wrap items-center gap-x-2 gap-y-1 text-xs text-muted [&_[title]]:cursor-help [&_a]:text-inherit [&_a]:underline-offset-[3px] [&>*+*]:before:mr-2 [&>*+*]:before:inline-block [&>*+*]:before:size-[3px] [&>*+*]:before:rounded-full [&>*+*]:before:bg-border-strong [&>*+*]:before:align-middle [&>*+*]:before:content-['']">
            <Badge glyph={row().glyph}>
              <StatusDot word={row().glyph} pulse={row().alive}>
                {row().label}
              </StatusDot>
            </Badge>
            <span class="font-mono">
              {row().repo} {props.page.ref}
            </span>
            <Show when={row().branch}>
              <span class="font-mono" title={row().worktree || undefined}>
                {row().branch}
              </span>
            </Show>
            <Show when={props.page.prurl}>
              <a href={props.page.prurl} target="_blank" rel="noopener">
                PR #{row().pr_number}
              </a>
            </Show>
            <Show when={props.page.worked.label}>
              <span class="font-mono tabular-nums">
                {props.page.worked.label} {props.page.worked.stats}
              </span>
            </Show>
          </p>
          <Show when={props.page.protected_links.length}>
            <section aria-label="Protected changes">
              <h2 class="text-sm font-medium">Protected changes</h2>
              <ul class="font-mono text-xs">
                <For each={props.page.protected_links}>
                  {(l) => (
                    <li>
                      <Show when={l.href} fallback={l.path}>
                        <a href={l.href} target="_blank" rel="noopener">
                          {l.path}
                        </a>
                      </Show>{" "}
                      <span class="text-muted">{l.rule}</span> +{l.added} −{l.deleted}
                    </li>
                  )}
                </For>
              </ul>
            </section>
          </Show>
        </header>
        <Show
          when={props.page.prompt.kept}
          fallback={
            <p class={`${promptBox} ${promptBar}`}>
              <span class="flex-none font-medium text-muted">Prompt</span>
              <span class="min-w-0 flex-1 overflow-hidden text-ellipsis whitespace-nowrap">
                {props.page.has_log ? "The prompt was not kept." : "No run has started yet."}
              </span>
            </p>
          }
        >
          <details class={`group/prompt ${promptBox}`}>
            <summary
              class={`group/bar cursor-pointer hover:text-fg-2 focus-visible:shadow-focus focus-visible:outline-none ${promptBar} ${detailsMarker}`}
            >
              <span class="flex-none font-medium text-muted group-hover/bar:text-fg-2">Prompt</span>
              <span class="min-w-0 flex-1 overflow-hidden text-ellipsis whitespace-nowrap group-open/prompt:invisible">
                {props.page.prompt.lead}
              </span>
              <Show when={props.page.launched}>
                <span class="flex-none font-mono tabular-nums">{props.page.launched?.stamp}</span>
              </Show>
            </summary>
            <pre class="m-0 max-h-[50vh] overflow-auto border-t border-border-soft px-4 pt-3 pb-4 font-sans text-sm leading-read whitespace-pre-wrap text-fg-2 [overflow-wrap:anywhere]">
              {props.page.prompt.text}
            </pre>
          </details>
        </Show>
        <Show when={props.page.steps.length}>
          <nav id="step-strip" class="flex items-center gap-2 mb-4 overflow-x-auto" aria-label="steps">
            <For each={props.page.steps}>
              {(s) => (
                <a
                  class={button({ class: "shrink-0 h-auto min-h-7 py-1 px-3 font-mono aria-[current=page]:border-accent-line aria-[current=page]:bg-accent-soft" })}
                  href={`${props.page.transcript_path}?run=${s.run_id}`}
                  title={s.model}
                  aria-current={props.page.selected?.run_id === s.run_id ? "page" : undefined}
                >
                  <StatusDot word={s.glyph} pulse={s.live} />
                  <span>{s.round > 0 ? `${s.step} ${s.round}` : s.step}</span>
                  <span class="text-muted">
                    {s.wall}
                    <Show when={s.pct_week}> · {s.pct_week.toFixed(1)}%</Show>
                    <Show when={s.turns}> · {s.turns}t</Show>
                  </span>
                </a>
              )}
            </For>
          </nav>
        </Show>
        <nav class={pillTabs()} aria-label="log view">
          <a
            class={pillTab()}
            href={props.page.transcript_path}
            aria-current={!props.page.raw && !props.page.insights_on ? "page" : undefined}
          >
            Transcript
          </a>
          <a class={pillTab()} href={props.page.raw_path} aria-current={props.page.raw ? "page" : undefined}>
            Raw log
          </a>
          <a
            class={pillTab()}
            href={props.page.insights_path}
            aria-current={props.page.insights_on ? "page" : undefined}
          >
            Insights
          </a>
          <a
            class={pillTab()}
            href={props.page.review ? props.page.transcript_path : props.page.changes_path}
            data-key="d"
            aria-current={props.page.review ? "page" : undefined}
          >
            Review
          </a>
        </nav>
        <Show
          when={!props.page.review}
          fallback={<ChangesPage />}
        >
          <Show
            when={props.page.insights_on}
            fallback={
              <Show when={props.page.raw} fallback={<Transcript page={props.page} />}>
                <RawLogTable page={props.page} />
              </Show>
            }
          >
            <Insights page={props.page} />
          </Show>
          <ResultCards page={props.page} />
          <Actions page={props.page} />
          <Composer page={props.page} />
        </Show>
      </div>
    </article>
  );
}

export default function Session(props: { review?: boolean }) {
  const params = useParams();
  const location = useLocation();
  const page = useView<SessionPage>(
    () =>
      `/s/${params.owner}/${params.name}/${params.n}${location.search}${
        props.review ? `${location.search ? "&" : "?"}review=1` : ""
      }`,
    "url",
  );
  return (
    <Errored
      fallback={
        <p class="text-muted" role="alert">
          This session could not be loaded.
        </p>
      }
    >
      <Loading fallback={<Skeleton label="Loading session" />}>
        <SessionBody page={page} />
      </Loading>
    </Errored>
  );
}
