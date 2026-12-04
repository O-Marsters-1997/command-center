import { Errored, For, Loading, Show } from "solid-js";
import { clockTime } from "../../lib/activity-query.ts";
import { shortAge } from "../../primitives/clock.ts";
import { railHeading } from "./styles.ts";
import { Button, button } from "@cc/ui/button.tsx";
import { Badge } from "@cc/ui/badge.tsx";
import { StatusDot } from "@cc/ui/status-dot.tsx";
import { EmptyState } from "@cc/ui/empty-state.tsx";
import { Popover } from "@cc/ui/popover.tsx";
import { Skeleton } from "@cc/ui/skeleton.tsx";
import { createVerb } from "../../api/actions.ts";
import { useView } from "../../api/views.ts";
import type { Tray, TrayItem } from "@cc/wire/view.ts";

function InProgress(props: { item: TrayItem }) {
  const undo = createVerb(() => ({
    ticket: props.item.ticket,
    verb: props.item.verb,
    intent: String(props.item.id),
    from: "tray",
  }), "/api/verb/undo");
  return (
    <li class="flex items-center gap-2">
      <StatusDot word={props.item.glyph} />
      <span class="min-w-0 flex-1">
        <Show
          when={props.item.path}
          fallback={
            <>
              {props.item.action} <span class="font-mono">{props.item.ref}</span>
            </>
          }
        >
          <a href={props.item.path}>
            {props.item.action} <span class="font-mono">{props.item.ref}</span>
          </a>
        </Show>
        <Show when={props.item.auto}>
          {" "}
          <Badge variant="flag">auto</Badge>
        </Show>{" "}
        <span class="text-muted">
          {props.item.phase} · {shortAge(props.item.since.stamp)}
        </span>
      </span>
      <Show when={props.item.undo_until}>
        <Button variant="ghost" small onClick={undo.run}>
          Undo
        </Button>
        <Show when={undo.error()}>{(message) => <span role="alert">{message()}</span>}</Show>
      </Show>
    </li>
  );
}

function Body(props: { tray: Tray }) {
  return (
    <>
      <Show
        when={props.tray.in_progress.length > 0}
        fallback={<EmptyState class="m-0">Nothing in progress</EmptyState>}
      >
        <section aria-label="In progress">
          <h2 class={railHeading}>In progress</h2>
          <ul class="m-0 flex list-none flex-col gap-1 p-0">
            <For each={props.tray.in_progress}>{(item) => <InProgress item={item} />}</For>
          </ul>
        </section>
      </Show>
      <section aria-label="Recent">
        <h2 class={railHeading}>Recent</h2>
        <ul class="m-0 flex list-none flex-col gap-1 p-0">
          <For each={props.tray.recent}>
            {(line) => (
              <li>
                <time datetime={line.at} class="text-muted">
                  {clockTime(line.at)}
                </time>{" "}
                {line.action} <span class="font-mono">{line.ref}</span>{" "}
                <span class="text-muted">{line.phase}</span>
              </li>
            )}
          </For>
        </ul>
      </section>
      <a href="/activity">All activity ›</a>
    </>
  );
}

function ActivityPopover(props: { tray?: Tray; failed?: boolean }) {
  const count = () => props.tray?.in_progress.length ?? 0;
  return (
    <Popover
      triggerId="activity-button"
      triggerClass={button({ variant: "ghost", small: true })}
      label={count() > 0 ? `Activity, ${count()} in progress` : "Activity"}
      trigger={
        <>
          <StatusDot word={count() > 0 ? (props.tray?.glyph ?? "done") : "done"} />
          <span>Activity</span>
          <Show when={count() > 0}>
            <span class="ml-auto text-xs font-normal whitespace-nowrap text-meta min-[760px]:group-data-[collapsed]/app:hidden">
              {count()}
            </span>
          </Show>
        </>
      }
    >
      <div id="activity-tray-body" class="flex flex-col gap-3">
        <Show
          when={props.tray}
          fallback={
            <Show when={props.failed} fallback={<Skeleton label="Loading activity" />}>
              <p role="alert">Activity failed to load.</p>
            </Show>
          }
        >
          {(tray) => <Body tray={tray()} />}
        </Show>
      </div>
    </Popover>
  );
}

export function ActivityTray() {
  const view = useView<Tray>(() => "/activity/tray", "id");

  return (
    <Errored fallback={<ActivityPopover failed />}>
      <Loading fallback={<ActivityPopover />}>
        <ActivityPopover tray={view} />
      </Loading>
    </Errored>
  );
}
