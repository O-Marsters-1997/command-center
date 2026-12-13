import { createEffect, createMemo, createSignal, Errored, For, Loading, onSettled, Show } from "solid-js";
import { useLocation, useParams } from "@solidjs/router";
import { DescriptionList } from "@cc/ui/description-list.tsx";
import { Table } from "@cc/ui/table.tsx";
import { Collapsible } from "@cc/ui/collapsible.tsx";
import { EmptyState } from "@cc/ui/empty-state.tsx";
import { Skeleton } from "@cc/ui/skeleton.tsx";
import { accent, parseTicketWire, spendChart } from "../../lib/chart.ts";
import { settledStreamSeq } from "../../api/stream.ts";
import { Alert } from "@cc/ui/alert.tsx";
import { Chart } from "@cc/ui/chart.tsx";
import { Input } from "@cc/ui/input.tsx";
import { SearchInput } from "@cc/ui/search-input.tsx";
import { Select } from "@cc/ui/select.tsx";
import { SettledSummary } from "@cc/ui/settled-summary.tsx";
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
import { Icon } from "@cc/ui/icon.tsx";
import type { ChangesPage as ChangesView, SessionPage, StackLink, TreeDir } from "@cc/wire/view.ts";

const detailsMarker = "list-none [&::-webkit-details-marker]:hidden";
const pulseCard =
  "rounded-lg border border-border bg-surface px-6 py-[22px] max-[560px]:px-4 max-[560px]:py-[18px] [&>h2]:m-0";
const pulseLimits = "mt-4 grid list-none gap-4 p-0";
const pulseLimit = "grid gap-1.5 text-sm [&_.meter]:h-1.5 [&_.meter]:w-auto";
const stackRowBase =
  "flex min-h-7 items-center gap-2 -mx-2 rounded-sm px-2 no-underline hover:bg-surface-2 aria-[current=page]:bg-surface-2 aria-[current=page]:font-medium focus-visible:shadow-focus focus-visible:outline-none";
const stackRow = `${stackRowBase} text-fg-2 hover:text-fg aria-[current=page]:text-fg`;
const stackFoldRow = `${stackRowBase} text-muted`;
const stackLink = "max-phone:inline-flex max-phone:min-h-(--hit-min)";
const stackFoldSummary = `flex min-h-7 cursor-pointer items-center gap-1.5 rounded-sm py-0 pr-2 pl-0.5 text-xs text-muted hover:bg-surface-2 hover:text-fg-2 focus-visible:shadow-focus focus-visible:outline-none ${detailsMarker}`;
const stackHeading = "mb-2 flex items-baseline gap-2 text-xs font-semibold text-fg-2";
const pnSection = "flex flex-col border-b border-border-soft px-4 py-3.5 last:border-b-0";
const tbl =
  "w-full border-collapse text-sm [&_td]:h-[30px] [&_td]:whitespace-nowrap [&_td]:border-t [&_td]:border-border-soft [&_td]:py-0 [&_td]:pr-2 [&_th]:h-6 [&_th]:py-0 [&_th]:pr-2 [&_th]:text-left [&_th]:text-xs [&_th]:font-normal [&_th]:text-meta [&_tbody_tr:first-child_td]:border-t-0 [&_thead+tbody_tr:first-child_td]:border-t";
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
        <header class={`${pnSection} gap-2`}>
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
      <section class={pnSection} aria-labelledby="stack-this">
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
      <div class={`${pnSection} gap-2`}>
        <DescriptionList>
          <dt>Spend</dt>
          <dd class="font-mono">
            <Show when={props.page.row.spend_pct_week > 0} fallback="—">
              {props.page.row.spend_pct_week.toFixed(2)}% of week
            </Show>
          </dd>
          <dt>Cost</dt>
          <dd class="font-mono">
            {props.page.row.cost || "—"}
            <Show when={props.page.week_share}>
              <small class="ml-1.5 font-sans text-xs text-meta">{props.page.week_share}</small>
            </Show>
          </dd>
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
      </div>
    </>
  );
}

function SessionFacts(props: { page: SessionPage }) {
  const page = () => props.page;
  return (
    <>
      <Show when={page().prurl}>
        <div class={pnSection}>
          <a class="flex items-baseline gap-2 text-sm" href={page().prurl} target="_blank" rel="noopener">
            <span class="font-mono">#{page().row.pr_number}</span>
            <span class="min-w-0 flex-1 truncate">{page().row.title}</span>
            <span class="flex-none text-xs text-muted">{page().row.pr_state}</span>
          </a>
        </div>
      </Show>
      <div class={pnSection}>
        <dl class="m-0 grid grid-cols-2 gap-2" aria-label="Session figures">
          <For each={page().insights.figures}>
            {(f) => (
              <div class="flex flex-col gap-0.5 rounded-lg bg-surface-2 px-3 py-2">
                <dt class="text-xs text-muted">{f.label}</dt>
                <dd class="m-0 font-mono text-md font-semibold tabular-nums">{f.value}</dd>
              </div>
            )}
          </For>
        </dl>
      </div>
      <Show when={page().protected_links.length}>
        <section aria-label="Protected changes" class={pnSection}>
          <h3 class={stackHeading}>Protected paths</h3>
          <ul class="m-0 flex list-none flex-col gap-1 p-0 font-mono text-xs">
            <For each={page().protected_links}>
              {(l) => (
                <li>
                  <Show when={l.href} fallback={l.path}>
                    <a href={l.href} target="_blank" rel="noopener">
                      {l.path}
                    </a>
                  </Show>{" "}
                  <span class="font-sans text-muted">{l.rule}</span> +{l.added} −{l.deleted}
                </li>
              )}
            </For>
          </ul>
        </section>
      </Show>
      <section aria-label="Checks" class={pnSection}>
        <h3 class={stackHeading}>
          Checks
          <Show when={page().row.checks_total}>
            <span class={`${stackCount} ml-auto`}>
              {page().row.checks_passed}/{page().row.checks_total} passing
            </span>
          </Show>
        </h3>
        <Show when={page().row.checks.length} fallback={<p class="m-0 text-xs text-meta">No checks yet.</p>}>
          <table class={tbl}>
            <tbody>
              <For each={page().row.checks}>
                {(c) => (
                  <tr>
                    <td>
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
                        <td colspan={5} class="text-xs font-semibold text-fg-2">
                          {r.run_group}
                        </td>
                      </tr>
                    </Show>
                    <tr>
                      <td>
                        <StatusDot word={r.glyph} title={r.outcome} />
                      </td>
                      <td>
                        <a href={`${page().transcript_path}?run=${r.id}`}>{r.step}</a>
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
          <ul class="m-0 grid list-none gap-1.5 p-0 text-xs [&_.meter]:h-1 [&_.meter]:w-auto">
            <For each={page().insights.tools}>
              {(t) => (
                <li class="grid grid-cols-[5rem_minmax(0,1fr)_2rem] items-center gap-2">
                  <span class="truncate font-mono">{t.name}</span>
                  <span class="meter" aria-hidden="true">
                    <span class="meter-fill" style={{ width: `${t.pct}%` }} />
                  </span>
                  <span class="text-right font-mono tabular-nums">{t.calls}</span>
                </li>
              )}
            </For>
          </ul>
          <Show when={page().insights.stage_times.length}>
            <h4 class="mt-3 mb-1.5 text-xs font-semibold text-fg-2">Stages</h4>
            <ul aria-label="Stage times" class="m-0 grid list-none gap-1.5 p-0 text-xs">
              <For each={page().insights.stage_times}>
                {(s) => (
                  <li class="flex justify-between">
                    <span class="truncate">{s.name}</span>
                    <span class="font-mono tabular-nums text-muted">{s.time}</span>
                  </li>
                )}
              </For>
            </ul>
          </Show>
        </section>
      </Show>
    </>
  );
}

function StackActivity(props: { page: SessionPage }) {
  const stack = () => props.page.stack;
  return (
    <Show
      when={stack().feature}
      fallback={<p class={`${pnSection} m-0 text-xs text-meta`}>Not part of a feature.</p>}
    >
      <section class={pnSection} aria-labelledby="stack-live">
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
            {changes.files.length} files <span class="text-add">+{changes.added}</span>{" "}
            <span class="text-del">−{changes.deleted}</span>
          </p>
          <ul class="m-0 flex list-none flex-col p-0 text-xs">
            <For each={changes.files}>
              {(f) => (
                <li class="flex items-baseline gap-2 py-0.5">
                  <span class="min-w-0 flex-1 overflow-hidden font-mono text-ellipsis whitespace-nowrap">
                    {f.Path}
                  </span>
                  <span class="flex-none font-mono text-add">+{f.Added}</span>
                  <span class="flex-none font-mono text-del">−{f.Deleted}</span>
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

function FileTree(props: { dir: TreeDir; files: ChangesView["files"] }) {
  return (
    <ul class="m-0 flex list-none flex-col p-0 text-xs [&_ul]:ml-3">
      <For each={props.dir.dirs}>
        {(d) => (
          <li>
            <span class="flex items-center gap-1.5 py-0.5 text-fg-2">
              <Icon name="folder" class="size-3.5" />
              <span class="font-mono">{d.name}</span>
            </span>
            <FileTree dir={d} files={props.files} />
          </li>
        )}
      </For>
      <For each={props.dir.files}>
        {(i) => (
          <li class="flex items-center gap-1.5 py-0.5">
            <Icon name="files" class="size-3.5 text-meta" />
            <span class="min-w-0 flex-1 truncate font-mono">{props.files[i]?.Path.split("/").pop()}</span>
          </li>
        )}
      </For>
    </ul>
  );
}

function FilesTab(props: { page: SessionPage }) {
  const changes = useView<ChangesView>(() => props.page.changes_path, "id");
  return (
    <Errored fallback={<p class="m-0 text-xs text-meta">This ticket has no files to show.</p>}>
      <Loading fallback={<Skeleton label="Loading files" class="h-24" />}>
        <Show when={changes.ticket}>
          <Show when={changes.files.length} fallback={<p class="m-0 text-xs text-meta">No files changed yet.</p>}>
            <FileTree dir={changes.tree} files={changes.files} />
          </Show>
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
          <StackActivity page={props.page} />
        </>
      }
      files={<FilesTab page={props.page} />}
      diff={<DiffTab page={props.page} />}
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
        "session h-dvh",
        props.page.review
          ? "flex flex-col"
          : "grid grid-cols-[minmax(0,1fr)] grid-rows-[auto_minmax(0,1fr)_auto]",
      ]}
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
            class="mx-auto w-full max-w-(--col-w) min-w-0 px-8 [&>*+*]:mt-[18px] pt-9 pb-6 max-phone:px-[18px] max-phone:pt-5"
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
