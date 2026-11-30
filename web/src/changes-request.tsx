import { createEffect, createSignal, For, Show } from "solid-js";
import { Button } from "./ui/button.tsx";
import { Dialog } from "./ui/dialog.tsx";
import { Flag } from "./ui/flag.tsx";
import { Tabs } from "./ui/tabs.tsx";
import { hunkTail, plural } from "./changes-logic.ts";
import { postForm } from "./changes-api.ts";
import type { PendingComment, RaiseResult, RequestChanges, SentRequest } from "./wire/view.ts";

const previewDelayMs = 300;

export function RequestDialog(props: {
  open: boolean;
  api: string;
  request: RequestChanges;
  onClose: () => void;
  onRemove: (c: PendingComment) => void;
  onGoto: (c: PendingComment) => void;
  onError: (message: string) => void;
}) {
  const [note, setNote] = createSignal("");
  const [typed, setTyped] = createSignal<RequestChanges>();
  const [sent, setSent] = createSignal<SentRequest>();
  const current = () => typed() ?? props.request;

  createEffect(
    () => (props.open ? `${note()}\u0000${props.request.comments.length}` : ""),
    (key) => {
      if (!key) return;
      let stale = false;
      const timer = setTimeout(async () => {
        try {
          const res = await fetch(`/api${props.api}/request?note=${encodeURIComponent(note())}`);
          if (!res.ok) throw new Error(await res.text());
          const next = (await res.json()) as RequestChanges;
          if (!stale) setTyped(next);
        } catch (e) {
          if (!stale) props.onError(e instanceof Error ? e.message : "The preview failed to load");
        }
      }, previewDelayMs);
      return () => {
        stale = true;
        clearTimeout(timer);
      };
    },
  );

  const close = () => {
    if (sent()) {
      setNote("");
      setTyped(undefined);
    }
    setSent(undefined);
    props.onClose();
  };

  const send = async (form: HTMLFormElement) => {
    if (!current().can_send) return;
    try {
      setSent(await postForm<SentRequest>(`${props.api}/request`, new FormData(form)));
    } catch (e) {
      props.onError(e instanceof Error ? e.message : "Request failed");
    }
  };

  return (
    <Dialog open={props.open} title="Request changes" onClose={close}>
      <Show
        when={sent()}
        fallback={
          <form
            class="launch-form"
            onSubmit={(e) => {
              e.preventDefault();
              void send(e.currentTarget);
            }}
            onKeyDown={(e) => {
              if (e.key === "Enter" && (e.metaKey || e.ctrlKey)) {
                e.preventDefault();
                e.currentTarget.requestSubmit();
              }
            }}
          >
            <p id="req-sub" class="request-sub">
              Branch tip {props.request.tip.slice(0, 8)} · {plural(props.request.comments.length, "pending comment", "pending comments")}
            </p>
            <Tabs
              label="Request view"
              tabs={[
                {
                  id: "prompt",
                  label: "Prompt",
                  panel: (
                    <>
                      <section class="launch-section">
                        <h3 class="launch-section-title">
                          <label for="request-note">Request changes text</label>
                          <span class="text-muted">
                            {props.request.comments.length > 0 ? "optional when there are comments" : "required with no comments"}
                          </span>
                        </h3>
                        <textarea
                          id="request-note"
                          name="note"
                          class="request-ta"
                          rows="3"
                          autofocus
                          placeholder="Anything the comments don't cover?"
                          value={note()}
                          onInput={(e) => setNote(e.currentTarget.value)}
                        />
                      </section>
                      <section class="launch-section">
                        <h3 class="launch-section-title" id="request-pre-h">
                          Prompt sent to the agent<span class="text-muted">your text is highlighted</span>
                        </h3>
                        <pre class="request-pre" tabindex="0" aria-labelledby="request-pre-h">
                          <span class="g">{current().preview.before}</span>
                          <Show when={current().preview.note}>
                            <span class="u">{current().preview.note}</span>
                            <span class="g">{current().preview.after}</span>
                          </Show>
                        </pre>
                      </section>
                      <Show when={props.request.comments.length > 0}>
                        <section class="launch-section">
                          <h3 class="launch-section-title">
                            Attached<span class="text-muted">stored beside the run, not pasted into the prompt</span>
                          </h3>
                          <div class="request-file">
                            <span class="font-mono text-xs">review-comments.json</span>
                            <span class="text-muted text-sm">{plural(props.request.comments.length, "comment", "comments")}</span>
                          </div>
                        </section>
                      </Show>
                    </>
                  ),
                },
                {
                  id: "comments",
                  label: `Comments ${props.request.comments.length}`,
                  panel: (
                    <>
                      <ul class="request-list">
                        <For
                          each={props.request.comments}
                          fallback={
                            <li class="request-empty text-muted text-sm">No comments yet. Add one with the + beside a diff line.</li>
                          }
                        >
                          {(c) => (
                            <li class="request-item">
                              <div class="request-top">
                                <a
                                  class="request-loc"
                                  href={`#c-${c.id}`}
                                  onClick={() => {
                                    close();
                                    props.onGoto(c);
                                  }}
                                >
                                  {c.path}:{c.line}
                                </a>
                                <Flag warning>{c.side === "old" ? `Removed line ${c.line}` : `Line ${c.line}`}</Flag>
                                <span class="sp" />
                                <Button small variant="ghost" onClick={() => props.onRemove(c)}>
                                  Remove
                                </Button>
                              </div>
                              <pre class="request-hunk" tabindex="0" aria-label="Diff context">
                                <For each={hunkTail(c.hunk)}>
                                  {(l) => <span class={l.kind ? `request-hunk-${l.kind}` : ""}>{l.text}</span>}
                                </For>
                              </pre>
                              <p>{c.body}</p>
                            </li>
                          )}
                        </For>
                      </ul>
                      <details class="request-json">
                        <summary>review-comments.json</summary>
                        <pre tabindex="0" aria-label="review-comments.json contents">
                          {props.request.attachment}
                        </pre>
                      </details>
                    </>
                  ),
                },
              ]}
            />
            <div class="launch-foot">
              <div class="composer">
                <div class="composer-bar">
                  <label class="picker">
                    <span class="sr-only">Model</span>
                    <select name="model">
                      <For each={props.request.models}>{(m) => <option value={m} selected={m === props.request.model}>{m}</option>}</For>
                    </select>
                  </label>
                  <span class="sep" />
                  <label class="picker">
                    <span class="sr-only">Effort</span>
                    <select name="effort">
                      <option value="">Default effort</option>
                      <For each={props.request.efforts}>{(f) => <option value={f}>{f}</option>}</For>
                    </select>
                  </label>
                </div>
              </div>
              <div class="launch-actions">
                <Button onClick={close}>Cancel</Button>
                <div class="request-send">
                  <p class="request-why" id="req-why" role="status">
                    {current().why}
                  </p>
                  <button type="submit" class="btn btn-primary" aria-disabled={current().can_send ? "false" : "true"} aria-describedby="req-why">
                    Send to agent <kbd>⌘↵</kbd>
                  </button>
                </div>
              </div>
            </div>
          </form>
        }
      >
        {(done) => (
          <div class="request-done">
            <h3 id="request-sent-h" tabindex="-1">
              Sent to the agent
            </h3>
            <p class="text-muted text-sm">{done().meta}</p>
            <ol class="request-sent-list">
              <For each={done().comments.slice(0, 8)}>
                {(c) => (
                  <li>
                    <span>
                      {c.path}:{c.line}
                    </span>
                  </li>
                )}
              </For>
              <Show when={done().comments.length > 8}>
                <li>and {done().comments.length - 8} more</li>
              </Show>
            </ol>
            <div class="launch-actions">
              <Button onClick={close}>Close</Button>
              <a class="btn btn-primary" href={done().session_path}>
                Watch the agent
              </a>
            </div>
          </div>
        )}
      </Show>
    </Dialog>
  );
}

export function RaiseDialog(props: {
  open: boolean;
  api: string;
  tip: string;
  pending: number;
  onClose: () => void;
}) {
  const [result, setResult] = createSignal<RaiseResult>();
  const [busy, setBusy] = createSignal(false);
  const [failure, setFailure] = createSignal("");

  const raise = async () => {
    setBusy(true);
    setFailure("");
    try {
      setResult(await postForm<RaiseResult>(`${props.api}/raise`, new URLSearchParams({ sha: props.tip })));
    } catch (e) {
      setFailure(e instanceof Error ? e.message : "Raise failed");
    } finally {
      setBusy(false);
    }
  };

  return (
    <Dialog
      open={props.open}
      title="Raise PR"
      onClose={() => {
        setResult(undefined);
        props.onClose();
      }}
    >
      <Show when={props.pending > 0}>
        <p class="flag flag-warning">Raising discards your {plural(props.pending, "pending comment", "pending comments")}.</p>
      </Show>
      <div class="flex items-center gap-2">
        <Button variant="primary" disabled={busy()} onClick={() => void raise()}>
          Raise PR at this tip
        </Button>
        <span class="text-muted text-sm font-mono">{props.tip}</span>
      </div>
      <div class="raise-result" aria-live="polite">
        <Show when={failure()}>
          <p class="flag flag-warning">{failure()}</p>
        </Show>
        <Show when={result()}>
          {(r) => (
            <Show when={r().problem} fallback={<a href={r().prurl} target="_blank" rel="noopener">Pull request</a>}>
              <p class="flag flag-warning">{r().problem}</p>
            </Show>
          )}
        </Show>
      </div>
    </Dialog>
  );
}
