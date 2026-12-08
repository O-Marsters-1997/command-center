import { createEffect, createMemo, createSignal, Errored, For, Loading, Show } from "solid-js";
import { useLocation } from "@solidjs/router";
import { Alert } from "@cc/ui/alert.tsx";
import { LaunchLink } from "../../components/layout/launch-link.tsx";
import { Badge } from "@cc/ui/badge.tsx";
import { Button, button } from "@cc/ui/button.tsx";
import { Checkbox } from "@cc/ui/checkbox.tsx";
import { Dialog } from "@cc/ui/dialog.tsx";
import { EmptyState } from "@cc/ui/empty-state.tsx";
import { PageBar } from "@cc/ui/page-header.tsx";
import { PRChip } from "@cc/ui/pr-chip.tsx";
import { SearchInput } from "@cc/ui/search-input.tsx";
import { SectionHead } from "@cc/ui/section-head.tsx";
import { Skeleton } from "@cc/ui/skeleton.tsx";
import { StatusDot } from "@cc/ui/status-dot.tsx";
import { TabLinks } from "@cc/ui/tabs.tsx";
import { ToggleGroup } from "@cc/ui/toggle-group.tsx";
import type { Board, Confirm, FilterTab, LaunchPreviewView, Row, VerbButton } from "@cc/wire/view.ts";
import { fetchLaunchPreview, postVerb } from "../../api/actions.ts";
import { useView } from "../../api/views.ts";
import { launchHref, withAll, without } from "../../lib/select.ts";
import { LaunchConsole } from "../../primitives/launch-console.tsx";
import { choose, cursor, selected, setSelected } from "../../primitives/select-store.ts";
import { DoneFilters, DoneLinkRow, DoneList } from "./done.tsx";

type Bucket = { key: string; title: string; rows: Row[] };
type Pending = { ticket: string; verb: string; confirm: Confirm };

const plural = (n: number, one: string, many: string) => (n === 1 ? one : many);

const filterLinks = (tabs: FilterTab[]) =>
  tabs.map((tab) => ({ href: tab.path, label: tab.title, count: tab.count, current: tab.current }));

const groupOptions = [
  { value: "state", label: "State" },
  { value: "feature", label: "Feature" },
];

const haystack = (row: Row) => `${row.ref} ${row.title} ${row.feature_title} ${row.repo}`.toLowerCase();

function TicketRow(props: {
  row: Row;
  order: string[];
  onVerb: (row: Row, verb: VerbButton) => void;
}) {
  let shift = false;
  const verbs = () => props.row.buttons.filter((b) => b.available && !b.pending);
  return (
    <div
      class="grid min-h-[52px] grid-cols-[16px_14px_minmax(0,1fr)_176px_64px_40px_224px] items-center gap-x-3 py-2 pr-3.5 pl-2.5 transition-colors duration-(--motion-fast) ease-(--ease-out) hover:bg-hover data-[cursor]:shadow-[inset_2px_0_0_var(--color-accent)] data-[selected]:bg-accent-soft max-[1100px]:grid-cols-[16px_14px_minmax(0,1fr)_148px_40px_auto] max-phone:grid-cols-[14px_minmax(0,1fr)_auto] max-phone:items-start max-phone:gap-y-1.5 max-phone:p-3 max-phone:[grid-template-areas:'g_main_age''g_where_pr''verbs_verbs_verbs']"
      data-row=""
      data-url={props.row.url}
      data-selectable={props.row.selectable ? "" : undefined}
      data-selected={selected().includes(props.row.url) ? "" : undefined}
      data-cursor={cursor() === props.row.url ? "" : undefined}
    >
      <span
        class="grid place-items-center max-phone:hidden"
        data-armed={props.row.armed ? "" : undefined}
        onClick={(e) => (shift = e.shiftKey)}
      >
        <Show when={props.row.selectable}>
          <Checkbox
            hideLabel
            label={`select ${props.row.ref}`}
            checked={selected().includes(props.row.url)}
            onChange={(on) => choose(props.row.url, on, shift ? props.order : undefined)}
          />
        </Show>
      </span>
      <span class="flex max-phone:h-5 max-phone:[grid-area:g]">
        <StatusDot word={props.row.glyph} pulse={props.row.alive} title={props.row.label} />
      </span>
      <div data-part="main" class="flex min-w-0 flex-col gap-0.5 max-phone:[grid-area:main]">
        <div class="flex min-w-0 items-baseline gap-2">
          <a
            class="min-w-0 truncate font-medium text-fg no-underline hover:underline hover:decoration-border-strong hover:underline-offset-[3px]"
            href={props.row.session_path}
            data-ref={props.row.ref}
          >
            {props.row.title || "untitled"}
          </a>
          <span class="flex-none text-sm text-meta tabular-nums">{props.row.ref}</span>
        </div>
        <div class="flex min-w-0 gap-1.5 text-sm whitespace-nowrap text-muted">
          <b class="flex-none font-medium text-fg-2">{props.row.label}</b>
          <span class="min-w-0 truncate">
            <Show when={props.row.protected.length > 0}>
              <Badge variant="warning">protected</Badge>{" "}
            </Show>
            <Show when={!props.row.queued && props.row.detail}>{props.row.detail}</Show>
            <Show when={props.row.locked_behind > 0}>
              {" "}
              <b class="text-fg-2">
                Locks {props.row.locked_behind} {plural(props.row.locked_behind, "ticket", "tickets")}.
              </b>
            </Show>
          </span>
        </div>
      </div>
      <div class="flex min-w-0 flex-col gap-0.5 text-sm text-meta max-phone:flex-row max-phone:gap-1.5 max-phone:[grid-area:where]">
        <span class="truncate text-fg-2">{props.row.feature_title}</span>
        <span class="truncate">{props.row.repo}</span>
      </div>
      <span class="max-[1100px]:min-[640px]:hidden max-phone:[grid-area:pr]">
        <Show when={props.row.pr_number && props.row.pr_url}>
          <PRChip href={props.row.pr_url} label={`#${props.row.pr_number}`} />
        </Show>
      </span>
      <span class="text-right text-sm whitespace-nowrap text-meta tabular-nums max-phone:leading-5 max-phone:[grid-area:age]">
        <span class="sr-only">Updated </span>
        {props.row.in_stage_age}
      </span>
      <div data-part="verbs" class="flex justify-end gap-1.5 max-phone:[grid-area:verbs] max-phone:justify-stretch max-phone:empty:hidden [&>*]:max-phone:flex-1" role="group" aria-label={`${props.row.ref} actions`}>
        <For each={verbs()}>
          {(verb) => (
            <Button small onClick={() => props.onVerb(props.row, verb)}>
              {verb.label}
            </Button>
          )}
        </For>
      </div>
    </div>
  );
}

function BucketSection(props: {
  bucket: Bucket;
  order: string[];
  onVerb: (row: Row, verb: VerbButton) => void;
}) {
  const urls = () => props.bucket.rows.filter((r) => r.selectable).map((r) => r.url);
  return (
    <section data-section={props.bucket.key} aria-label={props.bucket.title}>
      <SectionHead
        title={props.bucket.title}
        count={props.bucket.rows.length}
        aside={
          <Show when={urls().length > 0}>
            <Button small onClick={() => setSelected(withAll(selected(), urls()))}>
              Select all
            </Button>
            <Button small onClick={() => setSelected(without(selected(), urls()))}>
              Clear
            </Button>
          </Show>
        }
      />
      <div class="overflow-hidden rounded-lg bg-surface shadow-raised [&>*+*]:border-t [&>*+*]:border-border-soft">
        <For each={props.bucket.rows}>
          {(row) => <TicketRow row={row} order={props.order} onVerb={props.onVerb} />}
        </For>
      </div>
    </section>
  );
}

function SelectBar(props: { picks: string[] }) {
  const [preview, setPreview] = createSignal<LaunchPreviewView | undefined>(undefined, { name: "bulk-preview" });
  let seq = 0;
  createEffect(
    () => [...props.picks],
    (picks) => {
      const mine = ++seq;
      if (picks.length === 0) return;
      void fetchLaunchPreview(picks)
        .then((p) => {
          if (mine === seq) setPreview(p);
        })
        .catch(() => undefined);
    },
    { name: "bulk-preview-fetch" },
  );
  return (
    <div
      id="select-bar"
      role="region"
      aria-label="selection"
      class="fixed inset-x-0 bottom-4 z-20 mx-auto flex w-fit max-w-[calc(100%-2rem)] flex-wrap items-center gap-3 rounded-lg border border-accent-line bg-surface px-4 py-2 shadow-lg"
    >
      <span class="text-sm" aria-live="polite">
        {preview()?.summary}
      </span>
      <Show when={preview()?.warn}>
        <span class="text-xs text-muted">{preview()?.warn}</span>
      </Show>
      <Button small onClick={() => setSelected([])}>
        Clear
      </Button>
      <a class={button({ variant: "primary", small: true })} href={launchHref(props.picks)} data-select-launch="">
        {preview()?.button ?? "Launch"}
      </a>
    </div>
  );
}

function Content(props: { board: Board }) {
  const [groupBy, setGroupBy] = createSignal("state", { name: "tickets-group-by" });
  const [query, setQuery] = createSignal("", { name: "tickets-query" });
  const [confirming, setConfirming] = createSignal<Pending | null>(null, { name: "tickets-confirming" });
  const [failure, setFailure] = createSignal("", { name: "tickets-verb-failure" });

  const buckets = createMemo(
    (): Bucket[] => {
      const q = query().trim().toLowerCase();
      const kept = props.board.sections
        .map((s) => ({ key: s.key as string, title: s.title, rows: s.rows.filter((r) => !q || haystack(r).includes(q)) }))
        .filter((s) => s.rows.length > 0);
      if (groupBy() === "state") return kept;
      const byFeature = new Map<string, Bucket>();
      for (const row of kept.flatMap((s) => s.rows)) {
        const bucket = byFeature.get(row.feature) ?? {
          key: row.feature,
          title: row.feature_title || row.feature || "No feature",
          rows: [],
        };
        bucket.rows.push(row);
        byFeature.set(row.feature, bucket);
      }
      return [...byFeature.values()];
    },
    { name: "tickets-buckets" },
  );
  const order = createMemo(() => buckets().flatMap((b) => b.rows.filter((r) => r.selectable).map((r) => r.url)), {
    name: "tickets-order",
  });
  const picks = createMemo(
    () => {
      const visible = new Set(order());
      return selected().filter((url) => visible.has(url));
    },
    { name: "tickets-picks" },
  );

  const run = async (ticket: string, verb: string) => {
    try {
      await postVerb({ ticket, verb, from: "board" });
      setFailure("");
    } catch (err) {
      setFailure(err instanceof Error ? err.message : String(err));
    }
  };
  const onVerb = (row: Row, button: VerbButton) => {
    const confirm = button.confirm;
    if (confirm) setConfirming({ ticket: row.url, verb: button.verb, confirm });
    else void run(row.url, button.verb);
  };

  return (
    <>
      <PageBar
        title="Tickets"
        sub={
          <>
            {props.board.open_count} open across {props.board.feature_count}{" "}
            {plural(props.board.feature_count, "feature", "features")}
          </>
        }
        actions={
          <Show when={!props.board.launch_in_page}>
            <LaunchLink />
          </Show>
        }
        tabs={<TabLinks label="ticket filters" links={filterLinks(props.board.tabs)} />}
      />
      <div class="flex flex-col gap-6 pt-1">
        <Show when={!props.board.launch_in_page}>
          <Show
            when={props.board.done}
            fallback={
              <div data-part="toolbar" class="flex flex-wrap items-center gap-2">
                <div class="w-80 max-phone:w-full">
                  <SearchInput
                    aria-label="search tickets"
                    placeholder="Filter by title, ref, feature or repo"
                    shortcut="/"
                    data-key="/"
                    value={query()}
                    onInput={(e) => setQuery(e.currentTarget.value)}
                  />
                </div>
                <span class="flex-1" />
                <span class="text-sm text-meta max-phone:hidden">Group by</span>
                <ToggleGroup label="group by" options={groupOptions} value={groupBy()} onChange={setGroupBy} />
              </div>
            }
          >
            {(done) => <DoneFilters done={done()} />}
          </Show>
        </Show>
        <Show when={failure()}>
          <Alert word="failed">{failure()}</Alert>
        </Show>
        <div id="board" class="flex flex-col gap-6">
          <Show
            when={props.board.empty}
            fallback={
              <Show
                when={props.board.done}
                fallback={
                  <>
                    <For
                      each={buckets()}
                      keyed={(bucket) => bucket.key}
                      fallback={
                        <EmptyState class="px-2 py-3 text-sm">
                          {props.board.ticket_count === 0 && props.board.repo_scope
                            ? "No tickets in this repo yet"
                            : "No tickets match this view."}
                        </EmptyState>
                      }
                    >
                      {(bucket) => <BucketSection bucket={bucket()} order={order()} onVerb={onVerb} />}
                    </For>
                    <Show when={props.board.done_link}>{(link) => <DoneLinkRow link={link()} />}</Show>
                  </>
                }
              >
                {(done) => <DoneList done={done()} />}
              </Show>
            }
          >
            {(state) => <LaunchConsole state={state()} />}
          </Show>
        </div>
      </div>
      <Show when={picks().length > 0}>
        <SelectBar picks={picks()} />
      </Show>
      <Dialog open={confirming() !== null} title={confirming()?.confirm.title ?? "Confirm"} onClose={() => setConfirming(null)}>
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
        <div class="mt-4 flex justify-end gap-2">
          <Button variant="ghost" onClick={() => setConfirming(null)}>
            Cancel
          </Button>
          <Button
            variant="danger"
            onClick={() => {
              const pending = confirming();
              setConfirming(null);
              if (pending) void run(pending.ticket, pending.verb);
            }}
          >
            {confirming()?.confirm.action ?? "Confirm"}
          </Button>
        </div>
      </Dialog>
    </>
  );
}

export default function Tickets() {
  const location = useLocation();
  const board = useView<Board>(() => `/tickets${location.search}`, "url");

  return (
    <section data-route="tickets">
      <Errored fallback={<Alert word="failed">Tickets failed to load.</Alert>}>
        <Loading fallback={<Skeleton label="Loading tickets" />}>
          <Content board={board} />
        </Loading>
      </Errored>
    </section>
  );
}
