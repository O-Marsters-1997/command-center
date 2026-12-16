import { createSignal, For, Show } from "solid-js";
import { Button } from "@cc/ui/button.tsx";
import { EmptyState } from "@cc/ui/empty-state.tsx";
import { Icon, type IconName } from "@cc/ui/icon.tsx";
import { iconButton } from "@cc/ui/icon-button.tsx";
import { SearchInput } from "@cc/ui/search-input.tsx";
import { SectionHead } from "@cc/ui/section-head.tsx";
import { Input } from "@cc/ui/input.tsx";
import { Progress } from "@cc/ui/progress.tsx";
import { Select } from "@cc/ui/select.tsx";
import { Toast } from "@cc/ui/toast.tsx";
import type {
  SettingRow as Row,
  SettingsCopy,
  SettingsGroup as Group,
  SettingsPage,
  SettingsSection,
  SettingWrite,
} from "@cc/wire/view.ts";
import { saveSetting } from "../../api/actions.ts";
import { ViewBoundary } from "../../components/layout/view-boundary.tsx";
import { useView } from "../../api/views.ts";

const matches = (row: Row, q: string) =>
  [row.label, row.help, ...row.keywords].some((s) => s.toLowerCase().includes(q.toLowerCase()));

type Write = (w: SettingWrite) => void;

function SettingRow(props: { row: Row; copy: SettingsCopy; onWrite: Write }) {
  const id = () => `st-${props.row.key.replace(/[^a-z0-9]+/gi, "-")}`;
  const [shown, setShown] = createSignal<number | undefined>(undefined, { name: "setting-shown" });
  const label = () => {
    const n = shown() ?? props.row.number ?? 0;
    return n === 0 && props.row.off ? props.row.off : `${n}${props.row.unit}`;
  };
  return (
    <div
      data-component="SettingRow"
      data-control={props.row.control}
      data-source={props.row.source}
      class="relative flex min-h-15 items-center gap-6 px-5 py-3 not-first:before:absolute not-first:before:inset-x-5 not-first:before:top-0 not-first:before:h-px not-first:before:bg-border-soft max-phone:flex-wrap max-phone:gap-x-4 max-phone:gap-y-2.5 max-phone:px-4 max-phone:not-first:before:inset-x-4"
    >
      <span class="flex min-w-0 flex-1 flex-col gap-0.5">
        <span id={`${id()}-l`} class="text-ui text-fg">
          {props.row.label}
        </span>
        <Show when={props.row.help}>
          <span class="text-[13px] leading-snug text-pretty text-muted">{props.row.help}</span>
        </Show>
        <Show when={props.row.can_reset}>
          <span class="text-[13px] leading-snug text-muted">
            {props.copy.gives} {props.row.default}
          </span>
        </Show>
      </span>
      <Show
        when={props.row.source === "owner"}
        fallback={
          <Show
            when={props.row.pct !== null}
            fallback={
              <span
                class={["max-w-[45%] flex-none truncate text-ui text-muted", { "font-mono": props.row.mono }]}
                aria-labelledby={`${id()}-l`}
                title={props.row.text}
              >
                {props.row.text}
              </span>
            }
          >
            <span class="flex items-center gap-3">
              <Progress
                class="rounded-[3px] [--glyph:var(--color-fg-2)] [--meter-h:6px] [--meter-w:10rem]"
                label={props.row.label}
                percent={props.row.pct ?? 0}
              />
              <span class="min-w-[4ch] text-right text-ui text-fg tabular-nums">{props.row.pct}%</span>
            </span>
          </Show>
        }
      >
        <span class="flex items-center gap-2">
          <Show
            when={props.row.slider}
            fallback={
              <Show
                when={props.row.control === "select"}
                fallback={
                  <Input
                    class="w-20 text-right tabular-nums"
                    aria-label={props.row.label}
                    value={props.row.text}
                    onChange={(e) => props.onWrite({ key: props.row.key, value: e.currentTarget.value, reset: false })}
                  />
                }
              >
                <Select
                  label={props.row.label}
                  options={props.row.options.map((o) => ({ value: o, label: o }))}
                  value={props.row.text}
                  onChange={(value) => props.onWrite({ key: props.row.key, value, reset: false })}
                />
              </Show>
            }
          >
            <Input
              type="range"
              class="w-40"
              aria-label={props.row.label}
              min={props.row.min}
              max={props.row.max}
              value={props.row.text}
              onInput={(e) => setShown(Number(e.currentTarget.value))}
              onChange={(e) => props.onWrite({ key: props.row.key, value: e.currentTarget.value, reset: false })}
            />
            <span class="w-10 text-right text-ui text-fg-2">{label()}</span>
          </Show>
          <Show when={props.row.can_reset}>
            <Button
              type="button"
              onClick={() => props.onWrite({ key: props.row.key, value: "", reset: true })}
            >
              {props.copy.reset}
            </Button>
          </Show>
        </span>
      </Show>
    </div>
  );
}

function SettingsGroup(props: { group: Group; rows: Row[]; copy: SettingsCopy; onWrite: Write }) {
  return (
    <section data-component="SettingsGroup" data-part="st-group">
      <SectionHead class="mb-3 ml-0.5" title={props.group.title} />
      <div data-part="st-card" class="flex flex-col overflow-hidden rounded-lg bg-raised shadow-hairline-inset">
        <For each={props.rows}>{(row) => <SettingRow row={row} copy={props.copy} onWrite={props.onWrite} />}</For>
      </div>
    </section>
  );
}

export default function Settings(props: { search: string; onGo: (search: string) => void; onLeave: () => void }) {
  const page = useView<SettingsPage>(() => "/settings", "key");
  const params = () => new URLSearchParams(props.search);
  const q = () => params().get("q") ?? "";
  const sections = (): SettingsSection[] => page.nav.flatMap((g) => g.sections);
  const current = () => sections().find((s) => s.id === params().get("section")) ?? sections()[0];
  const go = (next: { section?: string; q?: string }) => {
    const query = new URLSearchParams();
    if (next.section) query.set("section", next.section);
    if (next.q) query.set("q", next.q);
    const search = query.toString();
    props.onGo(search ? `?${search}` : "");
  };
  const screen = () => (!params().has("section") && !q() ? "nav" : "page");
  const leave = (e: MouseEvent) => {
    e.preventDefault();
    props.onLeave();
  };
  const hits = () =>
    sections()
      .map((s) => ({
        s,
        groups: s.groups
          .map((g) => ({ g, rows: g.rows.filter((r) => matches(r, q())) }))
          .filter((x) => x.rows.length),
      }))
      .filter((x) => x.groups.length);
  const [toast, setToast] = createSignal<{ text: string; undo?: SettingWrite } | undefined>(undefined, { name: "setting-toast" });
  const run = async (w: SettingWrite, undone: boolean) => {
    try {
      const saved = await saveSetting(w);
      setToast(undone ? { text: page.copy.undone } : { text: saved.toast, undo: saved.undo });
    } catch (err) {
      setToast({ text: err instanceof Error ? err.message : String(err) });
    }
  };
  const write: Write = (w) => void run(w, false);
  const count = () => hits().reduce((n, x) => n + x.groups.reduce((m, g) => m + g.rows.length, 0), 0);

  return (
    <section
      data-route="settings"
      data-component="SettingsPage"
      data-screen={screen()}
      class="group/st grid h-screen grid-cols-[288px_minmax(0,1fr)] bg-canvas text-fg max-phone:grid-cols-[minmax(0,1fr)]"
    >
      <ViewBoundary label="Settings">
        <aside
          data-part="st-nav"
          aria-label="Settings sections"
          class="flex flex-col gap-1 overflow-y-auto border-r border-border-soft bg-rail-bg px-3 pt-2.5 pb-6 max-phone:group-data-[screen=page]/st:hidden"
        >
          <a
            href="/"
            onClick={leave}
            class="flex h-9 items-center gap-2 rounded-sm px-2 text-ui font-medium text-fg-2 no-underline hover:bg-hover hover:text-fg"
          >
            <Icon name="back" />
            {page.copy.back}
          </a>
          <div class="mt-1.5 mb-2.5">
            <SearchInput
              shortcut="⌘F"
              aria-label={page.copy.search}
              placeholder={page.copy.search}
              value={q()}
              onInput={(e) => go({ q: e.currentTarget.value.trim() })}
            />
          </div>
          <For each={page.nav}>
            {(g) => (
              <nav aria-label={g.group} class="flex flex-col gap-px pt-2.5 pb-1.5 not-first:border-t not-first:border-border-soft">
                <h3 class="mx-2 mt-1 mb-1.5 text-[11px] font-semibold tracking-[0.08em] text-meta uppercase">{g.group}</h3>
                <For each={g.sections}>
                  {(s) => (
                    <a
                      href={`/settings?section=${s.id}`}
                      onClick={(e) => {
                        e.preventDefault();
                        go({ section: s.id });
                      }}
                      aria-current={!q() && s.id === current()?.id ? "page" : undefined}
                      class="flex h-9 items-center gap-2.5 rounded-sm px-2.5 text-ui text-fg-2 no-underline hover:bg-hover hover:text-fg aria-[current=page]:bg-selected aria-[current=page]:font-medium aria-[current=page]:text-fg max-phone:h-11"
                    >
                      <Icon name={s.icon as IconName} class="size-[17px] text-fg-2" />
                      {s.label}
                    </a>
                  )}
                </For>
              </nav>
            )}
          </For>
        </aside>
        <main data-part="st-main" class="grid min-w-0 grid-rows-[auto_minmax(0,1fr)] max-phone:group-data-[screen=nav]/st:hidden">
          <header data-part="st-bar" class="flex h-bar items-center gap-2 border-b border-border-soft pr-3 pl-8 max-phone:pl-2">
            <a
              href="/settings"
              onClick={(e) => {
                e.preventDefault();
                go({});
              }}
              aria-label={page.copy.title}
              class={[iconButton, "hidden max-phone:inline-grid"]}
            >
              <Icon name="back" />
            </a>
            <nav aria-label="Breadcrumb" class="flex min-w-0 flex-1 items-center gap-2 text-ui text-muted">
              <span>{page.copy.title}</span>
              <span aria-hidden="true">/</span>
              <b class="font-normal text-fg">{q() ? page.copy.search_crumb : current()?.label}</b>
            </nav>
            <a href="/" onClick={leave} aria-label={`Close ${page.copy.title.toLowerCase()}`} class={iconButton}>
              <Icon name="x" />
            </a>
          </header>
          <div class="overflow-y-auto">
          <div data-part="st-content" class="mx-auto max-w-[720px] *:not-first:mt-9 px-8 pt-8 pb-24 max-phone:px-4 max-phone:pt-5 max-phone:pb-16">
            <Show
              when={q()}
              fallback={
                <For each={current()?.groups ?? []}>{(g) => <SettingsGroup group={g} rows={g.rows} copy={page.copy} onWrite={write} />}</For>
              }
            >
              <Show
                when={count() > 0}
                fallback={
                  <EmptyState>
                    <b class="block text-fg">
                      {page.copy.empty_title} &ldquo;{q()}&rdquo;
                    </b>
                    {page.copy.empty_hint}
                    <Button type="button" onClick={() => go({})}>
                      {page.copy.clear}
                    </Button>
                  </EmptyState>
                }
              >
                <p class="m-0 text-sm text-muted">
                  {count()} {page.copy.result[count() === 1 ? 0 : 1]} for &ldquo;{q()}&rdquo;
                </p>
                <For each={hits()}>
                  {(x) => (
                    <div class="flex flex-col gap-3">
                      <a
                        href={`/settings?section=${x.s.id}`}
                        onClick={(e) => {
                          e.preventDefault();
                          go({ section: x.s.id });
                        }}
                        class="flex items-center gap-2 text-ui font-semibold text-fg no-underline"
                      >
                        <Icon name={x.s.icon as IconName} />
                        {x.s.label}
                      </a>
                      <For each={x.groups}>{(g) => <SettingsGroup group={g.g} rows={g.rows} copy={page.copy} onWrite={write} />}</For>
                    </div>
                  )}
                </For>
              </Show>
            </Show>
          </div>
          </div>
        </main>
      </ViewBoundary>
      <Show when={toast()}>
        {(t) => (
          <Toast action={t().undo ? page.copy.undo : ""} onAction={() => void run(t().undo!, true)}>
            {t().text}
          </Toast>
        )}
      </Show>
    </section>
  );
}
