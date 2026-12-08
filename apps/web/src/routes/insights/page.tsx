import { createMemo, Errored, For, Loading, Show } from "solid-js";
import type { JSX } from "@solidjs/web";
import { useLocation, useNavigate } from "@solidjs/router";
import { Kpi } from "@cc/ui/kpi.tsx";
import { KpiStrip } from "@cc/ui/kpi-strip.tsx";
import { Alert } from "@cc/ui/alert.tsx";
import { Card } from "@cc/ui/card.tsx";
import { Chart } from "@cc/ui/chart.tsx";
import { LaunchConsole } from "../../primitives/launch-console.tsx";
import { shortAge } from "../../primitives/clock.ts";
import { Badge } from "@cc/ui/badge.tsx";
import { Select } from "@cc/ui/select.tsx";
import { SectionHead } from "@cc/ui/section-head.tsx";
import { StatusDot } from "@cc/ui/status-dot.tsx";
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
  MergedView,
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
const note = "-mt-1 mb-2 max-w-[70ch] text-sm text-muted";
const box = "rounded-lg bg-raised shadow-[0_0_0_1px_var(--color-border)]";
const panelBox = `${box} px-4 py-3.5`;
const chartBox = `${panelBox} flex flex-col gap-2.5`;
const tableBox = `${box} px-4 pt-1.5 pb-2`;
const flatTable = "rounded-none border-0";
const pulseChip =
  "inline-flex items-center whitespace-nowrap rounded-sm bg-surface-2 px-1.5 py-px font-mono text-[11.5px] tabular-nums text-muted data-[tone=good]:bg-s-done-soft data-[tone=good]:text-[color-mix(in_oklab,var(--color-s-done),var(--color-ink)_28%)] data-[tone=bad]:bg-s-failed-soft data-[tone=bad]:text-[color-mix(in_oklab,var(--color-s-failed),var(--color-ink)_20%)]";
const meterRow = "flex flex-col gap-1.5 text-sm";
const meterLine = "flex items-baseline justify-between gap-2";
const ledgerBar = "h-1.5 w-16 overflow-hidden rounded-sm bg-surface-2";
const ledgerFill = "block h-full bg-chart-1";

function Sec(props: { id: string; title: string; note?: string; count?: number; children?: JSX.Element }) {
  return (
    <section class="min-w-0" aria-labelledby={props.id}>
      <SectionHead title={<span id={props.id}>{props.title}</span>} count={props.count} />
      <Show when={props.note}>
        <p class={note}>{props.note}</p>
      </Show>
      {props.children}
    </section>
  );
}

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
    <div class="min-w-0" data-part="chart-box">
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
    </div>
  );
}

function Controls(props: { children?: JSX.Element }) {
  return (
    <div class="mb-2 overflow-x-auto [scrollbar-width:none]" data-part="ins-ctl">
      <div class="flex w-max items-center gap-2">{props.children}</div>
    </div>
  );
}

function TileToggle(props: { label: string; tiles: TileView[]; selected: string; onPick: (path: string) => void }) {
  return (
    <ToggleGroup
      label={props.label}
      options={props.tiles.map((t) => ({ value: t.path, label: t.label }))}
      value={props.tiles.find((t) => String(t.Metric) === props.selected)?.path ?? ""}
      onChange={props.onPick}
    />
  );
}

function TabToggle(props: { label: string; tabs: ScopeTab[]; onPick: (path: string) => void }) {
  return (
    <ToggleGroup
      label={props.label}
      options={props.tabs.map((t) => ({ value: t.path, label: t.label }))}
      value={props.tabs.find((t) => t.current)?.path ?? ""}
      onChange={props.onPick}
    />
  );
}

function Figure(props: { tile: TileView | undefined; line: string; days: number }) {
  return (
    <Show when={props.tile}>
      {(tile) => (
        <p class="m-0 flex flex-wrap items-baseline gap-x-2.5 gap-y-1 text-muted">
          <b class="text-display font-medium tracking-[-0.02em] text-fg tabular-nums max-phone:text-lg">
            {tile().figure}
          </b>
          <span>{props.line}</span>
          <Show when={tile().chip}>
            <span class="text-sm text-meta">
              <span class={pulseChip} data-tone={tile().Change?.Tone}>
                {tile().chip}
              </span>{" "}
              vs the prior {props.days} days
            </span>
          </Show>
        </p>
      )}
    </Show>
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
    <li class={meterRow}>
      <span class={meterLine}>
        <span>{props.gauge.label}</span>
        <b class="tabular-nums">{props.gauge.no_reading ? "—" : `${props.gauge.pct}%`}</b>
      </span>
      <span
        class="meter"
        role="meter"
        data-stale={props.gauge.stale ? "" : undefined}
        aria-valuenow={props.gauge.no_reading ? undefined : props.gauge.pct}
        aria-valuemin="0"
        aria-valuemax="100"
        aria-label={props.gauge.label}
      >
        <span class="meter-fill" style={{ width: `${props.gauge.pct}%` }} />
      </span>
      <span class="text-meta">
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
    <ul class="m-0 flex list-none flex-col gap-2.5 p-0" aria-label="stage share">
      <For each={props.rows}>
        {(row) => (
          <li class="flex flex-col gap-[5px] text-sm">
            <span class={meterLine}>
              <span class="stage-key" data-stage={row.hue}>
                {row.label}
              </span>
              <b class="tabular-nums">
                {row.pct} <span class="text-muted font-normal">{row.tokens}</span>
              </b>
            </span>
            <span class="meter" aria-hidden="true">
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
    <ul class="m-0 grid list-none gap-3 p-0" aria-label="token share by stage">
      <For each={props.bars}>
        {(bar) => (
          <li class="flex flex-col gap-[5px] text-sm">
            <span class="min-w-0 truncate" title={bar.label}>
              {bar.label}
            </span>
            <span
              class="flex h-2 gap-0.5 overflow-hidden rounded-sm"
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
    <div class="grid grid-cols-3 gap-3 max-phone:grid-cols-[minmax(0,1fr)]">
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
      fallback={<EmptyState class="m-0">No skills loaded in the last {props.days} days</EmptyState>}
    >
      <Table label="skills" ledger class={flatTable}>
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

function Merged(props: { rows: MergedView[]; days: number }) {
  return (
    <Sec id="merged-h" title="Merged tickets" count={props.rows.length}>
      <Card class={tableBox}>
        <Show
          when={props.rows.length > 0}
          fallback={<EmptyState class="m-0 py-3.5">No merged tickets in the last {props.days} days</EmptyState>}
        >
          <Table label="merged tickets" class={flatTable}>
            <thead>
              <tr>
                <th scope="col">Ticket</th>
                <th scope="col">Feature</th>
                <th scope="col">Merged</th>
                <th scope="col" class="text-right">
                  Tokens
                </th>
                <th scope="col" class="text-right">
                  Wall clock
                </th>
                <th scope="col" class="text-right">
                  Pushes
                </th>
              </tr>
            </thead>
            <tbody>
              <For each={props.rows}>
                {(r) => (
                  <tr>
                    <th scope="row">
                      <a
                        class="inline-flex max-w-[420px] items-center gap-2 text-ui font-medium text-fg no-underline hover:[&>span:nth-child(2)]:underline max-phone:min-h-11 max-phone:max-w-60"
                        href={r.href || undefined}
                        data-part="ins-tk"
                      >
                        <StatusDot word="done" title="Merged" />
                        <span class="min-w-0 truncate">{r.title}</span>
                        <span class="font-normal text-meta tabular-nums">{r.ticket}</span>
                      </a>
                    </th>
                    <td class="text-muted">{r.feature}</td>
                    <td class="text-muted">
                      <time datetime={r.merged_at}>{shortAge(r.merged_at)}</time>
                    </td>
                    <td class="text-right tabular-nums">{r.tokens}</td>
                    <td class="text-right tabular-nums">{r.wall}</td>
                    <td class="text-right tabular-nums">{r.pushes}</td>
                  </tr>
                )}
              </For>
            </tbody>
          </Table>
        </Show>
      </Card>
    </Sec>
  );
}

function Parks(props: { rows: ParkView[]; days: number }) {
  return (
    <Sec
      id="parks-h"
      title="Why runs parked"
      note="Reasons agents handed a ticket back to you, with the tokens those runs spent."
    >
      <Card class={tableBox}>
        <Show
          when={props.rows.length > 0}
          fallback={<EmptyState class="m-0 py-3.5">No parked runs in the last {props.days} days</EmptyState>}
        >
          <Table label="why runs parked" ledger class={flatTable}>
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
      </Card>
    </Sec>
  );
}

function Jobs(props: { rows: JobView[]; days: number }) {
  return (
    <Sec
      id="jobs-h"
      title="Failing jobs"
      note="CI checks that failed on a pushed ticket, with the tokens fix runs spent on them."
    >
      <Card class={tableBox}>
        <Show
          when={props.rows.length > 0}
          fallback={<EmptyState class="m-0 py-3.5">No failing jobs in the last {props.days} days</EmptyState>}
        >
          <Table label="failing jobs" ledger class={flatTable}>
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
                        <Badge variant="outline" class="shrink-0">
                          {r.repo}
                        </Badge>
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
      </Card>
    </Sec>
  );
}

function Hotspots(props: { rows: HotspotView[]; days: number }) {
  return (
    <Sec
      id="hotspots-h"
      title="Conflict hotspots"
      note="Paths merge conflicts left unresolved. A repeat is a ticket conflicting again on a path it already conflicted on."
    >
      <Card class={tableBox}>
        <Show
          when={props.rows.length > 0}
          fallback={<EmptyState class="m-0 py-3.5">No conflicts recorded in the last {props.days} days</EmptyState>}
        >
          <Table label="conflict hotspots" class={flatTable}>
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
                          <Badge variant="outline" class="shrink-0">
                            generated
                          </Badge>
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
      </Card>
    </Sec>
  );
}

function Pairs(props: { rows: PairView[]; days: number }) {
  return (
    <Sec
      id="stack-h"
      title="Should have been stacked"
      note="Tickets in one feature, open at once, that conflicted on the same hand-written path."
    >
      <Card class={tableBox}>
        <Show
          when={props.rows.length > 0}
          fallback={<EmptyState class="m-0 py-3.5">No pairs in the last {props.days} days</EmptyState>}
        >
          <ul class="m-0 grid list-none gap-3 p-0 py-2">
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
      </Card>
    </Sec>
  );
}

export function Insights() {
  const location = useLocation();
  const navigate = useNavigate();
  const page = useView<InsightsPage>(() => `/insights${location.search}`, "label");
  const days = () => Number.parseInt(page.params.range, 10);
  const selected = () => page.tiles.find((t) => t.Metric === page.cost.Selected);
  const reworkSelected = () => page.rework_view.find((t) => String(t.Metric) === page.rework.Selected);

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
                <TabToggle label="Range" tabs={page.ranges} onPick={navigate} />
              </>
            }
          />
          <Show when={page.empty}>{(state) => <LaunchConsole state={state()} />}</Show>
          <Show when={!page.empty}>
            <div class="flex flex-col gap-8 max-phone:gap-6">
              <KpiStrip class="max-phone:[--kpi-cols:2]">
                <For each={page.kpis}>{(kpi) => <Kpi label={kpi.label} value={kpi.value} sub={kpi.sub} />}</For>
              </KpiStrip>
              <div class="grid items-start gap-8 min-[1100px]:grid-cols-[minmax(0,1fr)_320px] max-phone:gap-6">
                <div class="flex min-w-0 flex-col gap-8 max-phone:gap-6">
                  <Sec id="week-h" title="Cost over time" note="Median per merged ticket, by week.">
                    <Card class={chartBox}>
                      <Show
                        when={page.cost.Dots.length > 0}
                        fallback={<EmptyState class="m-0">No merged tickets in the last {days()} days</EmptyState>}
                      >
                        <ChartPanel src={page.week_src} mode="cost" onOpen={navigate} />
                      </Show>
                    </Card>
                  </Sec>
                  <Sec id="cost-h" title="Per merged ticket" note="Median per ticket, from launch to merge.">
                    <Controls>
                      <TileToggle label="Metric" tiles={page.tiles} selected={page.cost.Selected} onPick={navigate} />
                      <TabToggle label="Grouping" tabs={page.views} onPick={navigate} />
                      <ScopeSelect
                        label="Feature"
                        all="All features"
                        options={page.features}
                        onPick={pick("feature")}
                      />
                    </Controls>
                    <Card class={chartBox}>
                      <Figure tile={selected()} line={`median ${selected()?.label ?? ""} per ticket`} days={days()} />
                      <Show
                        when={page.cost.Dots.length > 0}
                        fallback={<EmptyState class="m-0">No merged tickets in the last {days()} days</EmptyState>}
                      >
                        <ChartPanel src={page.chart_src} mode="cost" onOpen={navigate} />
                      </Show>
                    </Card>
                  </Sec>
                  <Sec
                    id="rework-h"
                    title="Rework"
                    note="How many pushes merged tickets needed before CI went green, and what the extra pushes cost."
                  >
                    <Controls>
                      <TileToggle
                        label="Rework metric"
                        tiles={page.rework_view}
                        selected={page.rework.Selected}
                        onPick={navigate}
                      />
                    </Controls>
                    <Card class={chartBox}>
                      <Figure tile={reworkSelected()} line={reworkSelected()?.label ?? ""} days={days()} />
                      <Show
                        when={page.rework.Weeks.length > 0}
                        fallback={<EmptyState class="m-0">No merged tickets in the last {days()} days</EmptyState>}
                      >
                        <ChartPanel src={page.rework_src} mode="rework" onOpen={navigate} />
                        <Bands bands={page.bands} />
                      </Show>
                    </Card>
                  </Sec>
                </div>
                <aside class="flex min-w-0 flex-col gap-8 max-phone:gap-6" aria-label="Limits and stages">
                  <section class={panelBox} aria-labelledby="limits-h">
                    <div class="mb-2.5 flex items-baseline gap-2">
                      <h3 id="limits-h" class="m-0 text-ui font-semibold">
                        Limits
                      </h3>
                    </div>
                    <ul class="m-0 flex list-none flex-col gap-3 p-0" aria-label="limits">
                      <For each={page.limits}>{(g) => <Limit gauge={g} />}</For>
                    </ul>
                    <p class={["mt-3", sub]}>
                      Readings come from the usage lines agents write while they run, so a window with no recent run
                      has no reading.
                    </p>
                  </section>
                  <Sec id="stage-share-h" title="Where a ticket's tokens go" note="Share of tokens by stage, largest first.">
                    <Card class={panelBox}>
                      <Show
                        when={page.stage_ranked.length > 0}
                        fallback={<EmptyState class="m-0">No recorded tickets in the last {days()} days</EmptyState>}
                      >
                        <StageList rows={page.stage_ranked} />
                        <Show when={page.stage_bars.length > 0}>
                          <p class="mt-4 mb-2 border-t border-border-soft pt-3 text-sm font-medium text-muted">
                            {page.params.repo ? "By feature" : "By repo"}
                          </p>
                          <StageBars bars={page.stage_bars} />
                        </Show>
                        <p class={["mt-3", sub]}>{page.stage_source}</p>
                      </Show>
                      <Unrecorded count={page.stages.Unrecorded} />
                    </Card>
                  </Sec>
                </aside>
              </div>
              <Show
                when={page.params.repo}
                fallback={<EmptyState class="m-0">Pick a repo above to see its skills.</EmptyState>}
              >
                <Sec
                  id="skills-h"
                  title="Skills"
                  note="Skills these tickets loaded, the share of tickets that loaded each, and the tokens spent in them."
                >
                  <Card class={tableBox}>
                    <Skills rows={page.skills} days={days()} />
                    <Unrecorded count={page.stages.Unrecorded} />
                  </Card>
                </Sec>
              </Show>
              <Merged rows={page.merged} days={days()} />
              <div class="grid grid-cols-2 items-start gap-8 max-phone:grid-cols-1 max-phone:gap-6">
                <Parks rows={page.parks} days={days()} />
                <Jobs rows={page.jobs} days={days()} />
                <Hotspots rows={page.hotspots} days={days()} />
                <Pairs rows={page.pairs} days={days()} />
              </div>
            </div>
          </Show>
        </Loading>
      </Errored>
    </section>
  );
}
