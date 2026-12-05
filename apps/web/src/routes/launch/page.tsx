import { useLocation, useNavigate, useParams } from "@solidjs/router";
import { createEffect, createMemo, createSignal, Errored, flush, For, Loading, Match, onSettled, Show, Switch } from "solid-js";
import { fetchLaunchPreview } from "../../api/actions.ts";
import type { JSX } from "@solidjs/web";
import { type Candidate, cancelHref, initialTicked, REFUSED, sectionsFor, toggleResult, whenLabel } from "./logic.ts";
import { Avatar } from "@cc/ui/avatar.tsx";
import { Alert } from "@cc/ui/alert.tsx";
import { Button, button } from "@cc/ui/button.tsx";
import { dialog } from "@cc/ui/dialog.tsx";
import { StatusDot } from "@cc/ui/status-dot.tsx";
import { Icon } from "@cc/ui/icon.tsx";
import { Kbd } from "@cc/ui/kbd.tsx";
import { Select } from "@cc/ui/select.tsx";
import { Textarea } from "@cc/ui/textarea.tsx";
import {
  composer,
  composerBar,
  composerChip,
  launchActions,
  launchFlight,
  launchFoot,
  launchForm,
  launchHead,
  launchSection,
  launchSectionTitle,
  picker,
} from "../../lib/launch-styles.ts";
import { Separator } from "@cc/ui/separator.tsx";
import { Skeleton } from "@cc/ui/skeleton.tsx";
import { postLaunch } from "../../api/actions.ts";
import type { GlyphWord } from "@cc/wire/plan.ts";
import type { LaunchModal, LaunchPicker, LaunchPreviewView } from "@cc/wire/view.ts";
import { useView } from "../../api/views.ts";

const rowRef = "flex-none font-mono text-xs text-meta max-phone:hidden";
const rowTitle = "min-w-0 truncate";
const rowMeta = "ml-auto max-w-[55%] flex-none truncate text-xs text-meta max-phone:max-w-1/2";
const optionList = "m-0 grid list-none gap-0.5 p-0";

const closeIcon = <Icon name="x" />;

const chevIcon = <Icon name="chev" />;

function Section(props: {
  title: string;
  hint: string;
  word: GlyphWord;
  rows: Candidate[];
  all: Candidate[];
  ticked: Set<string>;
  toggle: (c: Candidate, box: HTMLInputElement) => void;
}) {
  return (
    <Show when={props.rows.length > 0}>
      <section class={launchSection}>
        <h3 class={launchSectionTitle}>
          {props.title} <span class="text-muted">{props.rows.length}</span>{" "}
          <span class="text-muted">{props.hint}</span>
        </h3>
        <ul class={optionList}>
          <For each={props.rows}>
            {(c) => (
              <li class="flex min-h-[38px] items-center gap-2.5 rounded-sm px-2 text-sm hover:bg-surface-2 max-phone:min-h-12">
                <label class="flex min-w-0 flex-1 cursor-pointer items-center gap-2.5 [&_input]:m-0 [&_input]:size-[15px] [&_input]:accent-accent">
                  <input
                    type="checkbox"
                    checked={props.ticked.has(c.url)}
                    onChange={(e) => props.toggle(c, e.currentTarget)}
                  />
                  <StatusDot word={props.word} />
                  <span class={rowRef}>{c.ref}</span>
                  <span class={rowTitle}>{c.title}</span>
                </label>
                <Show when={whenLabel(c, props.all)}>
                  {(when) => (
                    <span class={rowMeta} title={when()}>
                      {when()}
                    </span>
                  )}
                </Show>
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
                {chevIcon}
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
        <Errored fallback={<Alert word="failed">could not load features.</Alert>}>
          <Loading fallback={<Skeleton label="Loading features" />}>
            <Picks picker={picker} />
          </Loading>
        </Errored>
      </div>
    </dialog>
  );
}

function Composer(props: { modal: LaunchModal }) {
  return (
    <div class={`${composer} mb-3`}>
      <label class="sr-only" for="launch-context">
        Extra context for every agent
      </label>
      <Textarea
        id="launch-context"
        class="px-1.5"
        name="context"
        rows="2"
        placeholder="Extra context for every agent in this launch (optional)"
      />
      <div class={composerBar}>
        <span class={picker}>
          <Select
            variant="bare"
            name="model"
            label="Model"
            value={props.modal.default_model}
            options={props.modal.models.map((m) => ({ value: m, label: m }))}
          />
        </span>
        <Separator />
        <span class={picker}>
          <Select
            variant="bare"
            name="effort"
            label="Effort"
            options={[{ value: "", label: "Default" }, ...props.modal.efforts.map((e) => ({ value: e, label: e }))]}
          />
        </span>
        <Separator />
        <Show
          when={props.modal.workflows.length > 1}
          fallback={<input type="hidden" name="workflow" value={props.modal.workflow} />}
        >
          <span class={picker}>
            <Select
              variant="bare"
              name="workflow"
              label="Workflow"
              value={props.modal.workflow}
              options={props.modal.workflows.map((w) => ({ value: w, label: w }))}
            />
          </span>
          <Separator />
        </Show>
        <span class={composerChip}>base origin/main</span>
      </div>
    </div>
  );
}

function PreviewPanel(props: { preview: LaunchPreviewView | null }) {
  return (
    <Show when={props.preview}>
      {(preview) => (
        <div class="mb-3 grid gap-2 text-sm" data-launch-preview>
          <Show when={preview().warn}>
            <Alert word="attention">{preview().warn}</Alert>
          </Show>
          <p class="flex flex-wrap gap-x-4 text-xs text-fg-2">
            <span>{preview().slots}</span>
            <Show when={preview().usage}>
              <span>{preview().usage}</span>
            </Show>
          </p>
          <Show when={preview().picks.some((p) => p.refusal)}>
            <ul class="m-0 grid list-none gap-0.5 p-0 text-xs text-fg-2" aria-label="refused picks">
              <For each={preview().picks.filter((p) => p.refusal)}>
                {(pick) => (
                  <li>
                    <b class="font-medium">{pick.word}</b> <span class="text-muted">{pick.refusal}</span>
                  </li>
                )}
              </For>
            </ul>
          </Show>
          <Show when={preview().then.length > 0}>
            <ol class="m-0 grid list-none gap-0.5 p-0 text-xs text-fg-2" aria-label="wave timeline">
              <For each={preview().then}>
                {(step) => (
                  <li>
                    <b class="font-medium">{step.label}</b> <span class="text-muted">{step.value}</span>
                  </li>
                )}
              </For>
            </ol>
          </Show>
        </div>
      )}
    </Show>
  );
}

function Form(props: { modal: LaunchModal; feature: string }) {
  const navigate = useNavigate();
  const [touched, setTouched] = createSignal<Set<string> | null>(null);
  const [refusal, setRefusal] = createSignal<string | null>(null);
  const [failure, setFailure] = createSignal<string | null>(null);
  const [sending, setSending] = createSignal(false);

  const ticked = createMemo(() => touched() ?? initialTicked(props.modal.candidates));
  const sections = createMemo(() => sectionsFor(props.modal.candidates));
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
    }
    for (const field of ["context", "model", "effort", "workflow"]) {
      body.set(field, String(form.get(field) ?? ""));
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
    if (e.key === "Enter" && (e.metaKey || e.ctrlKey) && ticked().size > 0) {
      e.preventDefault();
      e.currentTarget.requestSubmit();
    }
  }

  return (
    <form class={launchForm} onSubmit={submit} onKeyDown={submitOnChord}>
      <div class={slots.body()}>
        <Show when={refusal()}>{(message) => <Alert word="failed">{message()}</Alert>}</Show>
        <Show when={failure()}>{(message) => <Alert word="failed">{message()}</Alert>}</Show>
        <Section
          title="Ready now"
          hint="no blockers, launch in fresh worktrees"
          word="ready"
          rows={sections().now}
          all={props.modal.candidates}
          ticked={ticked()}
          toggle={toggle}
        />
        <Section
          title="On unlock"
          hint="armed, each launches the moment its blockers merge"
          word="blocked"
          rows={sections().onUnlock}
          all={props.modal.candidates}
          ticked={ticked()}
          toggle={toggle}
        />
        <Show when={sections().refused.length > 0}>
          <details class={launchFlight}>
            <summary>{sections().refused.length} already in flight or refused</summary>
            <ul>
              <For each={sections().refused}>
                {(c) => (
                  <li>
                    <StatusDot word="pending" />
                    <span class={rowRef}>{c.ref}</span>
                    <span class={rowTitle}>{c.title}</span>
                    <span class={rowMeta}>{c.label === REFUSED ? c.reason : c.label}</span>
                  </li>
                )}
              </For>
            </ul>
          </details>
        </Show>
      </div>
      <div class={launchFoot}>
        <PreviewPanel preview={shown()} />
        <Composer modal={props.modal} />
        <div class={launchActions}>
          <span class="mr-auto text-sm text-muted" data-launch-summary aria-live="polite">
            {shown()?.summary ?? ""}
          </span>
          <a class={button({ variant: "ghost" })} href={cancelHref(props.feature)}>
            Cancel
          </a>
          <Button type="submit" variant="primary" disabled={ticked().size === 0 || sending()}>
            {label()} <Kbd>⌘↵</Kbd>
          </Button>
        </div>
      </div>
    </form>
  );
}

function Foot(props: { feature: string }) {
  return (
    <div class={launchFoot}>
      <a class={button({ variant: "ghost" })} href={cancelHref(props.feature)}>
        Cancel
      </a>
    </div>
  );
}

function Content(props: { modal: LaunchModal; feature: string }): JSX.Element {
  return (
    <>
      <header class={launchHead}>
        <Show when={props.modal.project.name}>
          <span class="inline-flex flex-none items-center gap-1.5 border-r border-border-soft pr-2.5 text-sm text-fg-2">
            <Avatar initial={props.modal.project.name.charAt(0).toUpperCase()} />
            {props.modal.project.name}
          </span>
        </Show>
        <h2 id="launch-dialog-title" class={slots.title()}>
          Launch {props.feature || "tickets"}
        </h2>
        <Show when={props.feature}>
          <a class={button({ variant: "ghost", small: true })} href="/launch">
            Change feature
          </a>
        </Show>
        <a class={button({ variant: "ghost", small: true, class: "w-6 px-0" })} href={cancelHref(props.feature)} aria-label="Close">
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
      class={slots.panel({ class: nativePanel })}
      aria-labelledby="launch-dialog-title"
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
