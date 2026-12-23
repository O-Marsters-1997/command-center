import { For, Show } from "solid-js";
import { useParams } from "@solidjs/router";
import { DescriptionList } from "@cc/ui/description-list.tsx";
import { PageBar } from "@cc/ui/page-header.tsx";
import { ViewBoundary } from "../../components/layout/view-boundary.tsx";
import { useView } from "../../api/views.ts";
import type { WorkflowEventView, WorkflowPreview, WorkflowStepView } from "@cc/wire/view.ts";

const sectionHeading = "m-0 mb-2 text-sm font-semibold";
const list = "m-0 list-none rounded-lg border border-border-soft p-0";
const item = "px-3.5 py-2 text-sm not-first:border-t not-first:border-border-soft";

function StepDetail(props: { step: WorkflowStepView }) {
  return (
    <>
      <span class="ml-2 text-xs text-muted">
        {[
          props.step.command,
          props.step.model,
          props.step.effort && `${props.step.effort} effort`,
          props.step.tools.join(", "),
          props.step.judges && `judges ${props.step.judges}`,
        ]
          .filter(Boolean)
          .join(" · ")}
      </span>
      <Show when={props.step.routes.length}>
        <ul class="m-0 mt-1 list-none p-0 text-xs" aria-label={`Routes of ${props.step.name}`}>
          <For each={props.step.routes} keyed={false}>
            {(route) => (
              <li data-verdict={route().verdict}>
                {route().verdict} → {route().to}
                <Show when={route().commits}>
                  <span class="text-muted"> · commits</span>
                </Show>
              </li>
            )}
          </For>
        </ul>
      </Show>
    </>
  );
}

function EventItem(props: { event: WorkflowEventView }) {
  return (
    <li class={item} data-event={props.event.name}>
      <span class="font-medium">{props.event.name}</span>
      <Show when={props.event.step} fallback={<span class="ml-2 text-xs">→ {props.event.carries_on}</span>}>
        {(step) => <StepDetail step={step()} />}
      </Show>
    </li>
  );
}

function Body(props: { page: WorkflowPreview }) {
  return (
    <>
      <PageBar
        title={props.page.name}
        mono
        crumb="Workflow preview ›"
        sub={props.page.revision ? `Diff against revision ${props.page.revision}` : "New workflow"}
      />
      <Show when={props.page.max_fix_rounds !== null}>
        <section class="mb-6" aria-labelledby="wf-rules">
          <h2 id="wf-rules" class={sectionHeading}>
            Rules
          </h2>
          <DescriptionList>
            <dt>Max fix rounds</dt>
            <dd>{props.page.max_fix_rounds}</dd>
          </DescriptionList>
        </section>
      </Show>
      <section class="mb-6" aria-labelledby="wf-steps">
        <h2 id="wf-steps" class={sectionHeading}>
          Steps
        </h2>
        <ol class={list}>
          <For each={props.page.steps} keyed={false}>
            {(step) => (
              <li class={item} data-step={step().name}>
                <span class="font-medium">{step().name}</span>
                <StepDetail step={step()} />
              </li>
            )}
          </For>
        </ol>
      </section>
      <Show when={props.page.events.length}>
        <section class="mb-6" aria-labelledby="wf-events">
          <h2 id="wf-events" class={sectionHeading}>
            Events
          </h2>
          <ul class={list}>
            <For each={props.page.events} keyed={false}>
              {(event) => <EventItem event={event()} />}
            </For>
          </ul>
        </section>
      </Show>
      <section class="mb-6" aria-labelledby="wf-diff">
        <h2 id="wf-diff" class={sectionHeading}>
          Diff
        </h2>
        <Show when={props.page.diff} fallback={<p class="text-sm text-muted">No changes.</p>}>
          <pre class="m-0 overflow-x-auto rounded-lg border border-border-soft p-3 font-mono text-xs">
            {props.page.diff}
          </pre>
        </Show>
      </section>
    </>
  );
}

export default function WorkflowPreviewPage() {
  const params = useParams();
  const page = useView<WorkflowPreview>(() => `/workflows/preview/${params.token}`, "name");
  return (
    <section data-route="workflow-preview" data-component="workflow-preview">
      <ViewBoundary label="This preview">
        <Body page={page} />
      </ViewBoundary>
    </section>
  );
}
