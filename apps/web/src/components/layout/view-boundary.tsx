import { createEffect, Errored, Loading, Show } from "solid-js";
import type { JSX } from "@solidjs/web";
import { Alert } from "@cc/ui/alert.tsx";
import { Button } from "@cc/ui/button.tsx";
import { Skeleton } from "@cc/ui/skeleton.tsx";
import { settledStreamSeq } from "../../api/stream.ts";

function Failed(props: { label: string; error: unknown; reset: () => void; compact?: boolean | undefined }) {
  let first = true;
  createEffect(
    () => settledStreamSeq(),
    () => {
      if (first) {
        first = false;
        return;
      }
      props.reset();
    },
    { name: "view-boundary-retry" },
  );
  const text = () => (props.error instanceof Error ? props.error.message : String(props.error));
  return (
    <Show
      when={!props.compact}
      fallback={
        <p class="flex items-center gap-2 px-2 text-sm text-meta" data-component="view-boundary" role="alert">
          {props.label} failed to load: {text()}
          <Button small variant="ghost" onClick={props.reset}>
            Retry
          </Button>
        </p>
      }
    >
      <Alert word="failed">
        {props.label} failed to load: {text()}
        <Button small onClick={props.reset}>
          Retry
        </Button>
      </Alert>
    </Show>
  );
}

export function ViewBoundary(props: { label: string; compact?: boolean; children: JSX.Element }) {
  return (
    <Errored
      fallback={(err, reset) => (
        <Failed label={props.label} error={err()} reset={reset} compact={props.compact} />
      )}
    >
      <Loading fallback={props.compact ? undefined : <Skeleton label={`Loading ${props.label}`} />}>
        {props.children}
      </Loading>
    </Errored>
  );
}
