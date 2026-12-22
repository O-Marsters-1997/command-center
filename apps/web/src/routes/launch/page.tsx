import { useLocation, useNavigate, useParams } from "@solidjs/router";
import { createEffect, createMemo, createSignal, Errored, flush, For, Loading, Match, onSettled, Show, Switch } from "solid-js";
import { ViewBoundary } from "../../components/layout/view-boundary.tsx";
import { choiceField, fetchLaunchPreview, fetchLaunchWorkflows, postLaunch } from "../../api/actions.ts";
import type { JSX } from "@solidjs/web";
import { type Candidate, cancelHref, inFlight, inSection, REFUSED, toggleResult } from "./logic.ts";
import { Avatar } from "@cc/ui/avatar.tsx";
import { Alert } from "@cc/ui/alert.tsx";
import { Button, button } from "@cc/ui/button.tsx";
import { Chip } from "@cc/ui/chip.tsx";
import { dialog } from "@cc/ui/dialog.tsx";
import { StatusDot } from "@cc/ui/status-dot.tsx";
import { Icon } from "@cc/ui/icon.tsx";
import { Kbd } from "@cc/ui/kbd.tsx";
import { Progress } from "@cc/ui/progress.tsx";
import { Select } from "@cc/ui/select.tsx";
import { Textarea } from "@cc/ui/textarea.tsx";
import {
  composerBar,
  composerChip,
  dlgBody,
  dlgFlight,
  dlgFoot,
  dlgHead,
  dlgSectionTitle,
  launchForm,
  launchHead,
  picker,
} from "../../lib/launch-styles.ts";
import { Separator } from "@cc/ui/separator.tsx";
import type {
  LaunchMeter,
  LaunchModal,
  LaunchPicker,
  LaunchPreviewView,
  LaunchSection,
  LaunchWorkflow,
} from "@cc/wire/view.ts";
import { useView } from "../../api/views.ts";

const rowRef = "flex-none text-sm text-meta tabular-nums";
const rowTitle = "min-w-0 truncate text-fg";
const rowMeta = "ml-auto max-w-[45%] flex-none truncate text-sm text-meta max-phone:hidden";
const optionList = "m-0 grid list-none gap-0.5 p-0";
const rowList =
  "m-0 list-none overflow-hidden rounded-sm p-0 ring-1 ring-inset ring-border [&>li+li]:border-t [&>li+li]:border-border-soft";
const hint = "font-normal text-meta";

const closeIcon = <Icon name="x" />;

function Section(props: {
  head: LaunchSection;
  rows: Candidate[];
  ticked: Set<string>;
  toggle: (c: Candidate, box: HTMLInputElement) => void;
}) {
  return (
    <Show when={props.rows.length > 0}>
      <section data-part="ld-sec">
        <h3 class={dlgSectionTitle}>
          {props.head.title} <span class={hint}>{props.head.hint}</span>
        </h3>
        <ul class={rowList} data-part="ld-list">
          <For each={props.rows}>
            {(c) => (
              <li>
                <label
                  class="flex min-h-10 cursor-pointer items-center gap-2.5 px-3 py-1.5 hover:bg-hover max-phone:min-h-12 [&_input]:m-0 [&_input]:size-[15px] [&_input]:accent-accent"
                  data-part="ld-row"
                >
                  <input
                    type="checkbox"
                    checked={props.ticked.has(c.url)}
                    onChange={(e) => props.toggle(c, e.currentTarget)}
                  />
                  <span class={rowTitle}>{c.title}</span>
                  <span class={rowRef}>{c.ref}</span>
                  <span class={rowMeta} title={c.meta}>
                    {c.meta}
                  </span>
                </label>
              </li>
            )}
          </For>
        </ul>
      </section>
    </Show>
  );
}

function Picks(props: { picker: LaunchPicker }) {
  return (
    <Show when={props.picker.features.length > 0} fallback={<p class="text-muted">No feature has work to launch.</p>}>
      <ul class={optionList} aria-label="features with launchable work">
        <For each={props.picker.features}>
          {(f) => (
            <li>
              <a
                class="flex min-h-12 items-center gap-2.5 rounded-sm px-2.5 py-1.5 text-sm text-fg hover:bg-surface-2 focus-visible:bg-surface-2"
                href={f.path}
              >
                <Show when={f.project.name}>
                  <Avatar initial={f.project.name.charAt(0).toUpperCase()} />
                </Show>
                <span class="min-w-0 flex-1 font-medium">{f.name}</span>
                <span class="text-xs text-fg-2">
                  {f.now} ready{f.on_unlock > 0 && ` · ${f.on_unlock} on unlock`}
                </span>
                <Icon name="chev" />
              </a>
            </li>
          )}
        </For>
      </ul>
    </Show>
  );
}

const slots = dialog();
const nativePanel = "[&:not([open])]:hidden";
const widePanel =
  "w-[min(680px,calc(100vw-24px))] max-phone:max-h-[88dvh] max-phone:w-auto max-phone:max-w-none max-phone:rounded-t-[16px]";

function Picker() {
  const picker = useView<LaunchPicker>(() => "/launch", "name");
  return (
    <dialog
      open
      class={slots.panel({ class: `${nativePanel} shadow-[var(--shadow-overlay),0_0_0_100vmax_var(--color-scrim)]` })}
      aria-labelledby="launch-dialog-title">
      <header class={launchHead}>
        <h2 id="launch-dialog-title" class={slots.title()}>
          Launch a feature
        </h2>
        <a class={button({ variant: "ghost", small: true, class: "w-6 px-0" })} href="/" aria-label="Close">
          {closeIcon}
        </a>
      </header>
      <div class={slots.body()}>
        <ViewBoundary label="Features">
          <Picks picker={picker} />
        </ViewBoundary>
      </div>
    </dialog>
  );
}

function StepPick(props: {
  name: string;
  label: string;
  value: string;
  fixed: boolean;
  options: LaunchModal["models"];
  suffix?: string;
}) {
  return (
    <Show
      when={!props.fixed}
      fallback={
        <span class={composerChip} title="Set by the factory">
          {props.options.find((o) => o.value === props.value)?.label ?? props.value}
          {props.suffix}
        </span>
      }
    >
      <span class={picker}>
        <Select
          variant="bare"
          name={props.name}
          label={props.label}
          value={props.value}
          valueSuffix={props.suffix ?? ""}
          options={props.options}
        />
      </span>
    </Show>
  );
}

function Steps(props: { modal: LaunchModal; launches: LaunchWorkflow[] }) {
  return (
    <For each={props.launches} keyed={(w) => w.name}>
      {(w) => (
        <ul class="m-0 grid list-none gap-0.5 px-3 py-0.5" aria-label={`${w().name} steps`}>
          <For each={w().steps} keyed={(s) => s.step}>
            {(s) => (
              <li class="flex flex-wrap items-center gap-2" data-launch-step>
                <span class="min-w-28 font-mono text-xs text-muted">
                  {props.launches.length > 1 ? `${w().name} ${s().step}` : s().step}
                </span>
                <StepPick
                  name={`model ${w().name} ${s().step}`}
                  label={`${w().name} ${s().step} model`}
                  value={s().model}
                  fixed={s().model_fixed}
                  options={props.modal.models}
                />
                <StepPick
                  name={`effort ${w().name} ${s().step}`}
                  label={`${w().name} ${s().step} effort`}
                  value={s().effort}
                  fixed={s().effort_fixed}
                  options={props.modal.efforts}
                  suffix=" effort"
                />
              </li>
            )}
          </For>
        </ul>
      )}
    </For>
  );
}

function Composer(props: { modal: LaunchModal; launches: LaunchWorkflow[]; onWorkflow: (name: string) => void }) {
  return (
    <div
      class="block rounded-lg bg-raised shadow-raised focus-within:shadow-[var(--shadow-raised),var(--shadow-focus)]"
      data-part="ld-compose"
    >
      <label class="sr-only" for="launch-context">
        Extra context for every agent
      </label>
      <Textarea
        id="launch-context"
        class="block min-h-bar rounded-none border-0 bg-transparent px-3 pt-2.5 pb-1 text-ui leading-normal focus-visible:shadow-none"
        name="context"
        rows="2"
        placeholder="Extra context for every agent in this launch (optional)"
      />
      <Steps modal={props.modal} launches={props.launches} />
      <div class={`${composerBar} px-2 pt-1 pb-2`}>
        <Show
          when={props.modal.workflows.length > 1}
          fallback={<input type="hidden" name="workflow" value="" />}
        >
          <span class={picker}>
            <Select
              variant="bare"
              name="workflow"
              label="Workflow"
              value=""
              options={[{ value: "", label: "Bound" }, ...props.modal.workflows.map((w) => ({ value: w, label: w }))]}
              onChange={props.onWorkflow}
            />
          </span>
          <Separator />
        </Show>
        <For each={props.modal.launches}>
          {(pin) => (
            <>
              <span class={composerChip} data-launch-pin>
                {pin.name} r{pin.revision} ({pin.bound_by})
              </span>
              <Separator />
            </>
          )}
        </For>
        <span class={composerChip}>
          <Icon name="branch" />
          base {props.modal.candidates[0]?.base ?? "origin/main"}
        </span>
      </div>
    </div>
  );
}

function Cap(props: { meter: LaunchMeter }) {
  return (
    <div
      class="grid grid-cols-[72px_120px_auto_minmax(0,1fr)] items-center gap-2.5 text-sm/[1.55] max-phone:grid-cols-[72px_minmax(0,1fr)_auto]"
      data-part="ld-cap"
    >
      <span class="text-muted">{props.meter.label}</span>
      <Progress class="w-full" word={props.meter.warn ? "attention" : "queued"} percent={props.meter.pct} label={props.meter.label} />
      <b class="font-semibold whitespace-nowrap text-fg tabular-nums">{props.meter.value}</b>
      <span class="text-meta max-phone:col-span-full">{props.meter.note}</span>
    </div>
  );
}

function PreviewPanel(props: { preview: LaunchPreviewView }) {
  return (
    <section data-part="ld-sec">
      <h3 class={dlgSectionTitle}>Preview</h3>
      <div
        class="flex flex-col gap-2.5 rounded-sm p-3 ring-1 ring-inset ring-border"
        data-launch-preview
      >
        <Cap meter={props.preview.slots} />
        <Cap meter={props.preview.usage} />
        <Show when={props.preview.picks.some((p) => p.refusal)}>
          <ul class="m-0 grid list-none gap-0.5 p-0 text-sm text-fg-2" aria-label="refused picks">
            <For each={props.preview.picks.filter((p) => p.refusal)}>
              {(pick) => (
                <li>
                  <b class="font-medium">{pick.word}</b> <span class="text-muted">{pick.refusal}</span>
                </li>
              )}
            </For>
          </ul>
        </Show>
        <Show when={props.preview.then.length > 0}>
          <ol
            class="m-0 flex list-none flex-col gap-1.5 border-t border-border-soft p-0 pt-2.5"
            aria-label="wave timeline"
            data-part="ld-steps"
          >
            <For each={props.preview.then}>
              {(step) => (
                <li class="grid grid-cols-[200px_minmax(0,1fr)] gap-2.5 text-sm/[1.55] text-fg-2 max-phone:grid-cols-1 max-phone:gap-0.5">
                  <span class="text-muted">{step.label}</span>
                  <span>{step.value}</span>
                </li>
              )}
            </For>
          </ol>
        </Show>
      </div>
    </section>
  );
}

function Form(props: { modal: LaunchModal; feature: string }) {
  const navigate = useNavigate();
  const [touched, setTouched] = createSignal<Set<string> | null>(null);
  const [refusal, setRefusal] = createSignal<string | null>(null);
  const [failure, setFailure] = createSignal<string | null>(null);
  const [sending, setSending] = createSignal(false);

  const ticked = createMemo(
    () => touched() ?? new Set(props.modal.candidates.filter((c) => c.initially_ticked).map((c) => c.url)),
  );
  const flight = createMemo(() => inFlight(props.modal.candidates, props.modal.sections));
  const [preview, setPreview] = createSignal<LaunchPreviewView | null>(null, { name: "launch-preview" });
  let previewSeq = 0;
  createEffect(
    () => [...ticked()],
    (picks) => {
      const seq = ++previewSeq;
      if (picks.length === 0) return;
      void fetchLaunchPreview(picks)
        .then((next) => {
          if (seq === previewSeq) setPreview(next);
        })
        .catch(() => undefined);
    },
  );
  const label = () => (ticked().size === 0 ? "Select tickets to launch" : (preview()?.button ?? "Launch"));
  const shown = () => (ticked().size === 0 ? null : preview());
  const [override, setOverride] = createSignal<LaunchWorkflow[] | null>(null, { name: "launch-override" });
  const launches = () =>
    (override() ?? props.modal.launches).filter((w, i, all) => all.findIndex((o) => o.name === w.name) === i);
  const [stale, setStale] = createSignal(false, { name: "launch-steps-stale" });
  const blocked = () => ticked().size === 0 || sending() || stale();
  let overrideSeq = 0;

  async function overrideWorkflow(name: string) {
    const seq = ++overrideSeq;
    setFailure(null);
    setStale(Boolean(name));
    if (!name) return setOverride(null);
    const query = props.modal.feature ? `feature=${props.modal.feature_query}` : props.modal.ticket_query;
    try {
      const next = await fetchLaunchWorkflows(query, name);
      if (seq !== overrideSeq) return;
      setOverride(next);
      setStale(false);
    } catch {
      if (seq === overrideSeq) setFailure(`could not load the steps of ${name}`);
    }
  }

  function toggle(c: Candidate, box: HTMLInputElement) {
    const result = toggleResult(props.modal.candidates, ticked(), c.url);
    if ("refusal" in result) {
      setRefusal(result.refusal);
    } else {
      setRefusal(null);
      setTouched(result.ticked);
    }
    flush();
    box.checked = ticked().has(c.url);
  }

  async function submit(e: SubmitEvent & { currentTarget: HTMLFormElement }) {
    e.preventDefault();
    const form = new FormData(e.currentTarget);
    const body = new URLSearchParams();
    const refused = new Set(shown()?.picks.filter((p) => p.refusal).map((p) => p.url));
    for (const c of props.modal.candidates) {
      if (!ticked().has(c.url) || refused.has(c.url)) continue;
      body.append("ticket", c.url);
      body.append("hash", `${c.url} ${c.prompt_hash}`);
      body.append("factory", `${c.url} ${c.workflow.name} ${c.workflow.revision}`);
    }
    for (const field of ["context", "workflow"]) {
      body.set(field, String(form.get(field) ?? ""));
    }
    for (const w of launches()) {
      for (const s of w.steps) {
        const picked = (kind: "model" | "effort") => String(form.get(`${kind} ${w.name} ${s.step}`) ?? s[kind]);
        body.append("choice", choiceField(w.name, s, picked("model"), picked("effort")));
      }
    }
    setSending(true);
    setFailure(null);
    try {
      await postLaunch(body);
      navigate("/");
    } catch (err) {
      setFailure(err instanceof Error ? err.message : "launch failed");
    } finally {
      setSending(false);
    }
  }

  function submitOnChord(e: KeyboardEvent & { currentTarget: HTMLFormElement }) {
    if (e.key === "Enter" && (e.metaKey || e.ctrlKey) && !blocked()) {
      e.preventDefault();
      e.currentTarget.requestSubmit();
    }
  }

  return (
    <form class={launchForm} onSubmit={submit} onKeyDown={submitOnChord}>
      <div class={slots.body({ class: dlgBody })}>
        <Show when={refusal()}>{(message) => <Alert word="failed">{message()}</Alert>}</Show>
        <Show when={failure()}>{(message) => <Alert word="failed">{message()}</Alert>}</Show>
        <Show when={shown()?.warn}>{(warn) => <Alert word="attention">{warn()}</Alert>}</Show>
        <For each={props.modal.sections}>
          {(head) => (
            <Section
              head={head}
              rows={inSection(props.modal.candidates, head.label)}
              ticked={ticked()}
              toggle={toggle}
            />
          )}
        </For>
        <Show when={flight().length > 0}>
          <details class={dlgFlight} data-part="ld-flight">
            <summary>
              <Icon name="chev" />
              {props.modal.flight_title}
              <span class={`${hint} max-phone:hidden`}>{flight().map((c) => c.ref).join(", ")}</span>
            </summary>
            <ul>
              <For each={flight()}>
                {(c) => (
                  <li>
                    <StatusDot word="pending" />
                    <span class={rowTitle}>{c.title}</span>
                    <span class={rowRef}>{c.ref}</span>
                    <span class={rowMeta}>{c.label === REFUSED ? c.reason : c.label}</span>
                  </li>
                )}
              </For>
            </ul>
          </details>
        </Show>
        <Show when={shown()}>{(p) => <PreviewPanel preview={p()} />}</Show>
        <Composer modal={props.modal} launches={launches()} onWorkflow={overrideWorkflow} />
      </div>
      <div class={dlgFoot} data-part="dlg-foot">
        <span class="mr-auto text-xs text-muted max-phone:basis-full" data-launch-summary aria-live="polite">
          {shown()?.summary ?? ""}
        </span>
        <a
          class={button({ variant: "ghost" })}
          data-component="button"
          data-variant="ghost"
          href={cancelHref(props.feature)}
        >
          Cancel
        </a>
        <Button type="submit" variant="primary" disabled={blocked()}>
          {label()} <Kbd>⌘↵</Kbd>
        </Button>
      </div>
    </form>
  );
}

function Foot(props: { feature: string }) {
  return (
    <div class={dlgFoot} data-part="dlg-foot">
      <a class={button({ variant: "ghost" })} href={cancelHref(props.feature)}>
        Cancel
      </a>
    </div>
  );
}

function Content(props: { modal: LaunchModal; feature: string }): JSX.Element {
  const navigate = useNavigate();
  return (
    <>
      <header class={dlgHead} data-part="dlg-head">
        <Show when={props.modal.project.name}>
          <span class="inline-flex h-[22px] flex-none items-center rounded-xs bg-hover px-2 text-sm text-fg-2 max-phone:hidden">
            {props.modal.project.name}
          </span>
        </Show>
        <h2 id="launch-dialog-title" class={slots.title({ class: "max-phone:whitespace-normal" })}>
          Launch {props.modal.title || props.feature || "tickets"}
        </h2>
        <Show when={props.feature}>
          <Chip onClick={() => navigate("/launch")}>
            Change feature
            <Icon name="down" />
          </Chip>
        </Show>
        <a class={button({ variant: "ghost", small: true, class: "size-[30px] px-0" })} href={cancelHref(props.feature)} aria-label="Close">
          {closeIcon}
        </a>
      </header>
      <Switch fallback={<Form modal={props.modal} feature={props.feature} />}>
        <Match when={props.modal.pending}>
          <div class={slots.body()}>
            <p>importing {props.feature}&hellip;</p>
          </div>
          <Foot feature={props.feature} />
        </Match>
        <Match when={props.modal.refused}>
          <div class={slots.body()}>
            <Alert word="failed">
              import of {props.feature} refused: {props.modal.refused}
            </Alert>
          </div>
          <Foot feature={props.feature} />
        </Match>
        <Match when={props.modal.empty}>
          <div class={slots.body()}>
            <p class="text-muted">{props.feature} has no tickets to launch.</p>
          </div>
          <Foot feature={props.feature} />
        </Match>
      </Switch>
    </>
  );
}

function Modal(props: { path: string; feature: string }) {
  const navigate = useNavigate();
  const modal = useView<LaunchModal>(() => props.path, "url");
  let dialog!: HTMLDialogElement;
  onSettled(() => {
    dialog.showModal();
  });

  return (
    <dialog
      ref={dialog}
      data-component="dialog"
      class={slots.panel({ class: `${nativePanel} ${widePanel}` })}
      aria-labelledby="launch-dialog-title"
      onClick={(e) => {
        if (e.target === dialog) dialog.close();
      }}
      onClose={() => navigate(cancelHref(props.feature))}
    >
      <Errored
        fallback={
          <>
            <div class={slots.body()}>
              <Alert word="failed">could not load candidates{props.feature && ` for ${props.feature}`}.</Alert>
            </div>
            <Foot feature={props.feature} />
          </>
        }
      >
        <Loading
          fallback={
            <div class={slots.body()}>
              <p class="text-muted">loading&hellip;</p>
            </div>
          }
        >
          <Content modal={modal} feature={props.feature} />
        </Loading>
      </Errored>
    </dialog>
  );
}

export default function LaunchPage() {
  const params = useParams<{ feature?: string }>();
  const location = useLocation();
  const modalPath = createMemo(() => {
    const feature = params.feature ?? "";
    if (feature) return `/launch/candidates?feature=${encodeURIComponent(feature)}`;
    return new URLSearchParams(location.search).has("ticket") ? `/launch/candidates${location.search}` : "";
  });

  return (
    <section data-route="launch">
      <Show when={modalPath()} fallback={<Picker />}>
        {(path) => <Modal path={path()} feature={params.feature ?? ""} />}
      </Show>
    </section>
  );
}
