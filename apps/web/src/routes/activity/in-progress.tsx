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
      <section id="in-progress" data-component="in-progress" data-part="ac-progress">
        <SectionHead
          title={props.progress.title}
          count={props.progress.count}
          aside={props.progress.aside}
        />
        <ul class="m-0 flex list-none flex-col overflow-hidden rounded-lg bg-raised p-0 shadow-hairline-outer">
          <For
            each={props.items}
            keyed={(item) => item.id}
            fallback={<li class="px-3.5 py-4 text-sm text-muted">{props.progress.empty}</li>}
          >
            {(item) => (
              <li class="grid grid-cols-[14px_minmax(0,1fr)_auto] items-start gap-x-3 border-b border-border-soft px-3.5 py-3 last:border-b-0">
                <StatusDot word={item().glyph} />
                <div class="flex min-w-0 flex-col gap-0.5">
                  <div class="flex min-w-0 items-baseline gap-2 font-medium text-fg">
                    <span class="min-w-0 truncate">
                      <b class="font-semibold">{item().action}</b>{" "}
                      <Show when={item().path} fallback={item().title}>
                        <a href={item().path}>{item().title}</a>
                      </Show>
                      <Show when={item().auto}>
                        {" "}
                        <Badge variant="flag">auto</Badge>
                      </Show>
                    </span>
                    <span class="flex-none text-sm font-normal tabular-nums text-meta">{item().ref}</span>
                  </div>
                  <p class="m-0 flex flex-wrap gap-x-1.5 text-sm text-muted">
                    <b class="font-medium text-fg-2">{item().phase}</b>
                    <span>{item().detail}</span>
                  </p>
                  <ol class="m-0 mt-1 flex list-none flex-wrap gap-x-3.5 gap-y-1 p-0 text-sm text-meta" aria-label="Steps">
                    <For each={item().trail}>
                      {(step) => (
                        <li class="inline-flex gap-1.5">
                          <span class="text-xs text-muted">{step.offset}</span>
                          {step.phase}
                        </li>
                      )}
                    </For>
                  </ol>
                </div>
                <Show when={item().undo_until}>
                  <Button small class="self-center" onClick={() => setAsked(item())}>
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
        title={asked()?.withdraw.title ?? ""}
        body={asked()?.withdraw.body ?? ""}
        risk={asked()?.withdraw.risk.map((r): [string, string] => [r.label, r.value]) ?? []}
        action={asked()?.withdraw.action ?? ""}
        onConfirm={withdraw}
        onCancel={() => setAsked(undefined)}
      />
    </>
  );
}
