import { createMemo, Errored, For, Loading, Show } from "solid-js";
import { useLocation, useNavigate } from "@solidjs/router";
import { Alert } from "@cc/ui/alert.tsx";
import { Chart } from "@cc/ui/chart.tsx";
import { LaunchConsole } from "../../primitives/launch-console.tsx";
import { Badge } from "@cc/ui/badge.tsx";
import { Select } from "@cc/ui/select.tsx";
import { accent, parseReworkWire, parseWire, reworkChart, ticketChart, weekChart } from "../../lib/chart.ts";
import { get } from "../../api/client.ts";
import { settledStreamSeq } from "../../api/stream.ts";
import { useView } from "../../api/views.ts";
import { ToggleGroup } from "@cc/ui/toggle-group.tsx";
import { EmptyState } from "@cc/ui/empty-state.tsx";
import { PageBar } from "@cc/ui/page-header.tsx";
import { Skeleton } from "@cc/ui/skeleton.tsx";
import { Table } from "@cc/ui/table.tsx";
import type {
  BandView,
  HotspotView,
  JobView,
  Page as InsightsPage,
  PairView,
  ParkView,
  SkillView,
  StageBarView,
  StageRow,
  TileView,
} from "@cc/wire/insights.ts";
import type { Gauge, ScopeTab } from "@cc/wire/viewkit.ts";

const sub = "text-sm text-muted";
const pulseCard =
  "rounded-lg border border-border bg-surface px-6 py-[22px] max-[560px]:px-4 max-[560px]:py-[18px] [&>h2]:m-0";
const pulseChip =
  "inline-flex items-center whitespace-nowrap rounded-sm bg-surface-2 px-1.5 py-px font-mono text-[11.5px] tabular-nums text-muted data-[tone=good]:bg-s-done-soft data-[tone=good]:text-[color-mix(in_oklab,var(--color-s-done),var(--color-ink)_28%)] data-[tone=bad]:bg-s-failed-soft data-[tone=bad]:text-[color-mix(in_oklab,var(--color-s-failed),var(--color-ink)_20%)]";
const limitList = "mt-4 grid list-none gap-4 p-0";
const limitItem = "grid gap-1.5 text-sm";
const limitMeter = "h-1.5 w-auto";
const ledgerBar = "h-1.5 w-16 overflow-hidden rounded-sm bg-surface-2";
const ledgerFill = "block h-full bg-chart-1";

function ChartPanel(props: { src: string; mode: "cost" | "rework"; onOpen: (href: string) => void }) {
  const definition = createMemo(
    async () => {
      settledStreamSeq();
      const mode = props.mode;
      const body = await get<unknown>(props.src);
      if (mode === "rework") return reworkChart(parseReworkWire(body));
      const wire = parseWire(body);
      return wire.view === "week" ? weekChart(wire, accent()) : ticketChart(wire);
    },
    { name: "insights-chart" },
  );
  const open = (point: { datum: unknown } | null) => {
    const href = (point?.datum as { href?: string } | undefined)?.href;
    if (href) props.onOpen(href);
  };
  return (
    <Errored
      fallback={(err) => (
        <Alert word="failed">Chart out of date: {err instanceof Error ? err.message : String(err)}</Alert>
      )}
    >
      <Loading fallback={<Skeleton label="Loading chart" class="h-40" />}>
        <Chart
          definition={definition()}
          label={props.mode === "rework" ? "Rework by week" : "Merged ticket cost"}
          aspectRatio={3}
          onSelect={open}
        />
      </Loading>
    </Errored>
  );
}

function Spark(props: { id: string; path: string }) {
  return (
    <svg class="block flex-none overflow-visible" width="72" height="28" viewBox="0 0 72 28" aria-hidden="true">
      <defs>
        <linearGradient id={`spark-${props.id}`} x1="0" y1="0" x2="0" y2="1">
          <stop class="[stop-color:var(--color-chart-1)] [stop-opacity:0.25]" offset="0" />
          <stop class="[stop-color:var(--color-chart-1)] [stop-opacity:0]" offset="1" />
        </linearGradient>
      </defs>
      <path d={`${props.path} V28 H0 Z`} fill={`url(#spark-${props.id})`} />
      <path class="fill-none stroke-chart-1 stroke-[1.5]" d={props.path} />
    </svg>
  );
}

function Chip(props: { tile: TileView }) {
  return (
    <Show when={props.tile.chip}>
      <span>
        <span class={pulseChip} data-tone={props.tile.Change?.Tone}>
          {props.tile.chip}
        </span>
      </span>
    </Show>
  );
}

function Tiles(props: { tiles: TileView[]; label: string; selected: string; cols?: number }) {
  return (
    <nav
      class={[
        "mt-4 grid gap-2 max-[560px]:grid-cols-2",
        props.cols === 3 ? "grid-cols-3" : "grid-cols-4",
      ]}
      aria-label={props.label}
    >
      <For each={props.tiles}>
        {(t) => (
          <a
            class="flex flex-col gap-0.5 rounded-lg border border-transparent px-4 py-3.5 text-inherit no-underline hover:bg-surface-2 aria-[current=page]:border-border aria-[current=page]:bg-selected"
            href={t.path}
            aria-current={String(t.Metric) === props.selected ? "page" : undefined}
          >
            <span class={sub}>{t.label}</span>
            <span class="flex items-end justify-between gap-2">
              <b class="text-[24px] font-semibold tabular-nums tracking-[-0.02em] max-[560px]:text-[20px]">
                {t.figure}
              </b>
              <Show when={t.spark}>
                <Spark id={String(t.Metric)} path={t.spark} />
              </Show>
            </span>
            <Chip tile={t} />
          </a>
        )}
      </For>
    </nav>
  );
}

function RangeToggle(props: { tabs: ScopeTab[]; onPick: (path: string) => void }) {
  return (
    <ToggleGroup
      label="Range"
      options={props.tabs.map((t) => ({ value: t.path, label: t.label }))}
      value={props.tabs.find((t) => t.current)?.path ?? ""}
      onChange={props.onPick}
    />
  );
}

function ScopeSelect(props: {
  label: string;
  all: string;
  options: ScopeTab[];
  onPick: (value: string) => void;
}) {
  return (
    <Select
      label={props.label}
      value={props.options.find((o) => o.current)?.label ?? ""}
      options={[{ value: "", label: props.all }, ...props.options.map((o) => ({ value: o.label, label: o.label }))]}
      onChange={props.onPick}
    />
  );
}

function Limit(props: { gauge: Gauge }) {
  return (
    <li class={limitItem}>
      <span class="flex items-baseline justify-between gap-2">
        <span>{props.gauge.label}</span>
        <b class="tabular-nums">{props.gauge.no_reading ? "—" : `${props.gauge.pct}%`}</b>
      </span>
      <span
        class={["meter", limitMeter]}
        role="meter"
        data-stale={props.gauge.stale ? "" : undefined}
        aria-valuenow={props.gauge.no_reading ? undefined : props.gauge.pct}
        aria-valuemin="0"
        aria-valuemax="100"
        aria-label={props.gauge.label}
      >
        <span class="meter-fill" style={{ width: `${props.gauge.pct}%` }} />
      </span>
      <span class="text-muted text-xs">
        <Show when={!props.gauge.no_reading} fallback="No reading · reset unknown">
          <Show when={props.gauge.resets_in} fallback="no reset time yet">
            resets <time datetime={props.gauge.resets_at}>{props.gauge.resets_in}</time>
            {props.gauge.stale ? ` · ${props.gauge.read_ago}` : ""}
          </Show>
        </Show>
      </span>
    </li>
  );
}

function StageList(props: { rows: StageRow[] }) {
  return (
    <ul class={limitList} aria-label="stage share">
      <For each={props.rows}>
        {(row) => (
          <li class={limitItem}>
            <span class="flex items-baseline justify-between gap-2">
              <span class="stage-key" data-stage={row.hue}>
                {row.label}
              </span>
              <b class="tabular-nums">
                {row.pct} <span class="text-muted font-normal">{row.tokens}</span>
              </b>
            </span>
            <span class={["meter", limitMeter]} aria-hidden="true">
              <span
                class="meter-fill"
                data-top={row.top ? "" : undefined}
                style={{ width: `${row.width}%` }}
              />
            </span>
          </li>
        )}
      </For>
    </ul>
  );
}

function Unrecorded(props: { count: number }) {
  return (
    <Show when={props.count}>
      <p class={["mt-3", sub]}>
        {props.count} earlier {props.count === 1 ? "ticket was" : "tickets were"} not recorded with skill
        phases and {props.count === 1 ? "is" : "are"} left out.
      </p>
    </Show>
  );
}

function StageBars(props: { bars: StageBarView[] }) {
  return (
    <ul class="mt-3 grid list-none gap-3 p-0" aria-label="token share by stage">
      <For each={props.bars}>
        {(bar) => (
          <li class="grid grid-cols-[9rem_minmax(0,1fr)] items-center gap-3 text-sm max-[560px]:grid-cols-[minmax(0,1fr)]">
            <span class="min-w-0 truncate" title={bar.label}>
              {bar.label}
            </span>
            <span
              class="flex h-3.5 overflow-hidden rounded-sm bg-surface-2"
              role="img"
              aria-label={bar.rows.map((r) => `${r.label} ${r.pct}, `).join("")}
            >
              <For each={bar.rows}>
                {(r) => <span class="h-full bg-(--stage)" data-stage={r.hue} style={{ width: `${r.width}%` }} />}
              </For>
            </span>
          </li>
        )}
      </For>
    </ul>
  );
}

function Bands(props: { bands: BandView[] }) {
  return (
    <div class="mt-4 grid grid-cols-3 gap-3 max-[560px]:grid-cols-[minmax(0,1fr)]">
      <For each={props.bands}>
        {(b) => (
          <div
            class="flex flex-col gap-0.5 border-l-[3px] py-1 pl-3 data-[band=done]:border-l-s-done data-[band=failed]:border-l-s-failed data-[band=running]:border-l-s-running"
            data-band={b.glyph}
          >
            <span class={sub}>{b.label}</span>
            <b class="text-[20px] tabular-nums tracking-[-0.02em]">
              {b.count} <span class="text-muted font-normal">{b.share}</span>
            </b>
            <span class="text-muted text-sm">
              median {b.tokens} tokens · {b.wall}
            </span>
          </div>
        )}
      </For>
    </div>
  );
}

function Skills(props: { rows: SkillView[]; days: number }) {
  return (
    <Show
      when={props.rows.length > 0}
      fallback={<EmptyState class="mt-3 mb-0">No skills loaded in the last {props.days} days</EmptyState>}
    >
      <Table label="skills" ledger class="mt-3">
          <thead>
            <tr>
              <th scope="col">Skill</th>
              <th scope="col" class="text-right">
                Tickets
              </th>
              <th scope="col" class="text-right">
                Tokens
              </th>
            </tr>
          </thead>
          <tbody>
            <For each={props.rows}>
              {(r) => (
                <tr>
                  <th scope="row" class="w-full max-w-0">
                    <span class="block truncate font-mono" title={r.skill}>
                      {r.skill}
                    </span>
                  </th>
                  <td class="text-right tabular-nums">
                    <span class="inline-flex items-center justify-end gap-2">
                      <span class={ledgerBar} aria-hidden="true">
                        <span class={ledgerFill} style={{ width: `${r.width}%` }} />
                      </span>
                      {r.tickets} <span class="text-muted">{r.pct}</span>
                    </span>
                  </td>
                  <td class="text-right tabular-nums">{r.tokens}</td>
                </tr>
              )}
            </For>
          </tbody>
      </Table>
    </Show>
  );
}

function BarCell(props: { share: number; value: number }) {
  return (
    <td class="text-right tabular-nums">
      <span class="inline-flex items-center justify-end gap-2">
        <span class={[ledgerBar, "hidden sm:block"]} aria-hidden="true">
          <span class={ledgerFill} style={{ width: `${props.share}%` }} />
        </span>
        {props.value}
      </span>
    </td>
  );
}

function Parks(props: { rows: ParkView[]; days: number }) {
  return (
    <section class={pulseCard} aria-labelledby="parks-h">
      <h2 id="parks-h">Why runs parked</h2>
      <p class={sub}>
        Reasons agents handed a ticket back to you, with the tokens those runs spent.
      </p>
      <Show
        when={props.rows.length > 0}
        fallback={<EmptyState class="mt-3 mb-0">No parked runs in the last {props.days} days</EmptyState>}
      >
        <Table label="why runs parked" ledger class="mt-3">
            <thead>
              <tr>
                <th scope="col">Reason</th>
                <th scope="col" class="text-right">
                  Times
                </th>
                <th scope="col" class="text-right">
                  Tokens
                </th>
              </tr>
            </thead>
            <tbody>
              <For each={props.rows}>
                {(r) => (
                  <tr>
                    <th scope="row" class="w-full max-w-0">
                      <span class="block truncate" title={r.example}>
                        {r.reason}
                      </span>
                    </th>
                    <BarCell share={r.share} value={r.times} />
                    <td class="text-right tabular-nums">{r.tokens}</td>
                  </tr>
                )}
              </For>
            </tbody>
        </Table>
      </Show>
    </section>
  );
}

function Jobs(props: { rows: JobView[]; days: number }) {
  return (
    <section class={pulseCard} aria-labelledby="jobs-h">
      <h2 id="jobs-h">Failing jobs</h2>
      <p class={sub}>
        CI checks that failed on a pushed ticket, with the tokens fix runs spent on them.
      </p>
      <Show
        when={props.rows.length > 0}
        fallback={<EmptyState class="mt-3 mb-0">No failing jobs in the last {props.days} days</EmptyState>}
      >
        <Table label="failing jobs" ledger class="mt-3">
            <thead>
              <tr>
                <th scope="col">Job</th>
                <th scope="col" class="text-right">
                  Failures
                </th>
                <th scope="col" class="text-right">
                  Fix tokens
                </th>
              </tr>
            </thead>
            <tbody>
              <For each={props.rows}>
                {(r) => (
                  <tr>
                    <th scope="row" class="w-full max-w-0">
                      <span class="flex min-w-0 items-center gap-2">
                        <span class="truncate font-mono" title={r.name}>
                          {r.name}
                        </span>
                        <Badge variant="outline" class="shrink-0">{r.repo}</Badge>
                      </span>
                    </th>
                    <BarCell share={r.share} value={r.failures} />
                    <td class="text-right tabular-nums">{r.fix_tokens}</td>
                  </tr>
                )}
              </For>
            </tbody>
        </Table>
      </Show>
      <p class={["mt-3", sub]}>
        Rollup checks, such as the repo's insights.rollup_checks (default *-status-check), are left out: they
        fail whenever any job does.
      </p>
    </section>
  );
}

function Hotspots(props: { rows: HotspotView[]; days: number }) {
  return (
    <section class={pulseCard} aria-labelledby="hotspots-h">
      <h2 id="hotspots-h">Conflict hotspots</h2>
      <p class={sub}>
        Paths merge conflicts left unresolved. A repeat is a ticket conflicting again on a path it already
        conflicted on.
      </p>
      <Show
        when={props.rows.length > 0}
        fallback={<EmptyState class="mt-3 mb-0">No conflicts recorded in the last {props.days} days</EmptyState>}
      >
        <Table label="conflict hotspots" class="mt-3">
            <thead>
              <tr>
                <th scope="col">Path</th>
                <th scope="col" class="text-right">
                  Tickets
                </th>
                <th scope="col" class="text-right">
                  Repeats
                </th>
              </tr>
            </thead>
            <tbody>
              <For each={props.rows}>
                {(r) => (
                  <tr>
                    <th scope="row" class="w-full max-w-0">
                      <span class="flex min-w-0 items-center gap-2">
                        <span class="truncate font-mono" title={r.path}>
                          {r.path}
                        </span>
                        <Show when={r.generated}>
                          <Badge variant="outline" class="shrink-0">generated</Badge>
                        </Show>
                      </span>
                    </th>
                    <td class="text-right tabular-nums">
                      <span class="inline-flex items-center justify-end gap-2">
                        <span class="meter hidden w-16 sm:block" aria-hidden="true">
                          <span class="meter-fill" style={{ width: `${r.share}%` }} />
                        </span>
                        {r.tickets}
                      </span>
                    </td>
                    <td class={["text-right tabular-nums", { "text-muted": !r.repeats }]}>
                      {r.repeats || "—"}
                    </td>
                  </tr>
                )}
              </For>
            </tbody>
        </Table>
      </Show>
    </section>
  );
}

function Pairs(props: { rows: PairView[]; days: number }) {
  return (
    <section class={pulseCard} aria-labelledby="stack-h">
      <h2 id="stack-h">Should have been stacked</h2>
      <p class={sub}>
        Tickets in one feature, open at once, that conflicted on the same hand-written path.
      </p>
      <Show
        when={props.rows.length > 0}
        fallback={<EmptyState class="mt-3 mb-0">No pairs in the last {props.days} days</EmptyState>}
      >
        <ul class="mt-3 grid list-none gap-3 p-0">
          <For each={props.rows}>
            {(p) => (
              <li class="grid min-w-0 gap-0.5 text-sm">
                <span>
                  <span class="font-mono" title={p.a}>
                    {p.a_name}
                  </span>{" "}
                  <span class="text-muted">and</span>{" "}
                  <span class="font-mono" title={p.b}>
                    {p.b_name}
                  </span>
                </span>
                <span class="min-w-0 truncate font-mono text-muted" title={p.path}>
                  {p.path}
                </span>
              </li>
            )}
          </For>
        </ul>
      </Show>
    </section>
  );
}

export function Insights() {
  const location = useLocation();
  const navigate = useNavigate();
  const page = useView<InsightsPage>(() => `/insights${location.search}`, "label");
  const days = () => Number.parseInt(page.params.range, 10);
  const selected = () => page.tiles.find((t) => t.Metric === page.cost.Selected);

  const pick = (key: string) => (value: string) => {
    const query = new URLSearchParams(location.search);
    if (value) query.set(key, value);
    else query.delete(key);
    const search = query.toString();
    navigate(search ? `/insights?${search}` : "/insights");
  };

  return (
    <section data-route="insights">
      <Errored fallback={<Alert word="failed">Insights failed to load.</Alert>}>
        <Loading fallback={<Skeleton label="Loading insights" />}>
          <PageBar
            title="Insights"
            sub={page.scope}
            actions={
              <>
                <ScopeSelect
                  label="Repository"
                  all={`All repos (${page.repos.length})`}
                  options={page.repos}
                  onPick={pick("repo")}
                />
                <RangeToggle tabs={page.ranges} onPick={navigate} />
              </>
            }
          />
          <Show when={page.empty}>{(state) => <LaunchConsole state={state()} />}</Show>
          <Show when={!page.empty}>
          <dl class="m-0 mb-4 grid grid-cols-2 gap-3 min-[761px]:grid-cols-4" aria-label="Key figures">
            <For each={page.kpis}>
              {(kpi) => (
                <div class="rounded-lg border border-border-soft bg-surface px-4 py-3">
                  <dt class="text-xs text-muted">{kpi.label}</dt>
                  <dd class="m-0 text-xl font-semibold tabular-nums">{kpi.value}</dd>
                  <dd class="m-0 text-xs text-muted">{kpi.sub}</dd>
                </div>
              )}
            </For>
          </dl>
          <div class="grid items-start gap-4 min-[1100px]:grid-cols-[minmax(0,1fr)_340px]">
            <div class="flex min-w-0 flex-col gap-4">
            <section class={pulseCard} aria-labelledby="week-h">
              <h2 id="week-h">Cost over time</h2>
              <p class={sub}>Median per merged ticket, by week.</p>
              <div class="mt-4">
                <Show
                  when={page.cost.Dots.length > 0}
                  fallback={<EmptyState>No merged tickets in the last {days()} days</EmptyState>}
                >
                  <ChartPanel src={page.week_src} mode="cost" onOpen={navigate} />
                </Show>
              </div>
            </section>
            <section class={pulseCard} aria-labelledby="cost-h">
              <h2 id="cost-h">Per merged ticket</h2>
              <p class={sub}>Median per ticket, from launch to merge.</p>
              <Tiles tiles={page.tiles} label="Metric" selected={page.cost.Selected} />
              <Show when={selected()}>
                <p class="mt-5 mb-0 flex flex-wrap items-baseline gap-2">
                  <b class="text-3xl font-semibold tabular-nums">{selected()?.figure}</b>
                  <span class="text-muted">
                    median {selected()?.label} per ticket
                    <Show when={selected()?.chip}>
                      ,{" "}
                      <span class={pulseChip} data-tone={selected()?.Change?.Tone}>
                        {selected()?.chip}
                      </span>{" "}
                      vs the prior {days()} days
                    </Show>
                  </span>
                </p>
              </Show>
              <div class="mt-4 flex flex-wrap items-center justify-between gap-2">
                <ScopeSelect
                  label="Feature"
                  all="All features"
                  options={page.features}
                  onPick={pick("feature")}
                />
              </div>
              <div class="mt-4">
                <Show
                  when={page.cost.Dots.length > 0}
                  fallback={<EmptyState>No merged tickets in the last {days()} days</EmptyState>}
                >
                  <ChartPanel src={page.chart_src} mode="cost" onOpen={navigate} />
                </Show>
              </div>
            </section>
            <section class={pulseCard} aria-labelledby="rework-h">
              <h2 id="rework-h">Rework</h2>
              <p class={sub}>
                How many pushes merged tickets needed before CI went green, and what the extra pushes cost.
              </p>
              <Tiles tiles={page.rework_view} label="Rework metric" selected={page.rework.Selected} cols={3} />
              <Show
                when={page.rework.Weeks.length > 0}
                fallback={<EmptyState class="mt-4 mb-0">No merged tickets in the last {days()} days</EmptyState>}
              >
                <div class="mt-4">
                  <ChartPanel src={page.rework_src} mode="rework" onOpen={navigate} />
                </div>
                <Bands bands={page.bands} />
              </Show>
            </section>
            </div>
            <aside class="flex min-w-0 flex-col gap-4" aria-label="Limits and stages">
              <section class={pulseCard} aria-labelledby="limits-h">
                <h2 id="limits-h">Limits</h2>
                <ul class={limitList} aria-label="limits">
                  <For each={page.limits}>{(g) => <Limit gauge={g} />}</For>
                </ul>
                <p class={["mt-4", sub]}>
                  Readings come from the usage lines agents write while they run, so a window with no recent
                  run has no reading.
                </p>
              </section>
              <section class={pulseCard} aria-labelledby="stage-share-h">
                <h2 id="stage-share-h">Stage share</h2>
                <p class={sub}>Where a ticket's tokens go, largest stage first.</p>
                <Show
                  when={page.stage_ranked.length > 0}
                  fallback={<EmptyState class="mt-3 mb-0">No recorded tickets in the last {days()} days</EmptyState>}
                >
                  <div class="mt-3">
                    <StageList rows={page.stage_ranked} />
                  </div>
                  <p class={["mt-3", sub]}>{page.stage_source}</p>
                </Show>
                <Unrecorded count={page.stages.Unrecorded} />
              </section>
              <section class={pulseCard} aria-labelledby="bars-h">
            <h2 id="bars-h">Where a ticket's tokens go</h2>
            <p class={sub}>
              Each bar is 100% of the tokens that {page.params.repo ? "feature" : "repo"}'s tickets spent.
            </p>
            <Show
              when={page.stage_bars.length > 0}
              fallback={<EmptyState class="mt-3 mb-0">No recorded tickets in the last {days()} days</EmptyState>}
            >
              <ul class="mt-3 flex list-none flex-wrap gap-x-4 gap-y-2 p-0 text-sm" aria-label="stages">
                <For each={page.stage_flow}>
                  {(s) => (
                    <li
                      class="before:mr-2 before:inline-block before:size-[0.6rem] before:rounded-sm before:bg-(--stage) before:content-['']"
                      data-stage={s.hue}
                    >
                      {s.label}
                    </li>
                  )}
                </For>
              </ul>
              <StageBars bars={page.stage_bars} />
              <p class={["mt-3", sub]}>{page.stage_source}</p>
            </Show>
            <Unrecorded count={page.stages.Unrecorded} />
              </section>
            </aside>
          </div>
          <Show
            when={page.params.repo}
            fallback={<EmptyState class="mt-4 mb-0">Pick a repo above to see its skills.</EmptyState>}
          >
            <section class={[pulseCard, "mt-4"]} aria-labelledby="skills-h">
              <h2 id="skills-h">Skills</h2>
              <p class={sub}>
                Skills these tickets loaded, the share of tickets that loaded each, and the tokens spent in
                them.
              </p>
              <Skills rows={page.skills} days={days()} />
              <Unrecorded count={page.stages.Unrecorded} />
            </section>
          </Show>
          <div class="mt-4 grid grid-cols-1 gap-4">
            <Parks rows={page.parks} days={days()} />
            <Jobs rows={page.jobs} days={days()} />
          </div>
          <div class="mt-4 grid grid-cols-1 gap-4">
            <Hotspots rows={page.hotspots} days={days()} />
            <Pairs rows={page.pairs} days={days()} />
          </div>
          </Show>
        </Loading>
      </Errored>
    </section>
  );
}
