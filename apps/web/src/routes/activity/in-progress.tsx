import { createSignal, For, Show } from "solid-js";
import type { ActivityProgress, TrayItem } from "@cc/wire/view.ts";
import { AlertDialog } from "@cc/ui/alert-dialog.tsx";
import { Alert } from "@cc/ui/alert.tsx";
import { Badge } from "@cc/ui/badge.tsx";
import { Button } from "@cc/ui/button.tsx";
import { SectionHead } from "@cc/ui/section-head.tsx";
import { StatusDot } from "@cc/ui/status-dot.tsx";
import { postUndo } from "../../api/actions.ts";

export function InProgress(props: { items: TrayItem[]; progress: ActivityProgress }) {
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
      <section id="in-progress" data-part="ac-progress">
        <SectionHead title={props.progress.title} count={props.progress.count} />
        <ul class="m-0 flex list-none flex-col rounded-md border border-border-soft bg-surface p-0">
          <For
            each={props.items}
            keyed={(item) => item.id}
            fallback={<li class="p-4 text-sm text-muted">{props.progress.empty}</li>}
          >
            {(item) => (
              <li class="flex items-start gap-3 border-b border-border-soft px-3 py-2.5 last:border-b-0">
                <StatusDot word={item().glyph} />
                <div class="min-w-0 flex-1">
                  <div class="flex items-baseline gap-2">
                    <span class="min-w-0 flex-1 truncate">
                      <b class="font-semibold">{item().action}</b>{" "}
                      <Show when={item().path} fallback={item().title}>
                        <a href={item().path}>{item().title}</a>
                      </Show>
                      <Show when={item().auto}>
                        {" "}
                        <Badge variant="flag">auto</Badge>
                      </Show>
                    </span>
                    <span class="font-mono text-xs text-muted">{item().ref}</span>
                  </div>
                  <p class="m-0 text-sm text-muted">
                    <b class="font-medium text-fg-2">{item().phase}</b> {item().detail}
                  </p>
                  <ol class="m-0 mt-1 flex list-none flex-wrap gap-x-3 p-0 text-xs text-muted" aria-label="Steps">
                    <For each={item().trail}>
                      {(step) => (
                        <li>
                          <span class="font-mono">{step.offset}</span> {step.phase}
                        </li>
                      )}
                    </For>
                  </ol>
                </div>
                <Show when={item().undo_until}>
                  <Button small onClick={() => setAsked(item())}>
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
