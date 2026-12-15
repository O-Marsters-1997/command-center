import { createSignal, For, Show } from "solid-js";
import { useLocation, useNavigate } from "@solidjs/router";
import { Button } from "@cc/ui/button.tsx";
import { EmptyState } from "@cc/ui/empty-state.tsx";
import { Icon, type IconName } from "@cc/ui/icon.tsx";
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
      class="flex min-h-12 items-center gap-4 px-3.5 py-2 not-first:border-t not-first:border-border-soft max-phone:flex-col max-phone:items-start"
    >
      <span class="flex min-w-0 flex-1 flex-col gap-0.5">
        <span id={`${id()}-l`} class="text-ui font-medium text-fg">
          {props.row.label}
        </span>
        <Show when={props.row.help}>
          <span class="text-sm text-muted">{props.row.help}</span>
        </Show>
        <Show when={props.row.can_reset}>
          <span class="text-sm text-muted">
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
                class={["text-ui text-fg-2 break-all", { "font-mono": props.row.mono }]}
                aria-labelledby={`${id()}-l`}
              >
                {props.row.text}
              </span>
            }
          >
            <span class="flex w-48 items-center gap-2">
              <Progress class="flex-1" label={props.row.label} percent={props.row.pct ?? 0} />
              <span class="w-10 text-right text-ui text-fg-2">{props.row.pct}%</span>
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
                    class="w-16"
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
    <section data-component="SettingsGroup">
      <SectionHead title={props.group.title} />
      <div class="overflow-hidden rounded-lg bg-surface shadow-raised">
        <For each={props.rows}>{(row) => <SettingRow row={row} copy={props.copy} onWrite={props.onWrite} />}</For>
      </div>
    </section>
  );
}

export default function Settings() {
  const location = useLocation();
  const navigate = useNavigate();
  const page = useView<SettingsPage>(() => "/settings", "key");
  const params = () => new URLSearchParams(location.search);
  const q = () => params().get("q") ?? "";
  const sections = (): SettingsSection[] => page.nav.flatMap((g) => g.sections);
  const current = () => sections().find((s) => s.id === params().get("section")) ?? sections()[0];
  const go = (next: { section?: string; q?: string }) => {
    const query = new URLSearchParams();
    if (next.section) query.set("section", next.section);
    if (next.q) query.set("q", next.q);
    const search = query.toString();
    navigate(search ? `/settings?${search}` : "/settings");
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
    <section data-route="settings" data-component="SettingsPage">
      <ViewBoundary label="Settings">
        <div class="flex gap-8 max-phone:flex-col">
          <aside data-component="SettingsNav" class="flex w-56 flex-none flex-col gap-4 max-phone:w-full">
            <SearchInput
              shortcut="⌘F"
              aria-label={page.copy.search}
              placeholder={page.copy.search}
              value={q()}
              onInput={(e) => go({ q: e.currentTarget.value.trim() })}
            />
            <For each={page.nav}>
              {(g) => (
                <nav aria-label={g.group} class="flex flex-col gap-0.5">
                  <h3 class="m-0 px-2 text-xs font-medium text-meta">{g.group}</h3>
                  <For each={g.sections}>
                    {(s) => (
                      <a
                        href={`/settings?section=${s.id}`}
                        aria-current={!q() && s.id === current()?.id ? "page" : undefined}
                        class="flex items-center gap-2 rounded-sm px-2 py-1.5 text-ui text-fg-2 no-underline hover:bg-surface-2 aria-[current=page]:bg-surface-2 aria-[current=page]:text-fg"
                      >
                        <Icon name={s.icon as IconName} />
                        {s.label}
                      </a>
                    )}
                  </For>
                </nav>
              )}
            </For>
          </aside>
          <div class="flex min-w-0 flex-1 flex-col gap-6">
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
