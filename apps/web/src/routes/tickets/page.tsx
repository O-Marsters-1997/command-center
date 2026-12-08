import { createEffect, createMemo, createSignal, Errored, For, Loading, Show } from "solid-js";
import { useLocation } from "@solidjs/router";
import { Alert } from "@cc/ui/alert.tsx";
import { LaunchLink } from "../../components/layout/launch-link.tsx";
import { Avatar } from "@cc/ui/avatar.tsx";
import { Badge } from "@cc/ui/badge.tsx";
import { Button, button } from "@cc/ui/button.tsx";
import { Checkbox } from "@cc/ui/checkbox.tsx";
import { Dialog } from "@cc/ui/dialog.tsx";
import { EmptyState } from "@cc/ui/empty-state.tsx";
import { PageBar } from "@cc/ui/page-header.tsx";
import { SearchInput } from "@cc/ui/search-input.tsx";
import { Skeleton } from "@cc/ui/skeleton.tsx";
import { StatusDot } from "@cc/ui/status-dot.tsx";
import { TabLinks } from "@cc/ui/tabs.tsx";
import { ToggleGroup } from "@cc/ui/toggle-group.tsx";
import type { Board, Confirm, FilterTab, LaunchPreviewView, Row, VerbButton } from "@cc/wire/view.ts";
import { fetchLaunchPreview, postVerb } from "../../api/actions.ts";
import { useView } from "../../api/views.ts";
import { launchHref, withAll, without } from "../../lib/select.ts";
import { sectionCount } from "../../lib/page-styles.ts";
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

function spend(row: Row) {
  if (row.elapsed) return row.elapsed;
  if (row.spend_pct_week > 0) return `${row.spend_pct_week.toFixed(2)}% week`;
  return row.spend_tokens ? `${row.spend_tokens} tok` : "";
}

function RowOwner(props: { row: Row }) {
  return (
    <span class="grid min-w-0">
      <span class="flex min-w-0 items-center gap-1">
        <Show when={props.row.project}>
          <Avatar initial={props.row.project.charAt(0).toUpperCase()} title={props.row.project} />
        </Show>
        <span class="truncate">{props.row.feature_title}</span>
      </span>
      <span class="truncate text-meta">{props.row.repo}</span>
    </span>
  );
}

function TicketRow(props: {
  row: Row;
  order: string[];
  onVerb: (row: Row, verb: VerbButton) => void;
}) {
  let shift = false;
  const verbs = () => props.row.buttons.filter((b) => b.available && !b.pending);
  return (
    <div
      class="flex items-stretch hover:bg-surface-2 data-[cursor]:shadow-[inset_2px_0_0_var(--color-accent)] data-[selected]:bg-accent-soft"
      data-row=""
      data-url={props.row.url}
      data-selectable={props.row.selectable ? "" : undefined}
      data-selected={selected().includes(props.row.url) ? "" : undefined}
      data-cursor={cursor() === props.row.url ? "" : undefined}
    >
      <Show
        when={props.row.selectable}
        fallback={<span class="w-8 shrink-0 border-b border-border-soft" aria-hidden="true" />}
      >
        <div
          class="flex w-8 shrink-0 items-center justify-center border-b border-border-soft"
          data-armed={props.row.armed ? "" : undefined}
          onClick={(e) => (shift = e.shiftKey)}
        >
          <Checkbox
            hideLabel
            label={`select ${props.row.ref}`}
            checked={selected().includes(props.row.url)}
            onChange={(on) => choose(props.row.url, on, shift ? props.order : undefined)}
          />
        </div>
      </Show>
      <a
        class="min-w-0 flex-1 grid min-h-[46px] grid-cols-[auto_minmax(0,1fr)_auto] items-center gap-x-3 gap-y-1 border-b border-border-soft px-2 py-1 text-inherit no-underline hover:bg-surface-2 md:grid-cols-[auto_4rem_minmax(0,1fr)_11rem_3.5rem_3.5rem_3rem_5rem]"
        href={props.row.session_path}
        data-ref={props.row.ref}
      >
        <StatusDot word={props.row.glyph} pulse={props.row.alive} title={props.row.label} />
        <span class="hidden font-mono text-xs text-meta md:inline">{props.row.ref}</span>
        <span class="grid min-w-0">
          <b class="truncate text-sm font-medium">{props.row.title || "untitled"}</b>
          <span class="truncate text-xs text-muted">
            <Show when={props.row.protected.length > 0}>
              <Badge variant="warning">protected</Badge>{" "}
            </Show>
            <b class="font-medium text-fg-2">{props.row.label}</b>
            <Show when={!props.row.queued && props.row.detail}> {props.row.detail}</Show>
            <Show when={props.row.locked_behind > 0}>
              {" "}
              <b class="text-fg-2">
                Locks {props.row.locked_behind} {plural(props.row.locked_behind, "ticket", "tickets")}.
              </b>
            </Show>
          </span>
        </span>
        <span class="hidden truncate text-xs text-fg-2 md:block">
          <RowOwner row={props.row} />
        </span>
        <span class="hidden font-mono text-xs md:inline">
          <Show when={props.row.checks_total}>
            {props.row.checks_passed}/{props.row.checks_total}
          </Show>
        </span>
        <span class="hidden font-mono text-xs md:inline">
          <Show when={props.row.pr_number}>#{props.row.pr_number}</Show>
        </span>
        <span class="hidden font-mono text-xs text-fg-2 md:inline">{props.row.in_stage_age}</span>
        <span class="justify-self-end font-mono text-xs text-fg-2">{spend(props.row)}</span>
      </a>
      <Show when={verbs().length > 0}>
        <div
          class="flex shrink-0 items-center gap-1 border-b border-border-soft py-1 pr-2"
          role="group"
          aria-label={`${props.row.ref} actions`}
        >
          <For each={verbs()}>
            {(verb) => (
              <Button small onClick={() => props.onVerb(props.row, verb)}>
                {verb.label}
              </Button>
            )}
          </For>
        </div>
      </Show>
    </div>
  );
}

function BucketSection(props: {
  bucket: Bucket;
  order: string[];
  onVerb: (row: Row, verb: VerbButton) => void;
}) {
  const id = () => `section-${props.bucket.key}`;
  const urls = () => props.bucket.rows.filter((r) => r.selectable).map((r) => r.url);
  return (
    <section data-section={props.bucket.key} aria-labelledby={id()}>
      <h2
        id={id()}
        class="flex h-[34px] items-center gap-2 border-b border-border-soft px-2 text-sm font-medium text-fg-2"
      >
        {props.bucket.title} <span class={sectionCount}>{props.bucket.rows.length}</span>
        <Show when={urls().length > 0}>
          <span class="ml-auto flex gap-2 text-xs font-normal">
            <Button small onClick={() => setSelected(withAll(selected(), urls()))}>
              Select all
            </Button>
            <Button small onClick={() => setSelected(without(selected(), urls()))}>
              Clear
            </Button>
          </span>
        </Show>
      </h2>
      <For each={props.bucket.rows}>
        {(row) => <TicketRow row={row} order={props.order} onVerb={props.onVerb} />}
      </For>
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
        title="All tickets"
        sub={
          <>
            {props.board.open_count} open across {props.board.feature_count}{" "}
            {plural(props.board.feature_count, "feature", "features")} in {props.board.project_count}{" "}
            {plural(props.board.project_count, "project", "projects")}.
          </>
        }
        actions={
          <Show when={!props.board.launch_in_page}>
            <LaunchLink />
          </Show>
        }
        tabs={<TabLinks label="ticket filters" links={filterLinks(props.board.tabs)} />}
      />
      <Show when={!props.board.launch_in_page}>
        <Show
          when={props.board.done}
          fallback={
            <div class="mb-3 flex flex-wrap items-center gap-3">
              <SearchInput
                aria-label="search tickets"
                placeholder="Search tickets"
                value={query()}
                onInput={(e) => setQuery(e.currentTarget.value)}
              />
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
      <div id="board">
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
