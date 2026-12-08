import { createSignal, Errored, For, Loading, Match, onCleanup, Show, Switch } from "solid-js";
import { post } from "../../api/client.ts";
import { shortAge } from "../../primitives/clock.ts";
import { Avatar } from "@cc/ui/avatar.tsx";
import { Badge } from "@cc/ui/badge.tsx";
import { Alert } from "@cc/ui/alert.tsx";
import { Button, button } from "@cc/ui/button.tsx";
import { StatusDot } from "@cc/ui/status-dot.tsx";
import { Icon, icon } from "@cc/ui/icon.tsx";
import { Toast } from "@cc/ui/toast.tsx";
import { Dialog } from "@cc/ui/dialog.tsx";
import { DropdownMenu, type MenuItem } from "@cc/ui/dropdown-menu.tsx";
import { LaunchConsole } from "../../primitives/launch-console.tsx";
import { EmptyState } from "@cc/ui/empty-state.tsx";
import { iconButton } from "@cc/ui/icon-button.tsx";
import { Input } from "@cc/ui/input.tsx";
import { PageBar } from "@cc/ui/page-header.tsx";
import { SearchInput } from "@cc/ui/search-input.tsx";
import { Skeleton } from "@cc/ui/skeleton.tsx";
import { Tooltip } from "@cc/ui/tooltip.tsx";
import { useView } from "../../api/views.ts";
import type { FeatureOffer, ReposPage as ReposView, RepoGroup, RepoRow, RepoSearch } from "@cc/wire/view.ts";

type Submit = (path: string, fields: FormData | Record<string, string>) => Promise<boolean>;

const plural = (n: number, word: string) => `${n} ${word}${n === 1 ? "" : "s"}`;

async function sendForm(e: SubmitEvent, submit: Submit, path: string, extra?: Record<string, string>) {
  e.preventDefault();
  const form = e.currentTarget as HTMLFormElement;
  const data = new FormData(form);
  for (const [key, value] of Object.entries(extra ?? {})) data.set(key, value);
  if (await submit(path, data)) form.reset();
}

function OfferRow(props: { offer: FeatureOffer; submit: Submit; busy: boolean }) {
  return (
    <li class="flex min-h-10 flex-wrap items-center gap-2 px-3.5 text-sm not-first:border-t not-first:border-border-soft">
      <a href={`/f/${encodeURIComponent(props.offer.feature)}`}>{props.offer.feature}</a>
      <Show when={props.offer.other_repos.length}>
        <span class="text-muted text-xs">also labelled in {props.offer.other_repos.join(", ")}</span>
      </Show>
      <span class="ml-auto flex items-center gap-2">
        <Switch>
          <Match when={props.offer.state === "running"}>
            <span class="text-xs text-muted animate-pulse" role="status">
              Importing from {props.offer.repo}…
            </span>
          </Match>
          <Match when={props.offer.state === "done"}>
            <span class="text-xs text-muted">Imported</span>
            <Show when={props.offer.ready}>
              <a class={button({ variant: "primary", small: true })} href={props.offer.path}>
                Launch {props.offer.ready} ready
              </a>
            </Show>
          </Match>
          <Match when={props.offer.state === "available"}>
            <form
              method="post"
              onSubmit={(e) =>
                sendForm(e, props.submit, `/api/features/${encodeURIComponent(props.offer.feature)}/import`, {
                  repo: props.offer.repo,
                  return: "/repos",
                })
              }
            >
              <Button small type="submit" disabled={props.busy}>
                Import {plural(props.offer.tickets, "ticket")}
              </Button>
            </form>
          </Match>
        </Switch>
      </span>
    </li>
  );
}

function RepoCard(props: { row: RepoRow; projects: { name: string }[]; submit: Submit; busy: boolean }) {
  const move = (project: string) =>
    props.submit(`/api/repos/${props.row.full_name}/project`, { project, return: "/repos" });
  const items = (): MenuItem[] => [
    { label: "Open repo", group: "open", onSelect: () => location.assign(props.row.path) },
    ...[{ name: "" }, ...props.projects].map((p) => ({
      label: `Move to ${p.name || "No project"}`,
      group: "move",
      disabled: p.name === props.row.project,
      onSelect: () => void move(p.name),
    })),
  ];
  return (
    <li class="not-first:border-t not-first:border-border-soft">
      <div
        data-part="repo"
        class="grid min-h-14 grid-cols-[14px_minmax(0,1fr)_220px_120px_auto] items-center gap-x-3 py-2 pr-2 pl-3.5 text-ui hover:bg-surface-2 max-[1100px]:grid-cols-[14px_minmax(0,1fr)_180px_auto] max-phone:grid-cols-[14px_minmax(0,1fr)_auto] max-phone:items-start max-phone:gap-y-1 max-phone:py-3 max-phone:pl-3 max-phone:*:data-[component=status-dot]:row-span-3"
      >
        <StatusDot word={props.row.glyph}>
          <span class="sr-only">{props.row.status}</span>
        </StatusDot>
        <a data-part="main" class="flex min-w-0 flex-col gap-0.5 text-inherit no-underline" href={props.row.path}>
          <span data-part="name" class="truncate font-medium text-fg">
            {props.row.full_name}
          </span>
          <span
            data-part="status"
            class="flex min-w-0 gap-1.5 text-sm whitespace-nowrap text-muted max-phone:whitespace-normal"
          >
            <b class={["flex-none font-medium", props.row.glyph === "failed" ? "text-s-failed-ink" : "text-fg-2"]}>
              {props.row.badge}
            </b>
            <span class="truncate">{props.row.status}</span>
            <Show when={props.row.base}>
              <span class="flex-none font-mono">{props.row.base}</span>
            </Show>
          </span>
        </a>
        <span
          data-part="counts"
          class="flex min-w-0 flex-col gap-0.5 text-sm tabular-nums text-fg-2 max-phone:col-span-2 max-phone:col-start-2 max-phone:row-start-2 max-phone:flex-row max-phone:flex-wrap max-phone:gap-x-1.5 max-phone:gap-y-0"
        >
          <span class="truncate">{props.row.count}</span>
          <Show when={props.row.worktrees}>
            <span class="truncate text-meta">{plural(props.row.worktrees, "worktree")}</span>
          </Show>
        </span>
        <span
          data-part="sync"
          class="text-sm whitespace-nowrap text-meta max-[1100px]:hidden max-phone:col-span-2 max-phone:col-start-2 max-phone:row-start-3 max-phone:block"
        >
          {props.row.synced}
        </span>
        <span
          data-part="acts"
          class="flex min-w-35 items-center justify-end gap-1 max-phone:col-start-3 max-phone:row-start-1 max-phone:min-w-0"
        >
          <Show when={props.row.action}>
            {(action) => (
              <Button
                small
                type="button"
                class="max-phone:hidden"
                disabled={props.busy || action().queued}
                onClick={() => void props.submit(action().path, {})}
              >
                {action().label}
              </Button>
            )}
          </Show>
          <DropdownMenu
            label={`More for ${props.row.full_name}`}
            icon="more"
            triggerClass={iconButton}
            items={items()}
          />
        </span>
      </div>
      <Show when={props.row.offers.length}>
        <ul class="m-0 list-none border-t border-border-soft p-0" aria-label={`features of ${props.row.full_name}`}>
          <For each={props.row.offers}>
            {(offer) => <OfferRow offer={offer} submit={props.submit} busy={props.busy} />}
          </For>
        </ul>
      </Show>
    </li>
  );
}

const panel = "m-0 list-none overflow-hidden rounded-lg bg-surface p-0 shadow-raised";

function GroupSection(props: { group: RepoGroup; page: ReposView; submit: Submit; busy: boolean }) {
  const isProject = () => props.group.scope.kind === "project";
  const [renaming, setRenaming] = createSignal(false, { name: "repos-renaming" });
  const [deleting, setDeleting] = createSignal(false, { name: "repos-deleting" });
  const projectPath =() => `/api/projects/${encodeURIComponent(props.group.scope.value)}`;
  return (
    <section data-scope={props.group.scope.kind} id={props.group.anchor}>
      <div class="mb-2 flex min-h-7 items-center gap-2.5">
        <h2 class="m-0 flex items-center gap-2 text-sm font-semibold">
          <Show when={isProject()}>
            <Avatar initial={props.group.scope.label.charAt(0).toUpperCase()} />
          </Show>
          {props.group.scope.label}
        </h2>
        <span class="text-xs font-normal text-meta">
          {plural(props.group.count, "repo")} · {plural(props.group.tickets, "ticket")} · {props.group.running} running
        </span>
        <Show when={isProject()}>
          <span class="ml-auto">
            <DropdownMenu
              label={`More for ${props.group.scope.label}`}
              icon="more"
              triggerClass={iconButton}
              items={[
                { label: "Rename…", onSelect: () => setRenaming(true) },
                {
                  label: "Delete project",
                  group: "delete",
                  onSelect: () => setDeleting(true),
                },
              ]}
            />
          </span>
          <Dialog open={deleting()} title={`Delete ${props.group.scope.label}?`} onClose={() => setDeleting(false)}>
            <p class="mt-0 text-sm text-muted">Its repos stay tracked and move to No project. Nothing on GitHub changes.</p>
            <div class="flex justify-end gap-2">
              <Button variant="ghost" type="button" onClick={() => setDeleting(false)}>
                Cancel
              </Button>
              <Button
                variant="primary"
                type="button"
                disabled={props.busy}
                onClick={async () => {
                  if (await props.submit(`${projectPath()}/delete`, {})) setDeleting(false);
                }}
              >
                Delete project
              </Button>
            </div>
          </Dialog>
          <Dialog open={renaming()} title={`Rename ${props.group.scope.label}`} onClose={() => setRenaming(false)}>
            <form
              method="post"
              class="flex flex-col gap-3"
              onSubmit={async (e) => {
                e.preventDefault();
                if (await props.submit(projectPath(), new FormData(e.currentTarget))) setRenaming(false);
              }}
            >
              <Input
                name="name"
                required
                maxlength="40"
                value={props.group.scope.value}
                autocomplete="off"
                aria-label={`name of ${props.group.scope.value}`}
              />
              <DialogFoot onCancel={() => setRenaming(false)} action="Save" busy={props.busy} />
            </form>
          </Dialog>
        </Show>
      </div>
      <ul class={panel}>
        <For each={props.group.rows}>
          {(row) => (
            <RepoCard row={row} projects={props.page.projects} submit={props.submit} busy={props.busy} />
          )}
        </For>
        <Show when={props.group.rows.length === 0}>
          <li class="px-3.5 py-4 text-sm text-muted">
            <b class="block text-fg">No repos in {props.group.scope.label} yet.</b>
            Move a repo here from its row menu, or track a new one above.
          </li>
        </Show>
      </ul>
    </section>
  );
}

function DialogFoot(props: { onCancel: () => void; action: string; busy: boolean }) {
  return (
    <div class="flex justify-end gap-2">
      <Button variant="ghost" type="button" onClick={props.onCancel}>
        Cancel
      </Button>
      <Button variant="primary" type="submit" disabled={props.busy}>
        {props.action}
      </Button>
    </div>
  );
}

function NewProject(props: { page: ReposView; open: boolean; onClose: () => void; submit: Submit; busy: boolean }) {
  return (
    <Dialog open={props.open} title="New project" onClose={props.onClose}>
      <form
        id="new-project"
        method="post"
        class="flex flex-col gap-3"
        onSubmit={async (e) => {
          e.preventDefault();
          const data = new FormData(e.currentTarget);
          data.set("return", "/repos");
          if (await props.submit("/api/projects", data)) props.onClose();
        }}
      >
        <Input
          name="name"
          required
          maxlength="40"
          placeholder="project name"
          autocomplete="off"
          aria-label="project name"
        />
        <fieldset class="flex flex-col gap-1">
          <legend class="text-muted text-xs">repos</legend>
          <For each={props.page.new_project.repos}>
            {(repo) => (
              <label class="flex items-center gap-2">
                <input type="checkbox" name="repo" value={repo} />
                <span class="font-mono">{repo}</span>
              </label>
            )}
          </For>
        </fieldset>
        <DialogFoot onCancel={props.onClose} action="Create project" busy={props.busy} />
      </form>
    </Dialog>
  );
}

function SearchHit(props: { row: RepoRow; submit: Submit; busy: boolean }) {
  return (
    <div class="flex min-h-9 items-center gap-2.5 rounded-sm py-0 pr-1.5 pl-2.5 text-sm hover:bg-surface-2 [&>:last-child]:ml-auto">
      <svg class={icon()} viewBox="0 0 24 24" aria-hidden="true">
        <path d="M4 5a2 2 0 0 1 2-2h12v16H6a2 2 0 0 0-2 2V5Z" />
        <path d="M4 19a2 2 0 0 1 2-2h12" />
      </svg>
      <a class="font-mono" href={props.row.path}>
        {props.row.full_name}
      </a>
      <Show when={props.row.tracked}>
        <Badge glyph={props.row.glyph}>
          <StatusDot word={props.row.glyph}>{props.row.badge}</StatusDot>
        </Badge>
      </Show>
      <Show when={!props.row.tracked && props.row.refused_branch}>
        <Tooltip content={`Default branch is ${props.row.refused_branch}, not main`}>
          <Badge glyph="failed">
            <StatusDot word="failed">Refused: {props.row.refused_branch}</StatusDot>
          </Badge>
        </Tooltip>
      </Show>
      <Show when={!props.row.tracked && !props.row.refused_branch}>
        <form
          method="post"
          onSubmit={(e) => sendForm(e, props.submit, "/api/repos/track", { repo: props.row.full_name })}
        >
          <Button small type="submit" disabled={props.busy}>
            Track
          </Button>
        </form>
      </Show>
    </div>
  );
}

function SearchResults(props: { query: string; submit: Submit; busy: boolean }) {
  const search = useView<RepoSearch>(() => `/repos/search?q=${encodeURIComponent(props.query)}`, "full_name");
  return (
    <Errored fallback={(err) => <Alert word="failed">search failed: {String(err)}</Alert>}>
      <Loading fallback={<Skeleton label="Searching" />}>
        <Show when={search.search_error}>
          <Alert word="failed">gh search failed: {search.search_error}</Alert>
        </Show>
        <div class="rounded-lg bg-surface p-1 shadow-raised" aria-label="repos found">
          <For each={search.rows}>
            {(row) => <SearchHit row={row} submit={props.submit} busy={props.busy} />}
          </For>
          <Show when={search.rows.length === 0}>
            <EmptyState class="text-sm p-2">No repos on GitHub match &ldquo;{search.query}&rdquo;.</EmptyState>
          </Show>
        </div>
      </Loading>
    </Errored>
  );
}

function RepoSearchBox(props: { submit: Submit; busy: boolean }) {
  const [query, setQuery] = createSignal("");
  let timer: ReturnType<typeof setTimeout> | undefined;
  onCleanup(() => clearTimeout(timer));
  const onInput = (e: InputEvent & { currentTarget: HTMLInputElement }) => {
    const value = e.currentTarget.value.trim();
    clearTimeout(timer);
    timer = setTimeout(() => setQuery(value), 300);
  };
  return (
    <div class="relative max-w-140">
      <form role="search" onSubmit={(e) => e.preventDefault()}>
        <label
          data-part="search"
          class="flex h-[30px] items-center gap-1.5 rounded-sm bg-raised px-2 text-ui text-meta shadow-[inset_0_0_0_1px_var(--color-border-soft)] focus-within:shadow-[inset_0_0_0_1px_var(--color-border-strong)]"
        >
          <Icon name="search" />
          <SearchInput
            name="q"
            placeholder="Track a repo: search owner/name"
            aria-label="search repos"
            class="min-h-0 flex-1 border-0 bg-transparent px-0 text-ui focus-visible:shadow-none"
            onInput={onInput}
          />
        </label>
      </form>
      <div class="absolute inset-x-0 top-[calc(100%+4px)] z-20">
        <Show when={query()}>
          <SearchResults query={query()} submit={props.submit} busy={props.busy} />
        </Show>
      </div>
    </div>
  );
}

function Summary() {
  const page = useView<ReposView>(() => `/repos${location.search}`, "full_name");
  return <>{page.summary}</>;
}

function Content(props: { submit: Submit; busy: boolean; newProject: boolean; onCloseNewProject: () => void }) {
  const page = useView<ReposView>(() => `/repos${location.search}`, "full_name");
  return (
    <div class="flex flex-col gap-8">
      <Show when={page.last_import_error}>
        <Alert word="failed" class="rounded-lg">
          <b class="block">
            import of {page.last_import_error?.feature} refused {shortAge(page.last_import_error?.at ?? 0)}.
          </b>
          {page.last_import_error?.message}
        </Alert>
      </Show>
      <For each={page.groups.flatMap((g) => g.rows.filter((r) => r.glyph === "failed"))}>
        {(row) => (
          <Alert word="failed" class="flex items-start gap-3 rounded-lg">
            <span class="flex min-w-0 flex-1 flex-col gap-0.5">
              <b>{row.full_name} was refused</b>
              <span>{row.status}</span>
            </span>
            <a class={button({ variant: "primary", small: true })} href={row.path}>
              Open the repo to fix it
            </a>
          </Alert>
        )}
      </For>
      <section aria-labelledby="track-h">
        <h2 id="track-h" class="m-0 mb-2 flex min-h-7 items-center text-sm font-semibold">
          Track a repo
        </h2>
        <p class="m-0 mb-2 max-w-140 text-sm text-muted">
          Agents only launch in repos that pass four checks: clone, squash-only merges, a main default branch and a
          valid settings file.
        </p>
        <RepoSearchBox submit={props.submit} busy={props.busy} />
        <p class="mt-1.5 mb-0 text-xs text-meta">
          Search runs as this machine's <code>gh</code> identity.
        </p>
      </section>
      <For each={page.groups}>
        {(group) => <GroupSection group={group} page={page} submit={props.submit} busy={props.busy} />}
      </For>
      <Show when={page.shipped.on || page.shipped.hidden}>
        <p class="m-0 flex items-center gap-2 text-xs text-meta">
          <Show when={!page.shipped.on}>{plural(page.shipped.hidden, "shipped item")} hidden.</Show>
          <a class={button({ variant: "ghost", small: true })} href={page.shipped.path}>
            {page.shipped.on ? "Hide shipped" : "Show shipped"}
          </a>
        </p>
      </Show>
      <Show when={page.empty}>{(state) => <LaunchConsole state={state()} />}</Show>
      <NewProject
        page={page}
        open={props.newProject}
        onClose={props.onCloseNewProject}
        submit={props.submit}
        busy={props.busy}
      />
    </div>
  );
}

export default function ReposPage() {
  const [pending, setPending] = createSignal(0);
  const [error, setError] = createSignal("");
  const [saved, setSaved] = createSignal(false, { name: "repos-saved" });
  let savedTimer: ReturnType<typeof setTimeout> | undefined;
  onCleanup(() => clearTimeout(savedTimer));
  const submit: Submit = async (path, fields) => {
    setPending((n) => n + 1);
    setError("");
    try {
      await post(path, fields);
      setSaved(true);
      clearTimeout(savedTimer);
      savedTimer = setTimeout(() => setSaved(false), 4000);
      return true;
    } catch (err) {
      setError(String(err));
      return false;
    } finally {
      setPending((n) => n - 1);
    }
  };
  const [creating, setCreating] = createSignal(false, { name: "repos-creating" });
  return (
    <section data-route="repos">
      <PageBar
        title="Projects"
        sub={
          <Loading>
            <Summary />
          </Loading>
        }
        actions={
          <Button type="button" onClick={() => setCreating(true)}>
            <Icon name="plus" />
            <span class="max-phone:sr-only">New project</span>
          </Button>
        }
      />
      <Show when={error()}>
        <Alert word="failed">{error()}</Alert>
      </Show>
      <Show when={saved()}>
        <Toast>Saved</Toast>
      </Show>
      <Errored fallback={(err) => <Alert word="failed">could not load projects: {String(err)}</Alert>}>
        <Loading fallback={<Skeleton label="Loading projects" />}>
          <Content
            submit={submit}
            busy={pending() > 0}
            newProject={creating()}
            onCloseNewProject={() => setCreating(false)}
          />
        </Loading>
      </Errored>
    </section>
  );
}
