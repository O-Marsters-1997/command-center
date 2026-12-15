import { For, Show } from "solid-js";
import { useLocation, useNavigate } from "@solidjs/router";
import { Icon } from "@cc/ui/icon.tsx";
import { LedgerRow } from "@cc/ui/ledger-row.tsx";
import { button } from "@cc/ui/button.tsx";
import { SearchInput } from "@cc/ui/search-input.tsx";
import { Select } from "@cc/ui/select.tsx";
import { StatusDot } from "@cc/ui/status-dot.tsx";
import { ToggleGroup } from "@cc/ui/toggle-group.tsx";
import type { DoneLink, DoneTab } from "@cc/wire/view.ts";
import { searchedPath } from "../../lib/done.ts";
import { shortAge } from "../../primitives/clock.ts";

const current = (tabs: DoneTab["ranges"]) => tabs.find((t) => t.current)?.path ?? "";

export function DoneFilters(props: { done: DoneTab }) {
  const navigate = useNavigate();
  const location = useLocation();
  const search = (q: string) => navigate(searchedPath(location.pathname, location.search, q));
  return (
    <div class="mb-3 flex flex-wrap items-center gap-3" data-component="done-filters">
      <SearchInput
        aria-label="search done tickets"
        placeholder="Search tickets"
        value={new URLSearchParams(location.search).get("q") ?? ""}
        onKeyDown={(e) => {
          if (e.key === "Enter") search(e.currentTarget.value.trim());
        }}
      />
      <Select
        label="feature"
        value={current(props.done.features)}
        options={props.done.features.map((f) => ({ value: f.path, label: f.label }))}
        onChange={(path) => navigate(path)}
      />
      <ToggleGroup
        label="settled within"
        value={current(props.done.ranges)}
        options={props.done.ranges.map((r) => ({ value: r.path, label: r.label }))}
        onChange={(path) => navigate(path)}
      />
    </div>
  );
}

export function DoneList(props: { done: DoneTab }) {
  return (
    <section aria-label="done tickets" data-component="done-list">
      <p class="mb-2 text-sm text-fg-2" data-done-summary="">
        {props.done.summary}
      </p>
      <For each={props.done.rows} keyed={(row) => row.ref}>
        {(row) => <LedgerRow row={row()} age={shortAge(row().age.stamp)} />}
      </For>
      <nav class="flex items-center justify-end gap-2 py-3 text-sm text-muted" aria-label="pages">
        <span>{props.done.pager.line}</span>
        <Pager label="Newer" path={props.done.pager.newer} />
        <Pager label="Older" path={props.done.pager.older} />
      </nav>
    </section>
  );
}

function Pager(props: { label: string; path: string }) {
  return (
    <Show
      when={props.path}
      fallback={
        <span class={button({ small: true })} aria-disabled="true">
          {props.label}
        </span>
      }
    >
      <a class={button({ small: true })} href={props.path}>
        {props.label}
      </a>
    </Show>
  );
}

export function DoneLinkRow(props: { link: DoneLink }) {
  return (
    <a
      class="mt-4 flex items-center gap-3 rounded-sm border border-border-soft px-3 py-2 text-inherit no-underline hover:bg-surface-2"
      href={props.link.path}
      data-done-link=""
      data-component="done-link-row"
    >
      <StatusDot word="done" />
      <span class="grid min-w-0 flex-1">
        <b class="text-sm font-medium">{props.link.title}</b>
        <span class="truncate text-xs text-muted">{props.link.meta}</span>
      </span>
      <Icon name="chev" class="size-3 text-meta" />
    </a>
  );
}
