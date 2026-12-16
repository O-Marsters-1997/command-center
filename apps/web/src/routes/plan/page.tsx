import { createSignal, For, Show } from "solid-js";
import { useParams } from "@solidjs/router";
import { Button } from "@cc/ui/button.tsx";
import { Textarea } from "@cc/ui/textarea.tsx";
import { PageBar } from "@cc/ui/page-header.tsx";
import type { PlanPage } from "@cc/wire/view.ts";
import { createVerb } from "../../api/actions.ts";
import { useView } from "../../api/views.ts";
import { ViewBoundary } from "../../components/layout/view-boundary.tsx";

const sectionHeading = "m-0 mb-2 text-sm font-semibold";

const verbPath: Record<string, { label: string; segment: string; variant: "default" | "primary" | "danger" }> = {
  "approve-plan": { label: "Approve", segment: "approve", variant: "primary" },
  "request-plan-changes": { label: "Request changes", segment: "request-changes", variant: "default" },
  "discard-plan": { label: "Discard", segment: "discard", variant: "danger" },
};

function Verb(props: { feature: string; verb: string; note: string }) {
  const spec = () => verbPath[props.verb];
  const action = createVerb(
    () => ({ note: props.note }),
    () => `/api/plans/${encodeURIComponent(props.feature)}/${spec()?.segment ?? ""}`,
  );
  return (
    <Show when={spec()}>
      {(s) => (
        <Button
          variant={s().variant}
          error={action.error() ?? ""}
          disabled={props.verb === "request-plan-changes" && props.note.trim() === ""}
          onClick={action.run}
        >
          {s().label}
        </Button>
      )}
    </Show>
  );
}

function Body(props: { page: PlanPage }) {
  const [note, setNote] = createSignal("", { name: "plan-note" });
  return (
    <>
      <PageBar
        title={props.page.feature}
        crumb="Plan ›"
        sub={`Version ${props.page.version} · ${props.page.state} · planner ${props.page.planner.name} r${props.page.planner.revision}`}
      />
      <Show when={props.page.refusal}>
        <p class="mb-6 text-sm text-s-failed-ink" role="alert">
          {props.page.refusal}
        </p>
      </Show>
      <section class="mb-6" aria-labelledby="plan-tickets">
        <h2 id="plan-tickets" class={sectionHeading}>
          Tickets
        </h2>
        <ol class="m-0 list-none rounded-lg border border-border-soft p-0">
          <For each={props.page.tickets} keyed={false}>
            {(ticket) => (
              <li class="px-3.5 py-3 text-sm not-first:border-t not-first:border-border-soft" data-ticket={ticket().key}>
                <div class="font-medium">
                  {ticket().key} · {ticket().title}
                </div>
                <div class="text-xs text-muted">
                  {ticket().repo}
                  <Show when={ticket().blocked_by.length > 0}> · blocked by {ticket().blocked_by.join(", ")}</Show>
                </div>
                <pre class="m-0 mt-2 font-sans text-sm whitespace-pre-wrap">{ticket().body}</pre>
              </li>
            )}
          </For>
        </ol>
      </section>
      <section class="mb-6" aria-labelledby="plan-graph">
        <h2 id="plan-graph" class={sectionHeading}>
          Order
        </h2>
        <ul class="m-0 list-none p-0 text-sm" data-component="plan-graph">
          <For each={props.page.graph.edges} keyed={false}>
            {(edge) => (
              <li>
                {edge()[0]} → {edge()[1]}
              </li>
            )}
          </For>
        </ul>
      </section>
      <section class="mb-6" aria-labelledby="plan-timeline">
        <h2 id="plan-timeline" class={sectionHeading}>
          Planner
        </h2>
        <ol class="m-0 list-none p-0 text-sm" data-component="plan-timeline">
          <For each={props.page.timeline} keyed={false}>
            {(entry) => (
              <li>
                {entry().step} · {entry().verdict || "running"}
              </li>
            )}
          </For>
        </ol>
      </section>
      <section class="mb-6" aria-labelledby="plan-versions">
        <h2 id="plan-versions" class={sectionHeading}>
          Versions
        </h2>
        <ul class="m-0 list-none p-0 text-sm">
          <For each={props.page.versions} keyed={false}>
            {(v) => (
              <li>
                v{v().version} · {v().state}
              </li>
            )}
          </For>
        </ul>
      </section>
      <Show when={props.page.verbs.length > 0}>
        <section class="flex flex-col gap-3" aria-label="Decide">
          <Textarea
            aria-label="What should change"
            placeholder="What should change (needed to request changes)"
            value={note()}
            onInput={(e) => setNote(e.currentTarget.value)}
          />
          <div class="flex flex-wrap gap-2">
            <For each={props.page.verbs} keyed={false}>
              {(verb) => <Verb feature={props.page.feature} verb={verb()} note={note()} />}
            </For>
          </div>
        </section>
      </Show>
    </>
  );
}

export default function PlanRoute() {
  const params = useParams<{ feature: string }>();
  const page = useView<PlanPage>(() => `/plans/${encodeURIComponent(params.feature ?? "")}`, "feature");
  return (
    <section data-route="plan" data-component="plan">
      <ViewBoundary label="This plan">
        <Body page={page} />
      </ViewBoundary>
    </section>
  );
}
