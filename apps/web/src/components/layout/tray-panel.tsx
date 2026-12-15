import { createSignal, For, Show } from "solid-js";
import type { Tray, TrayItem } from "@cc/wire/view.ts";
import { Badge } from "@cc/ui/badge.tsx";
import { Button } from "@cc/ui/button.tsx";
import { EmptyState } from "@cc/ui/empty-state.tsx";
import { StatusDot } from "@cc/ui/status-dot.tsx";

function clock(at: string): string {
  return new Date(at).toLocaleTimeString([], { hour: "2-digit", minute: "2-digit", hour12: false });
}

/** Lists in-progress and recent verbs; in-progress ones can be undone, and an undo failure shows as an alert. */
export function TrayPanel(props: {
  tray: Tray;
  age: (stamp: string) => string;
  onUndo: (item: TrayItem) => Promise<void>;
}) {
  const [failure, setFailure] = createSignal("");

  const undo = async (item: TrayItem) => {
    setFailure("");
    try {
      await props.onUndo(item);
    } catch (err) {
      setFailure(err instanceof Error ? err.message : String(err));
    }
  };

  return (
    <div class="flex flex-col gap-3" data-component="tray-panel">
      <Show
        when={props.tray.in_progress.length > 0}
        fallback={<EmptyState class="m-0">Nothing in progress</EmptyState>}
      >
        <section aria-label="In progress">
          <h2 class="mx-2 mt-0 mb-1 text-xs font-medium text-muted">In progress</h2>
          <ul class="m-0 flex list-none flex-col gap-1 p-0">
            <For each={props.tray.in_progress} keyed={(item) => item.id}>
              {(item) => (
                <li class="flex items-center gap-2">
                  <StatusDot word={item().glyph} />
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
                      <Badge variant="flag">auto</Badge>
                    </Show>{" "}
                    <span class="text-muted">
                      {item().phase} · <time datetime={item().since.stamp}>{props.age(item().since.stamp)}</time>
                    </span>
                  </span>
                  <Show when={item().undo_until}>
                    <Button variant="ghost" small onClick={() => undo(item())}>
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
