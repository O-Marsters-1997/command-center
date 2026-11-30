import { useLocation, useNavigate, useParams } from "@solidjs/router";
import { createMemo, createSignal, Errored, flush, For, Loading, Match, onSettled, Show, Switch } from "solid-js";
import type { JSX } from "@solidjs/web";
import { type Candidate, cancelHref, initialTicked, launchLabel, REFUSED, sectionsFor, toggleResult, whenLabel } from "./launch.ts";
import { Avatar } from "./ui/avatar.tsx";
import { Banner } from "./ui/banner.tsx";
import { Button } from "./ui/button.tsx";
import { Glyph } from "./ui/glyph.tsx";
import { postLaunch } from "./verbs.ts";
import type { GlyphWord } from "./wire/plan.ts";
import type { LaunchModal, LaunchPicker } from "./wire/view.ts";
import { useView } from "./view.ts";

const closeIcon = (
  <svg class="icon" viewBox="0 0 24 24" aria-hidden="true">
    <path d="M6 6l12 12M18 6 6 18" />
  </svg>
);

const chevIcon = (
  <svg class="icon" viewBox="0 0 24 24" aria-hidden="true">
    <path d="m9 6 6 6-6 6" />
  </svg>
);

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
      <section class="launch-section">
        <h3 class="launch-section-title">
          {props.title} <span class="text-muted">{props.rows.length}</span>{" "}
          <span class="text-muted">{props.hint}</span>
        </h3>
        <ul class="launch-rows">
          <For each={props.rows}>
            {(c) => (
              <li class="launch-row">
                <label class="launch-row-main">
                  <input
                    type="checkbox"
                    checked={props.ticked.has(c.url)}
                    onChange={(e) => props.toggle(c, e.currentTarget)}
                  />
                  <Glyph word={props.word} />
                  <span class="launch-row-ref">{c.ref}</span>
                  <span class="launch-row-title">{c.title}</span>
                </label>
                <Show when={whenLabel(c, props.all)}>
                  {(when) => (
                    <span class="launch-row-meta" title={when()}>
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
      <ul class="launch-picks" aria-label="features with launchable work">
        <For each={props.picker.features}>
          {(f) => (
            <li>
              <a class="launch-pick" href={f.path}>
                <Show when={f.project.name}>
                  <Avatar initial={f.project.name.charAt(0).toUpperCase()} hue={f.project.hue as 1 | 2 | 3} />
                </Show>
                <span class="launch-pick-name">{f.name}</span>
                <span class="launch-pick-n">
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

function Picker() {
  const picker = useView<LaunchPicker>(() => "/launch", "name");
  return (
    <dialog open class="launch-dialog launch-dialog-picker" aria-labelledby="launch-dialog-title">
      <header class="launch-head">
        <h2 id="launch-dialog-title" class="launch-dialog-title">
          Launch a feature
        </h2>
        <a class="btn btn-ghost btn-sm btn-icon" href="/" aria-label="Close">
          {closeIcon}
        </a>
      </header>
      <div class="launch-body">
        <Errored fallback={<Banner word="failed">could not load features.</Banner>}>
          <Loading fallback={<p class="text-muted">loading&hellip;</p>}>
            <Picks picker={picker} />
          </Loading>
        </Errored>
      </div>
    </dialog>
  );
}

function Composer(props: { modal: LaunchModal }) {
  return (
    <div class="composer">
      <label class="sr-only" for="launch-context">
        Extra context for every agent
      </label>
      <textarea
        id="launch-context"
        name="context"
        rows="2"
        placeholder="Extra context for every agent in this launch (optional)"
      />
      <div class="composer-bar">
        <span class="picker">
          <select name="model" aria-label="Model">
            <For each={props.modal.models}>
              {(m) => (
                <option value={m} selected={m === props.modal.default_model}>
                  {m}
                </option>
              )}
            </For>
          </select>
        </span>
        <span class="sep" />
        <span class="picker">
          <select name="effort" aria-label="Effort">
            <option value="">Default</option>
            <For each={props.modal.efforts}>
              {(e) => <option value={e}>{e}</option>}
            </For>
          </select>
        </span>
        <span class="sep" />
        <Show
          when={props.modal.workflows.length > 1}
          fallback={<input type="hidden" name="workflow" value={props.modal.workflow} />}
        >
          <span class="picker">
            <select name="workflow" aria-label="Workflow">
              <For each={props.modal.workflows}>
                {(w) => (
                  <option value={w} selected={w === props.modal.workflow}>
                    {w}
                  </option>
                )}
              </For>
            </select>
          </span>
          <span class="sep" />
        </Show>
        <span class="composer-chip">base origin/main</span>
      </div>
    </div>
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
  const label = createMemo(() => launchLabel(props.modal.candidates, ticked()));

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
    for (const c of props.modal.candidates) {
      if (!ticked().has(c.url)) continue;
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
    <form class="launch-form" onSubmit={submit} onKeyDown={submitOnChord}>
      <div class="launch-body">
        <Show when={refusal()}>{(message) => <Banner word="failed">{message()}</Banner>}</Show>
        <Show when={failure()}>{(message) => <Banner word="failed">{message()}</Banner>}</Show>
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
          <details class="launch-flight">
            <summary>{sections().refused.length} already in flight or refused</summary>
            <ul>
              <For each={sections().refused}>
                {(c) => (
                  <li>
                    <Glyph word="pending" />
                    <span class="launch-row-ref">{c.ref}</span>
                    <span class="launch-row-title">{c.title}</span>
                    <span class="launch-row-meta">{c.label === REFUSED ? c.reason : c.label}</span>
                  </li>
                )}
              </For>
            </ul>
          </details>
        </Show>
      </div>
      <div class="launch-foot">
        <Composer modal={props.modal} />
        <div class="launch-actions">
          <a class="btn btn-ghost" href={cancelHref(props.feature)}>
            Cancel
          </a>
          <Button type="submit" variant="primary" disabled={ticked().size === 0 || sending()}>
            {label()} <kbd>⌘↵</kbd>
          </Button>
        </div>
      </div>
    </form>
  );
}

function Foot(props: { feature: string }) {
  return (
    <div class="launch-foot">
      <a class="btn btn-ghost" href={cancelHref(props.feature)}>
        Cancel
      </a>
    </div>
  );
}

function Content(props: { modal: LaunchModal; feature: string }): JSX.Element {
  return (
    <>
      <header class="launch-head">
        <Show when={props.modal.project.name}>
          <span class="launch-proj">
            <Avatar initial={props.modal.project.name.charAt(0).toUpperCase()} hue={props.modal.project.hue as 1 | 2 | 3} />
            {props.modal.project.name}
          </span>
        </Show>
        <h2 id="launch-dialog-title" class="launch-dialog-title">
          Launch {props.feature || "tickets"}
        </h2>
        <Show when={props.feature}>
          <a class="btn btn-ghost btn-sm" href="/launch">
            Change feature
          </a>
        </Show>
        <a class="btn btn-ghost btn-sm btn-icon" href={cancelHref(props.feature)} aria-label="Close">
          {closeIcon}
        </a>
      </header>
      <Switch fallback={<Form modal={props.modal} feature={props.feature} />}>
        <Match when={props.modal.pending}>
          <div class="launch-body">
            <p>importing {props.feature}&hellip;</p>
          </div>
          <Foot feature={props.feature} />
        </Match>
        <Match when={props.modal.refused}>
          <div class="launch-body">
            <Banner word="failed">
              import of {props.feature} refused: {props.modal.refused}
            </Banner>
          </div>
          <Foot feature={props.feature} />
        </Match>
        <Match when={props.modal.empty}>
          <div class="launch-body">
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
      class="launch-dialog"
      aria-labelledby="launch-dialog-title"
      onClose={() => navigate(cancelHref(props.feature))}
    >
      <Errored
        fallback={
          <>
            <div class="launch-body">
              <Banner word="failed">could not load candidates{props.feature && ` for ${props.feature}`}.</Banner>
            </div>
            <Foot feature={props.feature} />
          </>
        }
      >
        <Loading
          fallback={
            <div class="launch-body">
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
