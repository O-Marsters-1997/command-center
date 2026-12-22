import { createEffect, createMemo, createSignal, Errored, For, Loading, onSettled, Show } from "solid-js";
import { ViewBoundary } from "../../components/layout/view-boundary.tsx";
import { useLocation, useParams } from "@solidjs/router";
import type { JSX } from "@solidjs/web";
import { Table } from "@cc/ui/table.tsx";
import { Collapsible } from "@cc/ui/collapsible.tsx";
import { EmptyState } from "@cc/ui/empty-state.tsx";
import { Icon } from "@cc/ui/icon.tsx";
import { Kbd } from "@cc/ui/kbd.tsx";
import { Progress } from "@cc/ui/progress.tsx";
import { Skeleton } from "@cc/ui/skeleton.tsx";
import { accent, parseTicketWire, spendChart } from "../../lib/chart.ts";
import { settledStreamSeq } from "../../api/stream.ts";
import { Alert } from "@cc/ui/alert.tsx";
import { Chart } from "@cc/ui/chart.tsx";
import { Input } from "@cc/ui/input.tsx";
import { SearchInput } from "@cc/ui/search-input.tsx";
import { Select } from "@cc/ui/select.tsx";
import { SettledSummary } from "@cc/ui/settled-summary.tsx";
import { SpendFigure } from "@cc/ui/spend-figure.tsx";
import { StatusDot } from "@cc/ui/status-dot.tsx";
import { shortAge } from "../../primitives/clock.ts";
import { button } from "@cc/ui/button.tsx";
import { DetailsPanel } from "../../components/layout/details-panel.tsx";
import { ChangesPage } from "../changes/page.tsx";
import { useView } from "../../api/views.ts";
import { get } from "../../api/client.ts";
import { openLogStream } from "../../api/log-stream.ts";
import { appendBoundary, appendLive, isPinned, type LiveItem } from "./session-log.ts";
import { createVerbs, Dock, LogLineView, ReaderTranscript, SessionHeader, VerbDialogs } from "./reader.tsx";
import type { LogLine } from "@cc/wire/transcripts.ts";
import type { BreakdownView } from "@cc/wire/insights.ts";
import type { ChangesPage as ChangesView, SessionPage, StackLink } from "@cc/wire/view.ts";

const detailsMarker = "list-none [&::-webkit-details-marker]:hidden";
const pulseCard =
  "rounded-lg border border-border bg-surface px-6 py-[22px] max-[560px]:px-4 max-[560px]:py-[18px] [&>h2]:m-0";
const pulseLimits = "mt-4 grid list-none gap-4 p-0";
const pulseLimit = "grid gap-1.5 text-sm [--meter-h:0.375rem] [--meter-w:auto]";
const stackRowBase =
  "flex min-h-7 items-center gap-2 -mx-2 rounded-sm px-2 no-underline hover:bg-surface-2 aria-[current=page]:bg-surface-2 aria-[current=page]:font-medium focus-visible:shadow-focus focus-visible:outline-none";
const stackRow = `${stackRowBase} text-fg-2 hover:text-fg aria-[current=page]:text-fg`;
const stackFoldRow = `${stackRowBase} text-muted`;
const stackLink = "max-phone:inline-flex max-phone:min-h-hit";
const stackFoldSummary = `flex min-h-7 cursor-pointer items-center gap-1.5 rounded-sm py-0 pr-2 pl-0.5 text-xs text-muted hover:bg-surface-2 hover:text-fg-2 focus-visible:shadow-focus focus-visible:outline-none ${detailsMarker}`;
const stackHeading = "mb-2 flex items-baseline gap-2 text-sm font-semibold text-fg-2";
const stackSubhead = "mt-2.5 mb-0.5 text-sm font-normal text-muted";
const pnLink = "inline-flex items-center gap-1 text-sm text-muted no-underline hover:text-fg";
const pnSection = "flex flex-col border-b border-border-soft px-4 py-3.5 last:border-b-0";
const tbl =
  "w-full border-collapse text-ui [&_td]:h-[30px] [&_td]:whitespace-nowrap [&_td]:border-t [&_td]:border-border-soft [&_td]:py-0 [&_td]:pr-2 [&_td]:pl-0 [&_th]:h-6 [&_th]:py-0 [&_th]:pr-2 [&_th]:pl-0 [&_th]:text-left [&_th]:text-xs [&_th]:font-normal [&_th]:text-meta [&_tbody_tr:first-child_td]:border-t-0 [&_thead+tbody_tr:first-child_td]:border-t";
const tblNum = "text-right tabular-nums text-muted [&:is(td,th)]:pr-0";
const stackCount = "font-normal text-meta tabular-nums";

function LiveLog(props: { path: string }) {
  const [items, setItems] = createSignal<LiveItem[]>([], {
    name: "live-log-items",
  });
  let end!: HTMLDivElement;
  let pinned = true;

  const onScroll = () => {
    const el = end.closest("[data-part=scroll]");
    if (el) pinned = isPinned(el.scrollTop, el.clientHeight, el.scrollHeight);
  };
  onSettled(() => {
    const scroller = end.closest("[data-part=scroll]");
    scroller?.addEventListener("scroll", onScroll, { passive: true });
    return () => scroller?.removeEventListener("scroll", onScroll);
  });

  createEffect(
    () => props.path,
    (path) =>
      openLogStream(
        path,
        (data) => setItems((prev) => appendLive(prev, JSON.parse(data) as LogLine)),
        () => setItems((prev) => appendBoundary(prev)),
      ),
    { name: "live-log-stream" },
  );
  createEffect(
    () => items().length,
    () => {
      if (pinned) end.scrollIntoView({ block: "end" });
    },
    { name: "live-log-pin" },
  );

  return (
    <div class="flex flex-col gap-[18px]">
      <For each={items()}>
        {(item) => (
          <Show when={!item.run} fallback={<hr class="my-0 w-full border-0 border-t border-border-soft" />}>
            <LogLineView line={(item as { line: LogLine }).line} />
          </Show>
        )}
      </For>
      <div ref={end} />
    </div>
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
          options={[
            { value: "", label: "all kinds" },
            ...props.page.raw_log.types.map((t) => ({ value: t, label: t })),
          ]}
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
                      <pre class="mt-2 mb-3 rounded-lg border border-border-soft bg-canvas p-3 font-mono text-xs leading-read whitespace-pre-wrap [overflow-wrap:anywhere]">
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
        <Alert word="failed">Chart out of date: {String(err())}</Alert>
      )}
    >
      <Loading fallback={<Skeleton label="Loading chart" class="h-40" />}>
        <Chart definition={definition()} label="Ticket spend" aspectRatio={3} />
      </Loading>
    </Errored>
  );
}

function TimeRow(props: { label: string; value: JSX.Element; aside?: JSX.Element; width: string }) {
  return (
    <li class={pulseLimit}>
      <span class="flex items-baseline justify-between gap-2">
        <span class="truncate">{props.label}</span>
        <b class="whitespace-nowrap tabular-nums">
          {props.value} <span class="font-normal text-muted">{props.aside}</span>
        </b>
      </span>
      <span class="meter" aria-hidden="true">
        <span class="meter-fill" style={{ width: `${props.width}%` }} />
      </span>
    </li>
  );
}

function Breakdown(props: { breakdown: BreakdownView }) {
  return (
    <Show when={!props.breakdown.note} fallback={<EmptyState>{props.breakdown.note}</EmptyState>}>
      <ul class={pulseLimits} aria-label="time by stage">
        <For each={props.breakdown.stages}>
          {(s) => <TimeRow label={s.label} value={s.time} width={s.width} />}
        </For>
      </ul>
      <p class="mt-3 mb-0 flex justify-between text-sm text-muted">
        <span>Launch to merge</span>
        <span class="tabular-nums">{props.breakdown.total}</span>
      </p>
      <h3 class="mt-4 mb-0 border-t border-border-soft pt-3 text-sm font-medium text-muted">Steps while building</h3>
      <ul class={pulseLimits} aria-label="time by step">
        <For each={props.breakdown.steps}>
          {(s) => (
            <TimeRow
              label={s.step}
              value={s.time}
              aside={
                <>
                  <SpendFigure spend={s.spend} /> · {s.runs === 1 ? "1 run" : `${s.runs} runs`}
                </>
              }
              width={s.width}
            />
          )}
        </For>
      </ul>
      <p class="mt-3 mb-0 flex justify-between text-sm text-muted">
        <span>Between steps</span>
        <span class="tabular-nums">{props.breakdown.between_steps}</span>
      </p>
    </Show>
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
              <b class="text-figure tracking-[-0.02em] tabular-nums max-[560px]:text-stat">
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
        <h2>Where the time went</h2>
        <Show
          when={props.page.insights.breakdown}
          fallback={<EmptyState>Shown once this ticket merges.</EmptyState>}
        >
          {(b) => <Breakdown breakdown={b()} />}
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
                    <td class="font-mono">
                      <Show when={r.spend} fallback="—">
                        {(s) => <SpendFigure spend={s()} />}
                      </Show>
                    </td>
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
      <span class="min-w-0 flex-1 overflow-hidden text-ellipsis whitespace-nowrap">
        {props.link.title || props.link.ref}
      </span>
      <span class="flex-none text-sm text-meta tabular-nums">
        {props.link.metric || (props.link.wave ? `wave ${props.link.wave}` : "")}
      </span>
      <span class="flex-none text-sm text-meta tabular-nums">{props.link.ref}</span>
      <Show when={props.link.label}>
        <span class="sr-only">{props.link.label}</span>
      </Show>
    </>
  );
}

function StackDetails(props: { page: SessionPage }) {
  const stack = () => props.page.stack;
  return (
    <section class={pnSection} aria-labelledby="stack-feature">
      <h3 id="stack-feature" class={stackHeading}>
        Feature
      </h3>
      <Show
        when={stack().feature}
        fallback={<p class="m-0 text-sm text-meta">Not part of a feature.</p>}
      >
        <div class="mb-1.5 flex items-baseline justify-between gap-2">
          <b class="font-medium">{stack().feature}</b>
          <span class="text-sm text-meta tabular-nums">
            {stack().merged} of {stack().total} merged
          </span>
        </div>
        <span
          class="meter w-auto"
          data-glyph="done"
          role="meter"
          aria-valuenow={stack().merged_percent}
          aria-valuemin={0}
          aria-valuemax={100}
          aria-label={`${stack().merged} of ${stack().total} merged`}
        >
          <span class="meter-fill" style={{ width: `${stack().merged_percent}%` }} />
        </span>
      </Show>
      <Show when={stack().blockers.length}>
        <h4 class={stackSubhead}>Blocked by</h4>
        <StackList links={stack().blockers} />
      </Show>
      <Show when={stack().unlocks.length}>
        <h4 class={stackSubhead}>Unlocks</h4>
        <StackList links={stack().unlocks} />
      </Show>
      <Show when={stack().feature}>
        <h4 class={stackSubhead}>In flight</h4>
        <Show
          when={stack().in_flight.length}
          fallback={<p class="m-0 text-sm text-meta">Nothing is running in this feature.</p>}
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
        <nav class="mt-2.5 flex gap-3.5" aria-label="Feature views">
          <a class={pnLink} href={stack().graph_path}>
            Feature graph
          </a>
          <a class={pnLink} href={stack().board_path}>
            Board
            <Icon name="arrow" class="size-3" />
          </a>
        </nav>
      </Show>
      <details class="mt-2">
          <summary class={stackFoldSummary}>Edit blockers</summary>
          <form
            method="post"
            action="/api/ticket"
            class="m-0 mt-2 flex flex-col gap-2 border-0 p-0 max-phone:[&_button]:min-h-hit max-phone:[&_input]:min-h-hit max-phone:[&_input]:w-full"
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
    </section>
  );
}

function Timeline(props: { page: SessionPage }) {
  return (
    <Show when={props.page.timeline.length}>
      <section class={pnSection} aria-labelledby="stack-timeline">
        <h3 id="stack-timeline" class={stackHeading}>
          Timeline
        </h3>
        <table class={tbl}>
          <tbody>
            <For each={props.page.timeline}>
              {(e) => (
                <tr>
                  <td class="text-muted">{shortAge(e.at)}</td>
                  <td>
                    {e.kind}
                    {e.step ? ` ${e.step}` : ""}
                    {e.round ? ` r${e.round}` : ""}
                    {e.input ? ` ${e.input}` : ""}
                    {e.cause ? <span class="text-muted">{` · ${e.cause}`}</span> : null}
                  </td>
                  <td class="text-muted">{e.verdict || e.detail}</td>
                  <td class={tblNum}>{e.duration}</td>
                  <td class={tblNum}>
                    <Show when={e.spend}>{(s) => <SpendFigure spend={s()} />}</Show>
                  </td>
                </tr>
              )}
            </For>
          </tbody>
        </table>
      </section>
    </Show>
  );
}

function ChecksTable(props: { page: SessionPage }) {
  return (
    <Show when={props.page.row.checks.length} fallback={<p class="m-0 text-xs text-meta">No checks yet.</p>}>
      <table class={tbl}>
        <tbody>
          <For each={props.page.row.checks}>
            {(c) => (
              <tr>
                <td class="text-sm">
                  <StatusDot word={c.glyph} title={c.conclusion}>
                    {c.word}
                  </StatusDot>
                </td>
                <td>{c.name}</td>
                <td class="text-muted">{c.attempt_label}</td>
                <td class={tblNum}>{c.elapsed}</td>
              </tr>
            )}
          </For>
        </tbody>
      </table>
    </Show>
  );
}

function ChecksTab(props: { page: SessionPage }) {
  return (
    <section aria-label="Checks" class={pnSection}>
      <h3 class={stackHeading}>
        {props.page.row.pr_number ? `CI on #${props.page.row.pr_number}` : "Checks"}
        <Show when={props.page.row.checks_total}>
          <span class={`${stackCount} ml-auto`}>
            {props.page.row.checks_passed} of {props.page.row.checks_total} passed
          </span>
        </Show>
      </h3>
      <ChecksTable page={props.page} />
    </section>
  );
}

function SessionFacts(props: { page: SessionPage }) {
  const page = () => props.page;
  return (
    <>
      <Show when={page().prurl}>
        <div class={pnSection}>
          <a
            class="group flex min-w-0 items-center gap-1.5 font-medium text-fg no-underline"
            href={page().prurl}
            target="_blank"
            rel="noopener"
          >
            <Icon name="pr" class="text-s-done" />
            <span class="tabular-nums">#{page().row.pr_number}</span>
            <span class="min-w-0 flex-1 truncate font-normal text-fg-2 underline-offset-[3px] group-hover:text-fg group-hover:underline">
              {page().row.title}
            </span>
            <span class="flex-none text-sm font-normal text-muted">{page().row.pr_state}</span>
          </a>
        </div>
      </Show>
      <div class={pnSection}>
        <dl
          class="m-0 grid grid-cols-2 rounded-sm shadow-hairline-inset-soft"
          aria-label="Session figures"
        >
          <For each={page().insights.figures}>
            {(f) => (
              <div class="min-w-0 px-3 py-2 even:border-l even:border-border-soft nth-[n+3]:border-t nth-[n+3]:border-border-soft">
                <dt class="text-sm whitespace-nowrap text-muted">{f.label}</dt>
                <dd class="m-0 text-title font-medium tracking-[-0.012em] whitespace-nowrap tabular-nums">{f.value}</dd>
              </div>
            )}
          </For>
        </dl>
        <Show when={page().week_share}>
          <p class="m-0 mt-2 text-sm text-meta">{page().week_share}</p>
        </Show>
      </div>
      <Show when={page().protected_links.length}>
        <section aria-label="Protected changes" class={pnSection}>
          <h3 class={stackHeading}>
            Protected paths<span class={`${stackCount} ml-auto`}>{page().protected_links.length}</span>
          </h3>
          <ul class="m-0 flex list-none flex-col p-0">
            <For each={page().protected_links}>
              {(l) => (
                <li class="flex flex-col gap-0.5 py-1.5">
                  <span class="font-mono text-xs wrap-break-word text-fg">
                    <Show when={l.href} fallback={<BreakablePath path={l.path} />}>
                      <a href={l.href} target="_blank" rel="noopener">
                        <BreakablePath path={l.path} />
                      </a>
                    </Show>
                  </span>
                  <span class="text-sm text-muted">{l.rule}</span>
                </li>
              )}
            </For>
          </ul>
        </section>
      </Show>
      <section aria-label="Checks" class={pnSection}>
        <h3 class={stackHeading}>Checks</h3>
        <ChecksTable page={page()} />
      </section>
      <Show when={page().insights.runs.length}>
        <section aria-label="Runs" class={pnSection}>
          <h3 class={stackHeading}>Runs</h3>
          <table class={tbl}>
            <thead>
              <tr>
                <th>
                  <span class="sr-only">State</span>
                </th>
                <th>Step</th>
                <th>Start</th>
                <th class={tblNum}>Time</th>
                <th class={tblNum}>Tokens</th>
              </tr>
            </thead>
            <tbody>
              <For each={page().insights.runs}>
                {(r, i) => (
                  <>
                    <Show when={r.run_group && r.run_group !== page().insights.runs[i() - 1]?.run_group}>
                      <tr>
                        <td colspan={5} class="h-[26px]! text-sm text-meta">
                          {r.run_group}
                        </td>
                      </tr>
                    </Show>
                    <tr class="hover:[&>td]:bg-hover">
                      <td class="text-sm">
                        <StatusDot word={r.glyph} title={r.outcome} />
                      </td>
                      <td>
                        <a class="text-inherit no-underline" href={`${page().transcript_path}?run=${r.id}`}>
                          {r.step}
                        </a>
                      </td>
                      <td class="text-muted">{r.start}</td>
                      <td class={tblNum}>{r.duration}</td>
                      <td class={tblNum}>{r.tokens}</td>
                    </tr>
                  </>
                )}
              </For>
            </tbody>
          </table>
        </section>
      </Show>
      <Show when={page().insights.tools.length}>
        <section aria-label="Tool calls by kind" class={pnSection}>
          <h3 class={stackHeading}>
            Tool calls
            <span class={`${stackCount} ml-auto`}>{page().insights.tool_calls}</span>
          </h3>
          <ul class="m-0 grid list-none p-0 [--meter-w:auto]">
            <For each={page().insights.tools}>
              {(t) => (
                <li class="grid h-6 grid-cols-[5.5em_minmax(0,1fr)_2.5em] items-center gap-2.5">
                  <span class="truncate text-fg-2">{t.name}</span>
                  <Progress percent={t.pct} label={`${t.name} share of tool calls`} />
                  <span class="text-right text-muted tabular-nums">{t.calls}</span>
                </li>
              )}
            </For>
          </ul>
          <Show when={page().insights.breakdown?.steps.length}>
            <h4 class={stackSubhead}>Steps</h4>
            <ul aria-label="Step times" class="m-0 grid list-none gap-1.5 p-0 text-sm">
              <For each={page().insights.breakdown?.steps}>
                {(s) => (
                  <li class="flex justify-between">
                    <span class="truncate">{s.step}</span>
                    <span class="text-muted tabular-nums">{s.time}</span>
                  </li>
                )}
              </For>
            </ul>
          </Show>
          <a
            class="mt-2.5 inline-flex items-center gap-1 self-start text-sm text-muted no-underline hover:text-fg"
            href={page().insights_path}
          >
            Cost over time on Insights
            <Icon name="arrow" class="size-3" />
          </a>
        </section>
      </Show>
    </>
  );
}

function BreakablePath(props: { path: string }) {
  return (
    <For each={props.path.split("/")}>
      {(part, i) => (
        <>
          <Show when={i()}>
            /<wbr />
          </Show>
          {part}
        </>
      )}
    </For>
  );
}

function DiffStat(props: { added: number; deleted: number }) {
  return (
    <>
      <Show when={props.added}>
        <span class="text-add">+{props.added}</span>
      </Show>
      <Show when={props.added && props.deleted}> </Show>
      <Show when={props.deleted}>
        <span class="text-del">−{props.deleted}</span>
      </Show>
    </>
  );
}

const fileKind: Record<string, string> = { added: "A", modified: "M", deleted: "D", renamed: "R" };

function DiffTab(props: { page: SessionPage }) {
  const changes = useView<ChangesView>(() => props.page.changes_path, "id");
  return (
    <Errored fallback={<p class="m-0 text-xs text-meta">This ticket has no diff to review.</p>}>
      <Loading fallback={<Skeleton label="Loading diff" class="h-24" />}>
        <Show when={changes.ticket}>
          <h3 class={stackHeading}>
            {changes.files.length} files
            <span class="ml-auto font-mono text-xs font-normal">
              <DiffStat added={changes.added} deleted={changes.deleted} />
            </span>
          </h3>
          <ul class="-mx-2 m-0 flex list-none flex-col p-0">
            <For each={changes.files}>
              {(f) => (
                <li class="grid min-h-11 grid-cols-[14px_minmax(0,1fr)_auto_auto] items-center gap-2.5 rounded-sm px-2 py-1 transition-colors duration-(--motion-fast) ease-(--ease-out) hover:bg-hover">
                  <span
                    class={[
                      "text-xs leading-none font-semibold",
                      f.Kind === "added" ? "text-add" : f.Kind === "deleted" ? "text-del" : "text-modified",
                    ]}
                  >
                    {fileKind[f.Kind] ?? "M"}
                  </span>
                  <span class="flex min-w-0 flex-col">
                    <b class="truncate text-md font-medium text-fg">{f.Path.slice(f.Path.lastIndexOf("/") + 1)}</b>
                    <span class="truncate text-sm text-meta">{f.Path.slice(0, f.Path.lastIndexOf("/") + 1)}</span>
                  </span>
                  <span>
                    <Show when={f.protected}>
                      <Icon name="shield" class="size-[15px] text-icon" />
                    </Show>
                  </span>
                  <span class="font-mono text-xs">
                    <DiffStat added={f.Added} deleted={f.Deleted} />
                  </span>
                </li>
              )}
            </For>
          </ul>
          <a data-component="button" data-variant="default" class={[button(), "mt-3 w-full"]} href={props.page.changes_path}>
            Open the review
            <Kbd aria-hidden="true">D</Kbd>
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
          <SessionFacts page={props.page} />
          <StackDetails page={props.page} />
          <Timeline page={props.page} />
        </>
      }
      diff={<DiffTab page={props.page} />}
      checks={<ChecksTab page={props.page} />}
      diffCount={props.page.review_files}
    />
  );
}

function SessionBody(props: { page: SessionPage }) {
  const verbs = createVerbs(() => props.page);
  let scroller: HTMLDivElement | undefined;
  onSettled(() => {
    if (scroller) scroller.scrollTop = scroller.scrollHeight;
  });
  return (
    <article
      class={[
        "session h-dvh bg-canvas min-phone:has-[#details-panel:popover-open]:pr-(--container-panel)",
        props.page.review
          ? "flex flex-col"
          : "grid grid-cols-[minmax(0,1fr)] grid-rows-[auto_minmax(0,1fr)_auto]",
      ]}
      data-component="session-page"
      data-session={props.page.row.url}
    >
      <Show when={!props.page.review}>
        <SessionHeader page={props.page} verbs={verbs} />
      </Show>
      <Show
        when={!props.page.review}
        fallback={
          <div class="min-h-0 min-w-0 flex-1">
            <ChangesPage />
          </div>
        }
      >
        <div
          ref={scroller}
          data-part="scroll"
          class="min-h-0 min-w-0 overflow-y-auto overscroll-contain mask-[linear-gradient(to_bottom,transparent,black_16px)]"
        >
          <div
            data-part="scroll-inner"
            class="mx-auto w-full max-w-col min-w-0 px-14 [&>*+*]:mt-5 pt-9 pb-6 max-phone:px-[18px] max-phone:pt-5"
          >
            <Show when={props.page.settled}>
              {(summary) => <SettledSummary summary={summary()} age={shortAge(summary().settled.stamp)} />}
            </Show>
            <Show
              when={props.page.insights_on}
              fallback={
                <Show
                  when={props.page.raw}
                  fallback={<ReaderTranscript page={props.page} live={(path) => <LiveLog path={path} />} />}
                >
                  <RawLogTable page={props.page} />
                </Show>
              }
            >
              <Insights page={props.page} />
            </Show>
          </div>
        </div>
        <Show when={!props.page.settled}>
          <Dock page={props.page} verbs={verbs} />
        </Show>
      </Show>
      <Show when={!props.page.review}>
        <StackPanel page={props.page} />
      </Show>
      <VerbDialogs page={props.page} verbs={verbs} />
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
    <ViewBoundary label="This session">
      <SessionBody page={page} />
    </ViewBoundary>
  );
}
