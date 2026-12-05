import { Errored, For, Loading, Show } from "solid-js";
import { useParams } from "@solidjs/router";
import { Alert } from "@cc/ui/alert.tsx";
import { Collapsible } from "@cc/ui/collapsible.tsx";
import { DescriptionList } from "@cc/ui/description-list.tsx";
import { EmptyState } from "@cc/ui/empty-state.tsx";
import { PageBar } from "@cc/ui/page-header.tsx";
import { Skeleton } from "@cc/ui/skeleton.tsx";
import { StatusDot } from "@cc/ui/status-dot.tsx";
import { Table } from "@cc/ui/table.tsx";
import { useView } from "../../api/views.ts";
import { shortAge } from "../../primitives/clock.ts";
import type { RepoPage, Row } from "@cc/wire/view.ts";

const sectionHeading = "m-0 mb-2 text-sm font-semibold";

function Kpis(props: { page: RepoPage }) {
  return (
    <ul class="m-0 mb-6 grid list-none grid-cols-3 gap-4 p-0 max-phone:grid-cols-1" aria-label="repo figures">
      <For each={props.page.kpis}>
        {(kpi) => (
          <li class="rounded-lg border border-border-soft p-3">
            <div class="text-xs text-muted">{kpi.label}</div>
            <div class="text-lg font-semibold tabular-nums">{kpi.value}</div>
          </li>
        )}
      </For>
    </ul>
  );
}

function Checks(props: { page: RepoPage }) {
  return (
    <section class="mb-6" aria-labelledby="repo-checks">
      <h2 id="repo-checks" class={sectionHeading}>
        Checks
      </h2>
      <ul class="m-0 list-none rounded-lg border border-border-soft p-0">
        <For each={props.page.checks}>
          {(step) => (
            <li class="flex min-h-10 items-center gap-2 px-3.5 text-sm not-first:border-t not-first:border-border-soft">
              <StatusDot word={step.glyph}>{step.label}</StatusDot>
              <span class="ml-auto text-xs text-muted">{step.meta}</span>
            </li>
          )}
        </For>
      </ul>
    </section>
  );
}

function Worktrees(props: { page: RepoPage }) {
  return (
    <section class="mb-6" aria-labelledby="repo-worktrees">
      <h2 id="repo-worktrees" class={sectionHeading}>
        Worktrees
      </h2>
      <Show when={props.page.worktrees.length} fallback={<EmptyState>No worktrees.</EmptyState>}>
        <Table label="worktrees" ledger>
          <thead>
            <tr>
              <th scope="col">Path</th>
              <th scope="col">Ref</th>
              <th scope="col">Session</th>
              <th scope="col" class="text-right">
                Size
              </th>
              <th scope="col" class="text-right">
                Age
              </th>
            </tr>
          </thead>
          <tbody>
            <For each={props.page.worktrees} keyed={false}>
              {(wt) => (
                <tr>
                  <th scope="row" class="font-mono text-xs font-normal">
                    <StatusDot word={wt().glyph}>{wt().path}</StatusDot>
                  </th>
                  <td class="font-mono text-xs">{wt().ref}</td>
                  <td>{wt().session}</td>
                  <td class="text-right tabular-nums">{wt().size}</td>
                  <td class="text-right tabular-nums">{wt().age}</td>
                </tr>
              )}
            </For>
          </tbody>
        </Table>
      </Show>
    </section>
  );
}

function Tickets(props: { page: RepoPage }) {
  const rows = (): Row[] => props.page.tickets.sections.flatMap((s) => s.rows);
  return (
    <section class="mb-6" aria-labelledby="repo-tickets">
      <h2 id="repo-tickets" class={sectionHeading}>
        Tickets
      </h2>
      <Show when={rows().length} fallback={<EmptyState>No open tickets.</EmptyState>}>
        <ul class="m-0 list-none rounded-lg border border-border-soft p-0">
          <For each={rows()}>
            {(row) => (
              <li class="not-first:border-t not-first:border-border-soft">
                <a
                  class="flex min-h-10 items-center gap-3 px-3.5 text-sm text-inherit no-underline hover:bg-surface-2"
                  href={row.session_path}
                >
                  <StatusDot word={row.glyph} title={row.label} />
                  <span class="font-mono text-xs text-meta">{row.ref}</span>
                  <span class="truncate">{row.title || "untitled"}</span>
                  <span class="ml-auto text-xs text-muted">{row.label}</span>
                </a>
              </li>
            )}
          </For>
        </ul>
      </Show>
    </section>
  );
}

function Config(props: { page: RepoPage }) {
  return (
    <section class="mb-6" aria-labelledby="repo-settings">
      <h2 id="repo-settings" class={sectionHeading}>
        Settings
      </h2>
      <DescriptionList>
        <For each={props.page.settings}>
          {(s) => (
            <>
              <dt>{s.label}</dt>
              <dd class={s.mono ? "font-mono" : undefined}>{s.value}</dd>
            </>
          )}
        </For>
      </DescriptionList>
      <h3 class="mt-4 mb-1 text-xs font-medium text-muted">Protected paths</h3>
      <Show when={props.page.protected.length} fallback={<p class="m-0 text-xs text-muted">None beyond the defaults.</p>}>
        <ul class="m-0 flex list-none flex-wrap gap-1.5 p-0">
          <For each={props.page.protected}>{(p) => <li class="font-mono text-xs">{p}</li>}</For>
        </ul>
      </Show>
    </section>
  );
}

function Offers(props: { page: RepoPage }) {
  return (
    <Show when={props.page.offers.length}>
      <section class="mb-6" aria-labelledby="repo-offers">
        <h2 id="repo-offers" class={sectionHeading}>
          Features to import
        </h2>
        <ul class="m-0 list-none rounded-lg border border-border-soft p-0">
          <For each={props.page.offers}>
            {(offer) => (
              <li class="flex min-h-10 items-center gap-2 px-3.5 text-sm not-first:border-t not-first:border-border-soft">
                <a href={offer.path}>{offer.feature}</a>
                <span class="ml-auto text-xs text-muted">
                  {offer.state} · {offer.tickets}
                </span>
              </li>
            )}
          </For>
        </ul>
      </section>
    </Show>
  );
}

function Body(props: { page: RepoPage }) {
  return (
    <>
      <PageBar
        title={props.page.title}
        mono
        crumb={
          <>
            <a href="/repos">Projects</a> ›
          </>
        }
        sub={
          <Show when={props.page.known}>
            <StatusDot word={props.page.glyph}>{props.page.status}</StatusDot> · {props.page.remote}
          </Show>
        }
      />
      <Show when={props.page.last_import_error}>
        {(err) => (
          <Alert word="failed">
            import of {err().feature} refused {shortAge(err().at)}. {err().message}
          </Alert>
        )}
      </Show>
      <Show
        when={props.page.known}
        fallback={<Alert word={props.page.banner.glyph}>{props.page.banner.text}</Alert>}
      >
        <Kpis page={props.page} />
        <Checks page={props.page} />
        <Worktrees page={props.page} />
        <Tickets page={props.page} />
        <Offers page={props.page} />
        <Config page={props.page} />
        <Collapsible summary="Remove repo">
          <p class="mt-0 text-sm">{props.page.remove_risk.body}</p>
          <DescriptionList>
            <For each={props.page.remove_risk.risk}>
              {(r) => (
                <>
                  <dt>{r.label}</dt>
                  <dd>{r.value}</dd>
                </>
              )}
            </For>
          </DescriptionList>
        </Collapsible>
      </Show>
    </>
  );
}

export default function RepoDetail() {
  const params = useParams();
  const page = useView<RepoPage>(() => `/repos/${params.owner}/${params.name}`, "title");
  return (
    <section data-route="repo">
      <Errored fallback={<Alert word="failed">This repo could not be loaded.</Alert>}>
        <Loading fallback={<Skeleton label="Loading repo" />}>
          <Body page={page} />
        </Loading>
      </Errored>
    </section>
  );
}
