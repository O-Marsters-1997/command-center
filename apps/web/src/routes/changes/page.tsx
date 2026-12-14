import { useNavigate, useParams } from "@solidjs/router";
import { Skeleton } from "@cc/ui/skeleton.tsx";
import {
  createEffect,
  createMemo,
  createSignal,
  createStore,
  Errored,
  flush,
  For,
  Loading,
  onSettled,
  Show,
  untrack,
} from "solid-js";
import { get, post as send } from "../../api/client.ts";
import {
  actionFor,
  carry,
  dirTotal,
  lineAt,
  lineKey,
  lineSegments,
  langOf,
  nextChange,
  nextUnviewed,
  plural,
  readRecord,
  segments,
  treeMatches,
  viewedCount,
  viewedKey,
  viewedLabel,
  viewedPercent,
  whitespaceOnly,
  type CommentAction,
  type DiffAction,
  type LineSide,
  type Segment,
  type TokenKind,
  type ViewedRecord,
} from "./logic.ts";
import { RaiseDialog, RequestDialog } from "./request.tsx";
import { icon } from "@cc/ui/icon.tsx";
import { Kbd } from "@cc/ui/kbd.tsx";
import { SearchInput } from "@cc/ui/search-input.tsx";
import { Textarea } from "@cc/ui/textarea.tsx";
import { persisted } from "../../primitives/persisted.ts";
import { Alert } from "@cc/ui/alert.tsx";
import { Button, button } from "@cc/ui/button.tsx";
import { IconButton } from "@cc/ui/icon-button.tsx";
import { Icon as UiIcon } from "@cc/ui/icon.tsx";
import { Select } from "@cc/ui/select.tsx";
import { StatusDot } from "@cc/ui/status-dot.tsx";
import { Badge } from "@cc/ui/badge.tsx";
import { Progress } from "@cc/ui/progress.tsx";
import { Toast } from "@cc/ui/toast.tsx";
import { useView, ViewError } from "../../api/views.ts";
import type { DiffLine } from "@cc/wire/git.ts";
import type {
  ChangedFile,
  ChangesPage as ChangesView,
  Expansion,
  GapRow,
  PendingComment,
  TreeDir,
} from "@cc/wire/view.ts";

type Target = { path: string; side: LineSide; line: number };
type Opened = { above: DiffLine[]; below: DiffLine[]; gap: GapRow };

const lineSelector = "details.diff-file[open] tr.diff-line:not([hidden])";
const baseName = (path: string) => path.slice(path.lastIndexOf("/") + 1);
const checkPath = "m5 12.5 4.5 4.5L19 7.5";
const shieldPath = "M12 3l7 3v5c0 4.5-3 8-7 10-4-2-7-5.5-7-10V6z";
const commentPath = "M4 5h16v11H9l-5 4Z";
const folderPath = "M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z";
const sideLabel = (side: string, line: number) => (side === "old" ? `Removed line ${line}` : `Line ${line}`);

const lineNoCell =
  "h-auto relative w-10 min-w-10 py-0 px-1 border-b-0 align-top text-meta text-[11px] text-right select-none";
const treeName = "flex-1 min-w-0 overflow-hidden text-ellipsis whitespace-nowrap text-inherit no-underline";
const diffstat = "font-mono text-[11.5px] tabular-nums whitespace-nowrap";
const lineRow: Record<string, string> = { added: "bg-add-soft", deleted: "bg-del-soft" };
const lineNo: Record<string, string> = { added: "text-add", deleted: "text-del" };
const lineNoFill: Record<string, string> = { added: "bg-add-soft", deleted: "bg-del-soft" };
const wordFill: Record<string, string> = { added: "bg-add/30", deleted: "bg-del/30" };
const tokenWeight: Record<TokenKind, string> = { kw: "font-semibold", com: "italic", str: "", num: "", text: "" };
const tokenColor: Record<TokenKind, string> = {
  kw: "text-fg",
  str: "text-fg-2",
  num: "text-fg-2",
  com: "text-muted",
  text: "",
};
const threadCell = "h-auto px-3 pt-2 pb-3 border-y border-border-soft bg-canvas align-top whitespace-normal";
const reviewBox =
  "grid gap-2 max-w-184 ml-20 p-3 border border-border-strong border-l-3 rounded-sm bg-surface font-sans text-sm leading-ui [&_:is(button,a)]:min-h-7 max-phone:[&_:is(button,a)]:min-h-(--hit-min)";
const gapBtn =
  "ms-2 min-h-7 px-2 border border-border-soft rounded-sm bg-surface text-muted cursor-pointer hover:bg-hover hover:text-fg focus-visible:bg-hover focus-visible:text-fg";
const chevron = "size-3.5 flex-none text-meta [transition:rotate_var(--motion-base)] motion-reduce:transition-none";
const detailsMarker = "list-none [&::-webkit-details-marker]:hidden";

function Icon(props: { d: string; class?: string }) {
  return (
    <svg class={icon({ class: props.class })} viewBox="0 0 24 24" aria-hidden="true">
      <path d={props.d} />
    </svg>
  );
}

export function ChangesPage() {
  const params = useParams<{ owner: string; name: string; n: string }>();
  const path = () => `/s/${params.owner}/${params.name}/${params.n}/changes`;
  const view = useView<ChangesView>(path, "id");
  return (
    <section data-route="changes" class="h-full">
      <Errored
        fallback={(err) =>
          err() instanceof ViewError && (err() as ViewError).status === 404 ? (
            <p class="text-muted">This ticket has no diff to review.</p>
          ) : (
            <p role="alert">The changes failed to load.</p>
          )
        }
      >
        <Loading fallback={<Skeleton label="Loading changes" />}>
          <Show when={view.ticket}>
            <ChangesBody view={view} api={path()} />
          </Show>
        </Loading>
      </Errored>
    </section>
  );
}

function ChangesBody(props: { view: ChangesView; api: string }) {
  const [ws, setWs] = persisted<boolean>("cc:changes:ws", false);
  const [wrap, setWrap] = persisted<boolean>("cc:changes:wrap", false);
  const [stored, setStored] = persisted<ViewedRecord>(viewedKey(untrack(() => props.view.ticket)),{ tip: "", files: {} });
  const [closed, setClosed] = createStore<Record<string, boolean>>({});
  const [opened, setOpened] = createStore<Record<string, Opened>>({});
  const [pageIdx, setPageIdx] = createSignal(0, { name: "changes-page" });
  const [focus, setFocus] = createSignal("");
  const [active, setActive] = createSignal("");
  const [filter, setFilter] = createSignal("");
  const [treeOpen, setTreeOpen] = createSignal(false);
  const [form, setForm] = createSignal<Target>();
  const [editing, setEditing] = createSignal(0);
  const [notice, setNotice] = createSignal("");
  const [undo, setUndo] = createSignal<PendingComment>();
  const [drawer, setDrawer] = createSignal(false);
  const [requestOpen, setRequestOpen] = createSignal(false);
  const [raiseOpen, setRaiseOpen] = createSignal(false);
  const [model, setModel] = createSignal(() => props.view.request.model, { name: "changes-model" });
  const [effort, setEffort] = createSignal(() => props.view.request.effort, { name: "changes-effort" });
  const navigate = useNavigate();
  let targetFile = "";

  const hashes = createMemo(() => Object.fromEntries(props.view.files.map((f) => [f.Path, f.diff_hash])));
  const viewedFiles = createMemo(() => carry(readRecord(stored()), props.view.tip, hashes()).files);
  const doneCount = createMemo(() => props.view.files.filter((f) => f.Path in viewedFiles()).length);
  const allComments = createMemo(() => Object.values(props.view.comments).flat());
  const byLine = createMemo(() => {
    const map = new Map<string, PendingComment[]>();
    for (const c of allComments()) {
      const key = lineKey(c.path, c.side, c.line);
      map.set(key, [...(map.get(key) ?? []), c]);
    }
    return map;
  });
  const matches = createMemo(() => treeMatches(props.view.files.map((f) => f.Path), filter().trim()));
  const isOpen = (f: ChangedFile) => closed[f.Path] ?? !(f.Path in viewedFiles());

  const fail = (e: unknown) => setNotice(e instanceof Error ? e.message : "The request failed");
  const post = async (url: string, fields: Record<string, string>) => {
    try {
      setNotice("");
      await send(`/api${props.api}${url}`, fields);
      return true;
    } catch (e) {
      fail(e);
      return false;
    }
  };

  const setViewed = (file: string, on: boolean) => {
    const files = { ...viewedFiles() };
    if (on) files[file] = hashes()[file] ?? "";
    else delete files[file];
    setStored({ tip: props.view.tip, files });
    setClosed((draft) => {
      delete draft[file];
    });
  };

  const addComment = async (target: Target, body: string) => {
    const fields = { path: target.path, side: target.side, line: String(target.line), body };
    if (await post("/comments", fields)) setForm(undefined);
  };
  const saveComment = async (c: PendingComment, body: string) => {
    if (await post(`/comments/${c.id}`, { body })) setEditing(0);
  };
  const removeComment = async (c: PendingComment) => {
    if (await post(`/comments/${c.id}/delete`, {})) setUndo(c);
  };
  const restoreComment = async (c: PendingComment) => {
    await post("/comments/restore", {
      tip: c.tip,
      path: c.path,
      side: c.side,
      line: String(c.line),
      hunk: c.hunk,
      body: c.body,
    });
    setUndo(undefined);
  };

  const expand = async (file: ChangedFile, hunk: number, edge: "above" | "below" | "all") => {
    const id = `${file.Path}\u0000${hunk}`;
    const gap = opened[id]?.gap ?? file.gaps[hunk];
    if (!gap) return;
    const q = new URLSearchParams({
      path: file.Path,
      hunk: String(hunk),
      edge,
      above: String(gap.above),
      below: String(gap.below),
    });
    try {
      const x = await get<Expansion>(`/api${props.api}/expand?${q.toString()}`);
      setOpened((draft) => {
        const prev = draft[id] ?? { above: [], below: [], gap };
        draft[id] = {
          above: x.edge === "below" ? prev.above : [...prev.above, ...x.rows],
          below: x.edge === "below" ? [...x.rows, ...prev.below] : prev.below,
          gap: x.gap,
        };
      });
    } catch (e) {
      fail(e);
    }
  };

  const rows = () => [...document.querySelectorAll<HTMLElement>(lineSelector)];
  const fileEls = () => [...document.querySelectorAll<HTMLDetailsElement>("details.diff-file")];
  const fileOf = (el: Element | null) => el?.closest<HTMLDetailsElement>("details.diff-file") ?? null;
  const focusedEl = () => (focus() ? document.querySelector<HTMLElement>(`[data-rid="${focus()}"]`) : null);
  const fileInView = () => {
    const all = fileEls();
    const above = all.filter((f) => f.getBoundingClientRect().top < 160);
    return above[above.length - 1] ?? all[0] ?? null;
  };
  const currentFile = () =>
    fileOf(focusedEl()) ?? fileEls().find((f) => f.dataset.file === targetFile) ?? fileInView();

  const focusRow = (tr: HTMLElement | null | undefined, scroll = true) => {
    setFocus(tr?.dataset.rid ?? "");
    if (tr) setActive(fileOf(tr)?.dataset.file ?? "");
    if (tr && scroll) tr.scrollIntoView({ block: "center" });
  };
  const goFile = (file: HTMLDetailsElement | undefined) => {
    if (!file) return;
    targetFile = file.dataset.file ?? "";
    setActive(targetFile);
    file.scrollIntoView({ block: "start" });
    focusRow(file.open ? file.querySelector<HTMLElement>("tr.diff-line:not([hidden])") : null, false);
  };
  const gotoComment = (c: PendingComment) => {
    setClosed((draft) => {
      draft[c.path] = false;
    });
    flush();
    const line = document.getElementById(`c-${c.id}`)?.previousElementSibling;
    focusRow(line instanceof HTMLElement ? line : null);
  };

  const act = (action: DiffAction | CommentAction) => {
    const all = fileEls();
    const here = currentFile();
    const at = here ? all.indexOf(here) : -1;
    const step = action === "next-line" || action === "next-change" ? 1 : -1;
    switch (action) {
      case "next-line":
      case "prev-line": {
        const list = rows();
        const i = list.indexOf(focusedEl() as HTMLElement);
        const to = i < 0 ? (step === 1 ? 0 : list.length - 1) : Math.min(list.length - 1, Math.max(0, i + step));
        focusRow(list[to]);
        return;
      }
      case "next-change":
      case "prev-change": {
        const list = rows();
        const runs = list.map((r) =>
          r.dataset.kind !== "context" && !r.classList.contains("diff-ws") ? all.indexOf(fileOf(r) as HTMLDetailsElement) + 1 : 0,
        );
        const i = nextChange(runs, list.indexOf(focusedEl() as HTMLElement), step);
        if (i >= 0) focusRow(list[i]);
        return;
      }
      case "next-file":
        return goFile(all[Math.min(all.length - 1, at + 1)]);
      case "prev-file":
        return goFile(all[Math.max(0, at - 1)]);
      case "first-file":
        return goFile(all[0]);
      case "last-file":
        return goFile(all[all.length - 1]);
      case "toggle-viewed":
        if (here) setViewed(here.dataset.file ?? "", !(here.dataset.file ?? "" in viewedFiles()));
        return;
      case "viewed-and-next": {
        const file = here?.dataset.file ?? "";
        if (here && !(file in viewedFiles())) setViewed(file, true);
        const marked = new Set([...Object.keys(viewedFiles()), file]);
        const i = nextUnviewed(all.map((f) => marked.has(f.dataset.file ?? "")), at);
        return goFile(all[i]);
      }
      case "collapse":
        if (here) {
          const file = here.dataset.file ?? "";
          setClosed((draft) => {
            draft[file] = here.open;
          });
          if (here.open) setFocus("");
        }
        return;
      case "filter":
        document.querySelector<HTMLInputElement>("#changes-filter")?.focus();
        return;
      case "comment": {
        const tr = focusedEl();
        if (tr) setForm({ path: fileOf(tr)?.dataset.file ?? "", side: tr.dataset.side as LineSide, line: Number(tr.dataset.line) });
        return;
      }
      case "comments":
        setDrawer(true);
    }
  };

  onSettled(() => {
    const onKey = (e: KeyboardEvent) => {
      if (document.querySelector("dialog[open]")) return;
      const el = document.activeElement;
      if (el instanceof HTMLElement && (el.matches("input, textarea, select") || el.isContentEditable)) return;
      if (e.key === "Escape") setFocus("");
      const action = actionFor(e);
      if (!action) return;
      e.preventDefault();
      e.stopPropagation();
      act(action);
    };
    document.addEventListener("keydown", onKey, { capture: true });
    return () => document.removeEventListener("keydown", onKey, { capture: true });
  });

  const hunkSegments = (file: ChangedFile, hunk: number): Segment[][] => {
    const lines = file.Hunks[hunk]?.Lines ?? [];
    return lineSegments(lines.map((l) => l.Kind), lines.map((l) => l.Text), langOf(file.Path));
  };

  const DiffRow = (row: { file: ChangedFile; line: DiffLine; segs: Segment[]; hidden?: boolean; ws?: boolean }) => {
    const at = () => lineAt(row.line);
    const key = () => lineKey(row.file.Path, at().side, at().line);
    const rid = () => `${row.file.id}:${at().side}:${at().line}`;
    const comments = () => byLine().get(key()) ?? [];
    return (
      <>
        <tr
          class={[
            "diff-line group/line",
            row.ws ? "bg-transparent" : lineRow[row.line.Kind],
            {
              "has-comment": comments().length > 0,
              "diff-ws": row.ws,
              "is-focus outline-2 -outline-offset-2 outline-accent-line": focus() === rid(),
            },
          ]}
          data-kind={row.line.Kind}
          data-side={at().side}
          data-line={at().line}
          data-rid={rid()}
          hidden={row.hidden}
          onClick={(e) => {
            if (!(e.target as Element).closest("button")) focusRow(e.currentTarget, false);
          }}
        >
          <td class={[lineNoCell, !row.ws && lineNoFill[row.line.Kind], lineNo[row.line.Kind]]}>
            <button
              type="button"
              class={[
                "absolute top-px left-1 z-1 place-items-center size-6 p-0 border rounded-xs bg-surface cursor-pointer",
                "max-phone:-top-0.5 max-phone:left-0 max-phone:size-7",
                "group-hover/line:grid group-[.is-focus]/line:grid focus-visible:grid",
                comments().length > 0
                  ? "grid border-s-running bg-s-running-soft text-s-running"
                  : "hidden border-border text-accent",
              ]}
              aria-label={`${comments().length > 0 ? "Add another comment on" : "Comment on"} line ${at().line}`}
              title="Comment  c"
              onClick={() => setForm({ path: row.file.Path, ...at() })}
            >
              <Icon class={comments().length > 0 ? "hidden" : "size-3.5"} d="M21 12a8 8 0 0 1-11.6 7.1L4 20.5l1.4-4.6A8 8 0 1 1 21 12ZM12 9v6M9 12h6" />
              <Icon class={comments().length > 0 ? "block size-3.5" : "hidden"} d="M21 12a8 8 0 0 1-11.6 7.1L4 20.5l1.4-4.6A8 8 0 1 1 21 12Z" />
            </button>
            {row.line.OldLine || ""}
          </td>
          <td class={[lineNoCell, !row.ws && lineNoFill[row.line.Kind], lineNo[row.line.Kind]]}>{row.line.NewLine || ""}</td>
          <td class="h-auto px-3 py-0 border-b-0 align-top">
            <pre class="whitespace-pre group-[.is-wrap]/changes:whitespace-pre-wrap group-[.is-wrap]/changes:wrap-anywhere">
              <span class="inline-block w-[1.25ch] text-meta select-none" aria-hidden="true">
                {row.line.Kind === "added" ? "+" : row.line.Kind === "deleted" ? "−" : " "}
              </span>
              <For each={row.segs}>
                {(s) =>
                  s.changed ? (
                    <mark class={[tokenWeight[s.kind], "rounded-xs text-inherit", wordFill[row.line.Kind]]}>{s.text}</mark>
                  ) : (
                    <span class={[tokenWeight[s.kind], tokenColor[s.kind]]}>{s.text}</span>
                  )
                }
              </For>
            </pre>
          </td>
        </tr>
        <For each={comments()}>
          {(c) => (
            <Show when={editing() === c.id} fallback={<Thread comment={c} />}>
              <CommentForm
                meta={`Edit comment · ${sideLabel(c.side, c.line)}`}
                label="Edit comment"
                initial={c.body}
                submit="Save"
                hint="save"
                id={`c-${c.id}`}
                onSubmit={(body) => saveComment(c, body)}
                onCancel={() => setEditing(0)}
              />
            </Show>
          )}
        </For>
        <Show when={form()?.path === row.file.Path && form()?.side === at().side && form()?.line === at().line}>
          <CommentForm
            meta={`Comment on · ${sideLabel(at().side, at().line)}`}
            label="Comment"
            initial=""
            submit="Add comment"
            hint="add"
            onSubmit={(body) => addComment({ path: row.file.Path, ...at() }, body)}
            onCancel={() => setForm(undefined)}
          />
        </Show>
      </>
    );
  };

  const Thread = (t: { comment: PendingComment }) => (
    <tr class="review-thread" id={`c-${t.comment.id}`}>
      <td colspan="3" class={threadCell}>
        <div class={`review-comment ${reviewBox} border-l-s-running`}>
          <div class="flex items-center gap-2 [&_.flag]:ml-0 [&_.flag]:border-s-running [&_.flag]:text-[color-mix(in_oklab,var(--color-s-running),var(--color-ink)_50%)] [&_.flag]:cursor-default">
            <Badge variant="flag">Pending</Badge>
            <span>{sideLabel(t.comment.side, t.comment.line)}</span>
            <span class="flex-1" />
            <button
              type="button"
              class={button({ variant: "ghost", small: true })}
              aria-label={`Edit comment on line ${t.comment.line}`}
              onClick={() => setEditing(t.comment.id)}
            >
              Edit
            </button>
            <button
              type="button"
              class={button({ variant: "ghost", small: true })}
              aria-label={`Delete comment on line ${t.comment.line}`}
              onClick={() => void removeComment(t.comment)}
            >
              Delete
            </button>
          </div>
          <p class="whitespace-pre-wrap wrap-anywhere">{t.comment.body}</p>
        </div>
      </td>
    </tr>
  );

  const GapButtons = (g: { file: ChangedFile; hunk: number }) => {
    const gap = () => opened[`${g.file.Path}\u0000${g.hunk}`]?.gap ?? g.file.gaps[g.hunk];
    return (
      <Show when={(gap()?.remaining ?? 0) > 0}>
        <tr>
          <td colspan="3" class="h-auto px-3 py-0 border-y border-border-soft bg-surface-2 align-top text-muted font-sans text-xs">
            <span>
              {plural(gap()?.remaining ?? 0, "hidden line", "hidden lines")}
            </span>
            <Show when={g.file.Hunks[g.hunk]?.Section}>
              {" · "}
              <span class="text-meta font-mono">{g.file.Hunks[g.hunk]?.Section}</span>
            </Show>{" "}
            <Show
              when={gap()?.can_expand_all}
              fallback={
                <>
                  <button type="button" class={gapBtn} onClick={() => void expand(g.file, g.hunk, "above")}>
                    Expand down
                  </button>{" "}
                  <button type="button" class={gapBtn} onClick={() => void expand(g.file, g.hunk, "below")}>
                    Expand up
                  </button>
                </>
              }
            >
              <button type="button" class={gapBtn} onClick={() => void expand(g.file, g.hunk, "all")}>
                Expand all
              </button>
            </Show>
          </td>
        </tr>
      </Show>
    );
  };

  const FileCard = (p: { file: ChangedFile }) => {
    const file = () => p.file;
    const dir = () => (file().Path.includes("/") ? `${file().Path.slice(0, file().Path.lastIndexOf("/"))}/` : "");
    const base = () => file().Path.slice(file().Path.lastIndexOf("/") + 1);
    const commentCount = () => props.view.comments[file().Path]?.length ?? 0;
    return (
      <details
        class="diff-file group/file mb-3.5 scroll-mt-3 rounded-lg bg-raised shadow-raised max-phone:rounded-none max-phone:border-y max-phone:border-border-soft max-phone:shadow-none"
        id={file().id}
        data-part="rf"
        data-file={file().Path}
        data-kind={file().Kind}
        open={isOpen(file())}
        onToggle={(e) => {
          const open = e.currentTarget.open;
          if (open !== isOpen(file())) {
            setClosed((draft) => {
              draft[file().Path] = !open;
            });
          }
        }}
      >
        <summary
          class={[
            "sticky -top-4 z-10 flex min-h-[42px] cursor-pointer items-center gap-2 rounded-t-lg border-b border-border-soft bg-raised pr-2.5 pl-2 max-phone:-top-2.5 max-phone:min-h-13 max-phone:rounded-none",
            "[details:not([open])>&]:rounded-lg [details:not([open])>&]:border-b-transparent max-phone:[details:not([open])>&]:rounded-none",
            detailsMarker,
          ]}
        >
          <span class="flex h-[30px] min-w-0 flex-1 items-center gap-1.5 px-1">
            <Icon class={`${chevron} [details[open]>summary_&]:rotate-90`} d="m9 6 6 6-6 6" />
            <span
              class="min-w-0 overflow-hidden font-mono text-xs text-ellipsis whitespace-nowrap max-phone:text-left max-phone:[direction:rtl]"
              title={file().Path}
            >
              <Show when={file().OldPath}>{file().OldPath} → </Show>
              <span class="text-muted">{dir()}</span>
              {base()}
            </span>
          </span>
          <button
            class={button({ variant: "ghost", small: true, class: "w-6 px-0 opacity-0 [@media(hover:none)]:opacity-100 focus-visible:opacity-100 group-hover/file:opacity-100" })}
            type="button"
            aria-label="Copy file path"
            title="Copy path"
            onClick={(e) => {
              e.preventDefault();
              void navigator.clipboard?.writeText(file().Path);
            }}
          >
            <Icon d="M8 8h12v12H8zM4 15V6a2 2 0 0 1 2-2h9" />
          </button>
          <Show when={file().protected}>
            <Badge variant="flag" class="ml-0" title="Protected path">
              <Icon class="size-3 text-muted" d={shieldPath} />
              Protected
            </Badge>
          </Show>
          <Show when={commentCount() > 0}>
            <span class="inline-flex items-center gap-1 text-xs text-muted tabular-nums">
              <Icon class="size-[13px]" d={commentPath} />
              {commentCount()}
            </span>
          </Show>
          <span class={diffstat}>
            <span class="text-add">+{file().Added}</span>
            <Show when={file().Deleted > 0}>
              {" "}
              <span class="text-del">−{file().Deleted}</span>
            </Show>
          </span>
          <label
            class="diff-viewed group/viewed inline-flex h-[26px] cursor-pointer items-center gap-1.5 rounded-sm pr-2 pl-1.5 text-xs text-muted shadow-[inset_0_0_0_1px_var(--color-border)] hover:text-fg hover:shadow-[inset_0_0_0_1px_var(--color-border-strong)] has-checked:bg-hover has-checked:text-fg-2 has-checked:shadow-none has-focus-visible:shadow-focus max-phone:h-9"
            onClick={(e) => e.stopPropagation()}
          >
            <input
              class="peer sr-only"
              type="checkbox"
              checked={file().Path in viewedFiles()}
              onChange={(e) => setViewed(file().Path, e.currentTarget.checked)}
            />
            <span class="grid size-3.5 place-items-center rounded-[4px] shadow-[inset_0_0_0_1.5px_var(--color-border-strong)] peer-checked:bg-s-done peer-checked:shadow-none">
              <Icon class="size-[11px] text-raised opacity-0 [stroke-width:2] group-has-checked/viewed:opacity-100" d={checkPath} />
            </span>
            Viewed
          </label>
        </summary>
        <div data-part="fold" class="grid">
          <div class="min-w-0 overflow-hidden rounded-b-lg max-phone:rounded-none">
          <Show when={file().protected}>
            {(m) => (
              <div class="flex items-center gap-2 border-b border-border-soft px-3.5 py-2 text-xs text-fg-2">
                <Icon class="size-3.5 text-muted" d={shieldPath} />
                <span>{m().rule}</span>
              </div>
            )}
          </Show>
          <Show when={!file().Binary} fallback={<p class="p-3 text-sm text-muted">Binary file not shown.</p>}>
            <Show when={file().Hunks.length > 0} fallback={<p class="p-3 text-sm text-muted">No content changes.</p>}>
              <div class="overflow-x-auto pb-1">
                <table class="w-full font-mono text-xs leading-5 [font-variant-ligatures:none]">
                  <tbody>
                    <For each={file().Hunks}>
                      {(hunk, hi) => {
                        const segs = createMemo(() => hunkSegments(file(), hi()));
                        const quiet = createMemo(() =>
                          ws()
                            ? whitespaceOnly(hunk.Lines.map((l) => l.Kind), hunk.Lines.map((l) => l.Text))
                            : { hidden: new Set<number>(), kept: new Set<number>() },
                        );
                        const expanded = () => opened[`${file().Path}\u0000${hi()}`];
                        return (
                          <>
                            <For each={expanded()?.above ?? []}>
                              {(l) => <DiffRow file={file()} line={l} segs={segments(l.Text, langOf(file().Path))} />}
                            </For>
                            <GapButtons file={file()} hunk={hi()} />
                            <For each={expanded()?.below ?? []}>
                              {(l) => <DiffRow file={file()} line={l} segs={segments(l.Text, langOf(file().Path))} />}
                            </For>
                            <tr>
                              <td colspan="3" class="h-auto bg-hover py-1 pr-3 pl-23 align-top text-[11.5px] whitespace-pre text-meta max-phone:pl-2.5">
                                {hunk.Header}
                              </td>
                            </tr>
                            <For each={hunk.Lines}>
                              {(l, li) => (
                                <DiffRow
                                  file={file()}
                                  line={l}
                                  segs={segs()[li()] ?? []}
                                  hidden={quiet().hidden.has(li())}
                                  ws={quiet().kept.has(li())}
                                />
                              )}
                            </For>
                          </>
                        );
                      }}
                    </For>
                  </tbody>
                </table>
              </div>
            </Show>
          </Show>
          </div>
        </div>
      </details>
    );
  };

  const TreeLevel = (t: { dir: TreeDir; depth: number }) => (
    <>
      <For each={t.dir.dirs}>
        {(d) => (
          <>
            <div
              class="flex h-[26px] items-center gap-1.5 overflow-hidden pr-2 text-xs whitespace-nowrap text-muted"
              style={{ "padding-left": `${8 + t.depth * 12}px` }}
              hidden={!matches().has(d.path)}
            >
              <Icon class="size-[13px] text-meta" d={folderPath} />
              <span class={treeName}>{d.name}</span>
              <span class={`${diffstat} text-meta`}>
                {viewedCount(
                  props.view.files.filter((f) => f.Path.startsWith(`${d.path}/`) && f.Path in viewedFiles()).length,
                  dirTotal(d),
                )}
              </span>
            </div>
            <TreeLevel dir={d} depth={t.depth + 1} />
          </>
        )}
      </For>
      <For each={t.dir.files}>
        {(idx) => {
          const file = () => props.view.files[idx];
          return (
            <Show when={file()}>
              {(f) => (
                <a
                  class={[
                    "flex h-7 items-center gap-2 rounded-sm pr-2 no-underline hover:bg-hover max-phone:h-11",
                    (active() || props.view.files[0]?.Path) === f().Path ? "bg-selected text-fg" : "text-fg-2",
                  ]}
                  style={{ "padding-left": `calc(8px + ${t.depth} * 12px)` }}
                  data-file={f().Path}
                  hidden={!matches().has(f().Path)}
                  href={`#${f().id}`}
                  title={f().Path}
                  onClick={() => {
                    setActive(f().Path);
                    setTreeOpen(false);
                  }}
                >
                  <span class="grid size-3.5 flex-none place-items-center">
                    <Show when={f().Path in viewedFiles()} fallback={<Show when={f().protected}><Icon class="size-[13px] text-muted" d={shieldPath} /></Show>}>
                      <Icon class="size-[13px] text-s-done" d={checkPath} />
                    </Show>
                  </span>
                  <span
                    class={[
                      treeName,
                      "font-mono text-[11.5px] max-phone:text-[12.5px]",
                      { "text-meta": f().Path in viewedFiles() },
                    ]}
                  >
                    {f().Path.slice(f().Path.lastIndexOf("/") + 1)}
                  </span>
                  <span class={[diffstat, { "opacity-60": f().Path in viewedFiles() }]}>
                    <span class="text-add">+{f().Added}</span>
                    <Show when={f().Deleted > 0}>
                      {" "}
                      <span class="text-del">−{f().Deleted}</span>
                    </Show>
                  </span>
                </a>
              )}
            </Show>
          );
        }}
      </For>
    </>
  );

  const total = () => props.view.files.length;
  const pending = () => allComments().length;
  const allDone = () => total() > 0 && doneCount() === total();
  const openKeys = () => document.querySelector<HTMLElement>("[data-key='?']")?.click();

  return (
    <article
      class={["changes group/changes grid h-full grid-rows-[auto_minmax(0,1fr)_auto]", { "is-wrap": wrap() === true }]}
      data-ticket={props.view.ticket}
      data-tip={props.view.tip}
    >
      <header
        data-part="rv-head"
        class="flex min-h-(--bar-h) items-center gap-2.5 border-b border-b-border-soft py-2 pr-3 pl-3.5 max-phone:py-1.5 max-phone:pr-2 max-phone:pl-1"
      >
        <a class="sr-only" tabindex="-1" data-key="d" href={props.view.session_path}>
          Back to the session
        </a>
        <IconButton
          icon="back"
          label="Back"
          title="Back to the transcript  D"
          onClick={() => navigate(props.view.session_path)}
        />
        <Show when={total() > 0}>
          <span class="hidden max-[960px]:contents">
            <IconButton icon="panel" label="Show files" onClick={() => setTreeOpen(!treeOpen())} />
          </span>
        </Show>
        <div class="flex min-w-0 flex-1 items-baseline gap-2.5">
          <h1 class="m-0 text-title font-semibold tracking-[-0.012em] whitespace-nowrap">Review</h1>
          <span class="min-w-0 overflow-hidden font-mono text-xs text-ellipsis whitespace-nowrap text-meta max-phone:hidden">
            {props.view.branch} → {props.view.base} · {props.view.tip.slice(0, 7)}
          </span>
        </div>
        <span class="changes-progress flex items-center gap-2 whitespace-nowrap text-muted tabular-nums [&_.meter]:w-[72px] max-phone:[&_.meter]:hidden">
          <StatusDot word={allDone() ? "done" : "queued"} title={allDone() ? "Reviewed" : "In review"} />
          <span aria-live="polite">{viewedLabel(doneCount(), total())}</span>
          <Progress word="done" percent={viewedPercent(doneCount(), total())} label="Files viewed" />
        </span>
        <IconButton icon="keys" label="Keyboard shortcuts" title="Shortcuts  ?" onClick={openKeys} />
      </header>

      <div
        data-part="rv-body"
        class="grid min-h-0 grid-cols-[var(--tree-w)_minmax(0,1fr)] max-[960px]:grid-cols-[minmax(0,1fr)]"
      >
        <Show
          when={total() > 0}
          fallback={
            <p class="col-span-full p-4 text-muted">
              Nothing differs from <code>origin/{props.view.base}</code>.
            </p>
          }
        >
          <aside
            class="peer flex min-h-0 flex-col border-r border-r-border-soft bg-rail-bg max-[960px]:fixed max-[960px]:inset-y-0 max-[960px]:left-0 max-[960px]:z-40 max-[960px]:w-[min(20rem,88vw)] max-[960px]:shadow-overlay max-[960px]:not-data-open:hidden"
            id="changes-tree"
            data-part="tree"
            aria-label="Changed files"
            data-open={treeOpen() ? "" : undefined}
          >
            <div class="px-2.5 pt-2.5 pb-1.5">
              <SearchInput
                shortcut="/"
                id="changes-filter"
                placeholder="Filter files"
                aria-label="Filter files"
                value={filter()}
                onInput={(e) => setFilter(e.currentTarget.value)}
                onKeyDown={(e) => {
                  if (e.key !== "Escape") return;
                  setFilter("");
                  e.currentTarget.blur();
                }}
              />
            </div>
            <nav class="flex-1 overflow-y-auto px-1.5 pt-1 pb-4 text-sm" aria-label="Changed files tree">
              <TreeLevel dir={props.view.tree} depth={0} />
            </nav>
            <div class="grid gap-1 border-t border-border-soft px-3 py-2 text-xs text-muted">
              <span class="font-mono">
                {plural(total(), "file", "files")} <span class="text-add">+{props.view.added}</span>{" "}
                <span class="text-del">−{props.view.deleted}</span> against <code>origin/{props.view.base}</code>
              </span>
              <Show when={props.view.pr}>
                {(url) => (
                  <a href={url()} target="_blank" rel="noopener">
                    Pull request
                  </a>
                )}
              </Show>
              <label class="inline-flex items-center gap-1.5 whitespace-nowrap">
                <input id="changes-ws" type="checkbox" checked={ws() === true} onChange={(e) => setWs(e.currentTarget.checked)} />{" "}
                Ignore whitespace
              </label>
              <label class="inline-flex items-center gap-1.5 whitespace-nowrap">
                <input id="changes-wrap" type="checkbox" checked={wrap() === true} onChange={(e) => setWrap(e.currentTarget.checked)} />{" "}
                Wrap lines
              </label>
            </div>
          </aside>
          <div
            class="hidden bg-scrim max-[960px]:peer-data-open:fixed max-[960px]:peer-data-open:inset-0 max-[960px]:peer-data-open:z-35 max-[960px]:peer-data-open:block"
            onClick={() => setTreeOpen(false)}
          />
          <div
            data-part="diffs"
            class="min-w-0 overflow-y-auto overscroll-contain px-5 pt-4 pb-10 [scroll-padding-top:12px] max-phone:px-0 max-phone:pt-2.5 max-phone:pb-6 max-[960px]:col-start-1 max-[960px]:row-start-1"
            tabindex="-1"
          >
            <Show when={notice()}>
              <Alert word="attention" class="mb-3.5">
                {notice()}
              </Alert>
            </Show>
            <For each={props.view.files}>
              {(file, i) => (
                <div class={i() === pageIdx() ? "contents" : "max-phone:hidden"}>
                  <FileCard file={file} />
                </div>
              )}
            </For>
            <nav class="hidden items-center justify-between gap-2 px-2.5 pt-3 pb-1 max-phone:flex" aria-label="File pager">
              <Show when={props.view.files[pageIdx() - 1]} fallback={<span />}>
                {(prev) => (
                  <Button class="max-w-[42%] max-phone:h-11" onClick={() => setPageIdx(pageIdx() - 1)}>
                    <UiIcon name="back" />
                    <span class="truncate font-mono">{baseName(prev().Path)}</span>
                  </Button>
                )}
              </Show>
              <span class="text-sm text-meta tabular-nums">
                {pageIdx() + 1} of {total()}
              </span>
              <Show when={props.view.files[pageIdx() + 1]} fallback={<span />}>
                {(next) => (
                  <Button class="max-w-[42%] max-phone:h-11" onClick={() => setPageIdx(pageIdx() + 1)}>
                    <span class="truncate font-mono">{baseName(next().Path)}</span>
                    <UiIcon name="chev" />
                  </Button>
                )}
              </Show>
            </nav>
          </div>
        </Show>
      </div>

      <div
        data-part="rv-bar"
        class="pr-5 pb-4 pl-[calc(var(--tree-w)+1.25rem)] max-[960px]:pl-5 max-phone:px-2.5 max-phone:pb-2.5"
      >
        <div class="flex items-center gap-1 rounded-lg bg-raised py-2 pr-2 pl-3 shadow-raised max-phone:flex-wrap">
          <button
            id="comments-btn"
            class="inline-flex h-[30px] cursor-pointer items-center gap-1.5 rounded-sm border-0 bg-transparent px-2 font-medium text-fg-2 tabular-nums hover:bg-hover focus-visible:shadow-focus focus-visible:outline-none"
            type="button"
            title="Pending comments (Shift L)"
            aria-haspopup="dialog"
            onClick={() => setDrawer(true)}
          >
            <Icon class="size-3.5 text-muted" d={commentPath} />
            {plural(pending(), "comment", "comments")}
          </button>
          <span class="mx-1.5 h-[18px] w-px bg-border max-phone:hidden" aria-hidden="true" />
          <Select
            variant="chip"
            class="flex max-phone:hidden"
            label="Model"
            value={model()}
            onChange={setModel}
            options={props.view.request.models.map((m) => ({ value: m, label: m }))}
          />
          <Select
            variant="chip"
            class="flex max-phone:hidden"
            label="Effort"
            value={effort()}
            onChange={setEffort}
            options={[{ value: "", label: "Default effort" }, ...props.view.request.efforts.map((f) => ({ value: f, label: f }))]}
          />
          <span class="flex-1" />
          <Show when={allDone()}>
            <span class="mr-2 inline-flex items-center gap-2 font-medium text-fg-2">
              <StatusDot word="done">All {total()} files reviewed</StatusDot>
            </span>
          </Show>
          <Show when={props.view.can_raise}>
            <Button onClick={() => setRaiseOpen(true)}>Raise PR</Button>
          </Show>
          <Button
            variant={pending() > 0 || allDone() ? "primary" : "default"}
            class={
              props.view.can_follow_up
                ? "ml-1 max-phone:mt-1.5 max-phone:ml-0 max-phone:h-11 max-phone:flex-[1_0_100%]"
                : "ml-1 opacity-55 max-phone:mt-1.5 max-phone:ml-0 max-phone:h-11 max-phone:flex-[1_0_100%]"
            }
            onClick={() => (props.view.can_follow_up ? setRequestOpen(true) : setNotice(props.view.reason))}
          >
            Request changes
          </Button>
          <Show when={!props.view.can_follow_up}>
            <span id="request-why" class="sr-only">
              {props.view.reason}
            </span>
          </Show>
        </div>
      </div>

      <Show when={undo()}>
        {(c) => (
          <Toast action="Undo" onAction={() => void restoreComment(c())}>
            Comment on{" "}
            <span class="font-mono">
              {c().path}:{c().line}
            </span>{" "}
            deleted
          </Toast>
        )}
      </Show>

      <RequestDialog
        open={requestOpen()}
        api={props.api}
        request={props.view.request}
        model={model()}
        effort={effort()}
        onClose={() => setRequestOpen(false)}
        onRemove={(c) => void removeComment(c)}
        onGoto={gotoComment}
        onError={setNotice}
      />
      <RaiseDialog
        open={raiseOpen()}
        api={props.api}
        tip={props.view.tip}
        pending={pending()}
        onClose={() => setRaiseOpen(false)}
      />
      <CommentsDrawer
        open={drawer()}
        comments={allComments()}
        onClose={() => setDrawer(false)}
        onPick={(c) => {
          setDrawer(false);
          gotoComment(c);
        }}
      />
    </article>
  );
}

function CommentForm(props: {
  meta: string;
  label: string;
  initial: string;
  submit: string;
  hint: string;
  id?: string;
  onSubmit: (body: string) => void | Promise<void>;
  onCancel: () => void;
}) {
  const [body, setBody] = createSignal(props.initial);
  const [busy, setBusy] = createSignal(false);
  const submit = () => {
    if (!body().trim() || busy()) return;
    setBusy(true);
    void Promise.resolve(props.onSubmit(body())).finally(() => setBusy(false));
  };
  return (
    <tr class="review-thread" id={props.id}>
      <td colspan="3" class={threadCell}>
        <form
          class={`review-comment ${reviewBox} border-l-accent`}
          onSubmit={(e) => {
            e.preventDefault();
            submit();
          }}
          onKeyDown={(e) => {
            if (e.key === "Enter" && (e.metaKey || e.ctrlKey)) {
              e.preventDefault();
              submit();
            } else if (e.key === "Escape") {
              e.preventDefault();
              props.onCancel();
            }
          }}
        >
          <div class="flex items-center gap-2 text-xs text-muted">{props.meta}</div>
          <Textarea
            required
            autofocus
            aria-label={props.label}
            placeholder="Leave a comment for the agent"
            value={body()}
            onInput={(e) => setBody(e.currentTarget.value)}
          />
          <div class="flex items-center gap-2">
            <span class="text-xs text-muted">
              <Kbd>⌘</Kbd> <Kbd>Enter</Kbd> to {props.hint}, <Kbd>Esc</Kbd> to cancel
            </span>
            <span class="flex-1" />
            <Button onClick={props.onCancel}>Cancel</Button>
            <Button type="submit" variant="primary" disabled={busy()}>
              {props.submit}
            </Button>
          </div>
        </form>
      </td>
    </tr>
  );
}

function CommentsDrawer(props: {
  open: boolean;
  comments: PendingComment[];
  onClose: () => void;
  onPick: (c: PendingComment) => void;
}) {
  let dialog!: HTMLDialogElement;
  createEffect(
    () => props.open,
    (open) => {
      if (open && !dialog.open) dialog.showModal();
      else if (!open && dialog.open) dialog.close();
    },
  );
  return (
    <dialog
      ref={dialog}
      id="comments-drawer"
      class="inset-0 left-auto w-[min(26rem,100vw)] max-w-screen h-dvh max-h-dvh m-0 p-3 border-0 border-l border-border bg-surface"
      aria-labelledby="comments-drawer-title"
      onClose={() => props.onClose()}
    >
      <form
        method="dialog"
        class="flex items-center gap-2 pt-3.5 pr-3 pb-3 pl-[18px] border-b border-border-soft"
      >
        <h2 id="comments-drawer-title" class="m-0 mr-auto text-md font-semibold tracking-display">Pending comments</h2>
        <button type="submit" class={button({ variant: "ghost", small: true })}>
          Close
        </button>
      </form>
      <ol class="grid gap-2 mt-3">
        <For each={props.comments}>
          {(c) => (
            <li>
              <button
                class="grid gap-0.5 w-full min-h-9 p-2 border border-border rounded-sm bg-surface text-fg text-left cursor-pointer"
                type="button"
                onClick={() => props.onPick(c)}
              >
                <span class="font-mono text-xs text-fg-2">
                  {c.path}:{c.line}
                </span>
                <span class="whitespace-pre-wrap wrap-anywhere">{c.body}</span>
              </button>
            </li>
          )}
        </For>
      </ol>
      <Show when={props.comments.length === 0}>
        <p class="text-muted text-sm">
          No pending comments. Press <Kbd>c</Kbd> on a line to add one.
        </p>
      </Show>
    </dialog>
  );
}
