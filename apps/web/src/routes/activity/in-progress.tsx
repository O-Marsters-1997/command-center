import { createSignal, For, Show } from "solid-js";
import type { TrayItem } from "@cc/wire/view.ts";
import { AlertDialog } from "@cc/ui/alert-dialog.tsx";
import { Alert } from "@cc/ui/alert.tsx";
import { Badge } from "@cc/ui/badge.tsx";
import { Button } from "@cc/ui/button.tsx";
import { StatusDot } from "@cc/ui/status-dot.tsx";
import { postUndo } from "../../api/actions.ts";
import { shortAge } from "../../primitives/clock.ts";

export function InProgress(props: { items: TrayItem[] }) {
  const [asked, setAsked] = createSignal<TrayItem | undefined>(undefined, {
    name: "withdraw-asked",
  });
  const [failure, setFailure] = createSignal("", { name: "withdraw-failure" });

  const withdraw = async () => {
    const item = asked();
    setAsked(undefined);
    if (!item) return;
    setFailure("");
    try {
      await postUndo({
        ticket: item.ticket,
        verb: item.verb,
        intent: String(item.id),
        from: "tray",
      });
    } catch (err) {
      setFailure(err instanceof Error ? err.message : String(err));
    }
  };

  return (
    <>
      <Show when={props.items.length > 0}>
        <section id="in-progress" class="mb-4" aria-labelledby="in-progress-h">
          <h2 id="in-progress-h" class="m-0 mb-1 text-sm font-medium text-fg">
            In progress
          </h2>
          <ul class="m-0 flex list-none flex-col p-0">
            <For each={props.items} keyed={(item) => item.id}>
              {(item) => (
                <li class="flex min-h-[46px] items-center gap-3 border-b border-border-soft px-2">
                  <StatusDot word={item().glyph} />
                  <span class="min-w-0 flex-1 truncate">
                    <Show
                      when={item().path}
                      fallback={
                        <>
                          {item().action}{" "}
                          <span class="font-mono text-xs">{item().ref}</span>
                        </>
                      }
                    >
                      <a href={item().path}>
                        {item().action}{" "}
                        <span class="font-mono text-xs">{item().ref}</span>
                      </a>
                    </Show>
                    <Show when={item().auto}>
                      {" "}
                      <Badge variant="flag">auto</Badge>
                    </Show>{" "}
                    <span class="text-xs text-muted">
                      {item().phase} ·{" "}
                      <time datetime={item().since.stamp}>
                        {shortAge(item().since.stamp)}
                      </time>
                    </span>
                  </span>
                  <Show when={item().undo_until}>
                    <Button
                      variant="ghost"
                      small
                      onClick={() => setAsked(item())}
                    >
                      Withdraw
                    </Button>
                  </Show>
                </li>
              )}
            </For>
          </ul>
          <Show when={failure()}>
            <Alert word="failed">{failure()}</Alert>
          </Show>
        </section>
      </Show>
      <AlertDialog
        open={asked() !== undefined}
        title={`Withdraw ${asked()?.action ?? ""}`}
        body="The action has not run yet. Withdrawing it keeps the ticket as it is."
        risk={[
          ["Ticket", asked()?.ref ?? ""],
          ["Phase", asked()?.phase ?? ""],
        ]}
        action="Withdraw"
        onConfirm={withdraw}
        onCancel={() => setAsked(undefined)}
      />
    </>
  );
}
