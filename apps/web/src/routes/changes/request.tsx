import { createEffect, createSignal, For, Show } from "solid-js";
import {
  composer,
  composerBar,
  launchActions,
  launchFoot,
  launchForm,
  launchSection,
  launchSectionTitle,
  picker,
} from "../../lib/launch-styles.ts";
import { Separator } from "@cc/ui/separator.tsx";
import { Button, button } from "@cc/ui/button.tsx";
import { Dialog } from "@cc/ui/dialog.tsx";
import { Kbd } from "@cc/ui/kbd.tsx";
import { Select } from "@cc/ui/select.tsx";
import { Textarea } from "@cc/ui/textarea.tsx";
import { Badge } from "@cc/ui/badge.tsx";
import { Tabs } from "@cc/ui/tabs.tsx";
import { hunkTail, plural } from "./logic.ts";
import { get, postJson } from "../../api/client.ts";
import type { PendingComment, RaiseResult, RequestChanges, SentRequest } from "@cc/wire/view.ts";

const previewDelayMs = 300;

const hunkTone = { added: "bg-s-done-soft", deleted: "bg-s-failed-soft", "": "" };

const sentItem =
  "flex items-center gap-2 px-2 py-0.5 text-fg-2 font-mono text-xs motion-safe:animate-[request-rise_260ms_var(--ease-out)_both] [animation-delay:calc(var(--i)*50ms+260ms)]";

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
          const next = await get<RequestChanges>(`/api${props.api}/request?note=${encodeURIComponent(note())}`);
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
      setSent(await postJson<SentRequest>(`/api${props.api}/request`, new FormData(form)));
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
            class={launchForm}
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
            <p id="req-sub" class="mt-0.5 text-muted font-mono text-xs">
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
                      <section class={launchSection}>
                        <h3 class={launchSectionTitle}>
                          <label for="request-note">Request changes text</label>
                          <span class="text-muted">
                            {props.request.comments.length > 0 ? "optional when there are comments" : "required with no comments"}
                          </span>
                        </h3>
                        <Textarea
                          id="request-note"
                          name="note"
                          class="min-h-18 px-3 py-2"
                          rows="3"
                          autofocus
                          placeholder="Anything the comments don't cover?"
                          value={note()}
                          onInput={(e) => setNote(e.currentTarget.value)}
                        />
                      </section>
                      <section class={launchSection}>
                        <h3 class={launchSectionTitle} id="request-pre-h">
                          Prompt sent to the agent<span class="text-muted">your text is highlighted</span>
                        </h3>
                        <pre
                          class="max-h-64 p-3 overflow-auto border border-border rounded-sm bg-surface-2 text-fg-2 font-mono text-xs leading-read wrap-anywhere whitespace-pre-wrap"
                          tabindex="0"
                          aria-labelledby="request-pre-h"
                        >
                          <span class="g">{current().preview.before}</span>
                          <Show when={current().preview.note}>
                            <span class="px-0.5 py-px rounded-xs bg-accent-soft text-fg box-decoration-clone">{current().preview.note}</span>
                            <span class="g">{current().preview.after}</span>
                          </Show>
                        </pre>
                      </section>
                      <Show when={props.request.comments.length > 0}>
                        <section class={launchSection}>
                          <h3 class={launchSectionTitle}>
                            Attached<span class="text-muted">stored beside the run, not pasted into the prompt</span>
                          </h3>
                          <div class="flex items-center gap-2 px-3 py-2 border border-border rounded-sm">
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
                      <ul class="grid gap-3">
                        <For
                          each={props.request.comments}
                          fallback={
                            <li class="text-muted text-sm">No comments yet. Add one with the + beside a diff line.</li>
                          }
                        >
                          {(c) => (
                            <li class="grid gap-2 p-3 border border-border border-l-3 border-l-s-running rounded-sm">
                              <div class="flex items-center gap-2">
                                <a
                                  class="min-w-0 overflow-hidden text-accent font-mono text-xs text-ellipsis whitespace-nowrap"
                                  href={`#c-${c.id}`}
                                  onClick={() => {
                                    close();
                                    props.onGoto(c);
                                  }}
                                >
                                  {c.path}:{c.line}
                                </a>
                                <Badge variant="warning">{c.side === "old" ? `Removed line ${c.line}` : `Line ${c.line}`}</Badge>
                                <span class="flex-1" />
                                <Button small variant="ghost" onClick={() => props.onRemove(c)}>
                                  Remove
                                </Button>
                              </div>
                              <pre
                                class="overflow-auto border border-border-soft rounded-xs font-mono text-xs leading-[1.55]"
                                tabindex="0"
                                aria-label="Diff context"
                              >
                                <For each={hunkTail(c.hunk)}>
                                  {(l) => <span class={`block px-2 whitespace-pre ${hunkTone[l.kind]}`}>{l.text}</span>}
                                </For>
                              </pre>
                              <p class="text-sm whitespace-pre-wrap">{c.body}</p>
                            </li>
                          )}
                        </For>
                      </ul>
                      <details class="mt-4 text-xs">
                        <summary class="text-fg-2 font-mono cursor-pointer">review-comments.json</summary>
                        <pre
                          class="max-h-56 mt-2 p-3 overflow-auto rounded-sm bg-surface-2 font-mono wrap-anywhere whitespace-pre-wrap"
                          tabindex="0"
                          aria-label="review-comments.json contents"
                        >
                          {props.request.attachment}
                        </pre>
                      </details>
                    </>
                  ),
                },
              ]}
            />
            <div class={launchFoot}>
              <div class={`${composer} mb-3`}>
                <div class={composerBar}>
                  <span class={picker}>
                    <Select
                      variant="bare"
                      name="model"
                      label="Model"
                      value={props.request.model}
                      options={props.request.models.map((m) => ({ value: m, label: m }))}
                    />
                  </span>
                  <Separator />
                  <span class={picker}>
                    <Select
                      variant="bare"
                      name="effort"
                      label="Effort"
                      options={[{ value: "", label: "Default effort" }, ...props.request.efforts.map((f) => ({ value: f, label: f }))]}
                    />
                  </span>
                </div>
              </div>
              <div class={launchActions}>
                <Button onClick={close}>Cancel</Button>
                <div class="flex flex-1 items-center justify-end gap-2 max-[760px]:flex-wrap">
                  <p class="m-0 mr-auto text-fg-2 text-xs max-[760px]:mr-0 max-[760px]:mb-1 max-[760px]:basis-full" id="req-why" role="status">
                    {current().why}
                  </p>
                  <button type="submit" class={button({ variant: "primary" })} aria-disabled={current().can_send ? "false" : "true"} aria-describedby="req-why">
                    Send to agent <Kbd>⌘↵</Kbd>
                  </button>
                </div>
              </div>
            </div>
          </form>
        }
      >
        {(done) => (
          <div class="grid justify-items-center gap-2 pt-6 px-6 pb-5 text-center">
            <h3 id="request-sent-h" class="mt-2 text-lg font-semibold tracking-display focus-visible:shadow-none" tabindex="-1">
              Sent to the agent
            </h3>
            <p class="text-muted text-sm">{done().meta}</p>
            <ol class="grid gap-0.5 w-[min(28rem,100%)] max-h-44 my-3 overflow-auto text-left">
              <For each={done().comments.slice(0, 8)}>
                {(c) => (
                  <li class={sentItem}>
                    <span>
                      {c.path}:{c.line}
                    </span>
                  </li>
                )}
              </For>
              <Show when={done().comments.length > 8}>
                <li class={sentItem}>and {done().comments.length - 8} more</li>
              </Show>
            </ol>
            <div class={launchActions}>
              <Button onClick={close}>Close</Button>
              <a class={button({ variant: "primary" })} href={done().session_path}>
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
      setResult(await postJson<RaiseResult>(`/api${props.api}/raise`, new URLSearchParams({ sha: props.tip })));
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
