import { createSignal, For, Show } from "solid-js";
import { shortAge } from "../clock.ts";
import { invalidate } from "../stream.ts";
import type { Tray, TrayItem } from "../wire/view.ts";
import { Button } from "./button.tsx";
import { Flag } from "./flag.tsx";
import { Glyph } from "./glyph.tsx";

async function undo(item: TrayItem): Promise<void> {
  const body = new URLSearchParams({
    ticket: item.ticket,
    verb: item.verb,
    intent: String(item.id),
    from: "tray",
  });
  const res = await fetch("/verb/undo", { method: "POST", body });
  if (!res.ok) throw new Error(`undo ${item.verb}: ${res.status}`);
  invalidate();
}

function clock(at: string): string {
  return new Date(at).toLocaleTimeString([], { hour: "2-digit", minute: "2-digit", hour12: false });
}

/** Lists in-progress and recent verbs; in-progress ones can be undone, and an undo failure shows as an alert. */
export function TrayPanel(props: { tray: Tray }) {
  const [failure, setFailure] = createSignal("");

  const onUndo = async (item: TrayItem) => {
    setFailure("");
    try {
      await undo(item);
    } catch (err) {
      setFailure(err instanceof Error ? err.message : String(err));
    }
  };

  return (
    <div class="flex flex-col gap-3">
      <Show
        when={props.tray.in_progress.length > 0}
        fallback={<p class="m-0 text-muted">Nothing in progress</p>}
      >
        <section aria-label="In progress">
          <h2 class="mx-2 mt-0 mb-1 text-xs font-medium text-muted">In progress</h2>
          <ul class="m-0 flex list-none flex-col gap-1 p-0">
            <For each={props.tray.in_progress} keyed={(item) => item.id}>
              {(item) => (
                <li class="flex items-center gap-2">
                  <Glyph word={item().glyph} />
                  <span class="min-w-0 flex-1">
                    <Show
                      when={item().path}
                      fallback={
                        <>
                          {item().action} <span class="font-mono">{item().ref}</span>
                        </>
                      }
                    >
                      <a href={item().path}>
                        {item().action} <span class="font-mono">{item().ref}</span>
                      </a>
                    </Show>
                    <Show when={item().auto}>
                      {" "}
                      <Flag>auto</Flag>
                    </Show>{" "}
                    <span class="text-muted">
                      {item().phase} · <time datetime={item().since.stamp}>{shortAge(item().since.stamp)}</time>
                    </span>
                  </span>
                  <Show when={item().undo_until}>
                    <Button variant="ghost" small onClick={() => onUndo(item())}>
                      Undo
                    </Button>
                  </Show>
                </li>
              )}
            </For>
          </ul>
        </section>
      </Show>
      <Show when={failure()}>
        <p class="m-0 text-sm" role="alert">
          {failure()}
        </p>
      </Show>
      <section aria-label="Recent">
        <h2 class="mx-2 mt-0 mb-1 text-xs font-medium text-muted">Recent</h2>
        <ul class="m-0 flex list-none flex-col gap-1 p-0">
          <For each={props.tray.recent} keyed={(line) => `${line.at} ${line.ref} ${line.action}`}>
            {(line) => (
              <li>
                <time datetime={line().at} class="text-muted">
                  {clock(line().at)}
                </time>{" "}
                {line().action} <span class="font-mono">{line().ref}</span>{" "}
                <span class="text-muted">{line().phase}</span>
              </li>
            )}
          </For>
        </ul>
      </section>
      <a href="/activity">All activity &rsaquo;</a>
    </div>
  );
}
