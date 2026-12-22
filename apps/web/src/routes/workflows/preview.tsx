import { For, Show } from "solid-js";
import { useParams } from "@solidjs/router";
import { DescriptionList } from "@cc/ui/description-list.tsx";
import { PageBar } from "@cc/ui/page-header.tsx";
import { ViewBoundary } from "../../components/layout/view-boundary.tsx";
import { useView } from "../../api/views.ts";
import type { WorkflowPreview } from "@cc/wire/view.ts";

const sectionHeading = "m-0 mb-2 text-sm font-semibold";

function Body(props: { page: WorkflowPreview }) {
  return (
    <>
      <PageBar
        title={props.page.name}
        mono
        crumb="Workflow preview ›"
        sub={props.page.revision ? `Diff against revision ${props.page.revision}` : "New workflow"}
      />
      <section class="mb-6" aria-labelledby="wf-rules">
        <h2 id="wf-rules" class={sectionHeading}>
          Rules
        </h2>
        <DescriptionList>
          <dt>Max fix rounds</dt>
          <dd>{props.page.rules.max_fix_rounds}</dd>
          <dt>Red CI</dt>
          <dd>{props.page.rules.red_ci || "none"}</dd>
          <dt>Review comments</dt>
          <dd>{props.page.rules.review_comments || "none"}</dd>
          <dt>Conflicts</dt>
          <dd>{props.page.rules.conflicts || "none"}</dd>
          <dt>Messages</dt>
          <dd>{props.page.rules.messages || "none"}</dd>
        </DescriptionList>
      </section>
      <section class="mb-6" aria-labelledby="wf-steps">
        <h2 id="wf-steps" class={sectionHeading}>
          Steps
        </h2>
        <ol class="m-0 list-none rounded-lg border border-border-soft p-0">
          <For each={props.page.steps} keyed={false}>
            {(step) => (
              <li class="px-3.5 py-2 text-sm not-first:border-t not-first:border-border-soft" data-step={step().name}>
                <span class="font-medium">{step().name}</span>
                <span class="ml-2 text-xs text-muted">
                  {[step().command, step().model, step().tools.join(", "), step().judges && `judges ${step().judges}`]
                    .filter(Boolean)
                    .join(" · ")}
                </span>
                <Show when={step().routes.length}>
                  <ul class="m-0 mt-1 list-none p-0 text-xs" aria-label={`Routes of ${step().name}`}>
                    <For each={step().routes} keyed={false}>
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
              </li>
            )}
          </For>
        </ol>
      </section>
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
