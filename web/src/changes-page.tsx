import { useParams } from "@solidjs/router";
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
import { postForm } from "./changes-api.ts";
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
  type ViewedRecord,
} from "./changes-logic.ts";
import { RaiseDialog, RequestDialog } from "./changes-request.tsx";
import { persisted } from "./persisted.ts";
import { Button } from "./ui/button.tsx";
import { Flag } from "./ui/flag.tsx";
import { Meter } from "./ui/meter.tsx";
import { useView } from "./view.ts";
import type { DiffLine } from "./wire/git.ts";
import type {
  ChangedFile,
  ChangesPage as ChangesView,
  Expansion,
  GapRow,
  PendingComment,
  TreeDir,
} from "./wire/view.ts";

type Target = { path: string; side: LineSide; line: number };
type Opened = { above: DiffLine[]; below: DiffLine[]; gap: GapRow };

const lineSelector = "details.diff-file[open] tr.diff-line:not([hidden])";
const kindLabel = (kind: string) => kind.charAt(0).toUpperCase() + kind.slice(1);
const sideLabel = (side: string, line: number) => (side === "old" ? `Removed line ${line}` : `Line ${line}`);

function Icon(props: { d: string; class?: string }) {
  return (
    <svg class={["icon", props.class]} viewBox="0 0 24 24" aria-hidden="true">
      <path d={props.d} />
    </svg>
  );
}

export function ChangesPage() {
  const params = useParams<{ owner: string; name: string; n: string }>();
  const path = () => `/s/${params.owner}/${params.name}/${params.n}/changes`;
  const view = useView<ChangesView>(path, "id");
  return (
    <section data-route="changes">
      <Errored
        fallback={(err) =>
          String(err()).endsWith(": 404") ? (
            <p class="text-muted">This ticket has no diff to review.</p>
          ) : (
            <p role="alert">The changes failed to load.</p>
          )
        }
      >
        <Loading fallback={<p>Loading changes…</p>}>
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
      await postForm(`${props.api}${url}`, new URLSearchParams(fields));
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
      const res = await fetch(`/api${props.api}/expand?${q.toString()}`);
      if (!res.ok) throw new Error(await res.text());
      const x = (await res.json()) as Expansion;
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
          class={["diff-line", `diff-${row.line.Kind}`, { "has-comment": comments().length > 0, "is-focus": focus() === rid(), "diff-ws": row.ws }]}
          data-kind={row.line.Kind}
          data-side={at().side}
          data-line={at().line}
          data-rid={rid()}
          hidden={row.hidden}
          onClick={(e) => {
            if (!(e.target as Element).closest("button")) focusRow(e.currentTarget, false);
          }}
        >
          <td class="diff-no">
            <button
              type="button"
              class="diff-add-comment"
              aria-label={`${comments().length > 0 ? "Add another comment on" : "Comment on"} line ${at().line}`}
              title="Comment  c"
              onClick={() => setForm({ path: row.file.Path, ...at() })}
            >
              <Icon class="icon-add" d="M21 12a8 8 0 0 1-11.6 7.1L4 20.5l1.4-4.6A8 8 0 1 1 21 12ZM12 9v6M9 12h6" />
              <Icon class="icon-has" d="M21 12a8 8 0 0 1-11.6 7.1L4 20.5l1.4-4.6A8 8 0 1 1 21 12Z" />
            </button>
            {row.line.OldLine || ""}
          </td>
          <td class="diff-no">{row.line.NewLine || ""}</td>
          <td class="diff-text">
            <pre>
              <span class="diff-sign" aria-hidden="true">
                {row.line.Kind === "added" ? "+" : row.line.Kind === "deleted" ? "−" : " "}
              </span>
              <For each={row.segs}>
                {(s) =>
                  s.changed ? (
                    <mark class={[s.kind !== "text" && `tk-${s.kind}`, "diff-word"]}>{s.text}</mark>
                  ) : (
                    <span class={s.kind !== "text" ? `tk-${s.kind}` : undefined}>{s.text}</span>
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
      <td colspan="3">
        <div class="review-comment">
          <div class="review-head">
            <Flag>Pending</Flag>
            <span>{sideLabel(t.comment.side, t.comment.line)}</span>
            <span class="sp" />
            <button
              type="button"
              class="btn btn-ghost btn-sm"
              aria-label={`Edit comment on line ${t.comment.line}`}
              onClick={() => setEditing(t.comment.id)}
            >
              Edit
            </button>
            <button
              type="button"
              class="btn btn-ghost btn-sm"
              aria-label={`Delete comment on line ${t.comment.line}`}
              onClick={() => void removeComment(t.comment)}
            >
              Delete
            </button>
          </div>
          <p class="review-body">{t.comment.body}</p>
        </div>
      </td>
    </tr>
  );

  const GapButtons = (g: { file: ChangedFile; hunk: number }) => {
    const gap = () => opened[`${g.file.Path}\u0000${g.hunk}`]?.gap ?? g.file.gaps[g.hunk];
    return (
      <Show when={(gap()?.remaining ?? 0) > 0}>
        <tr class="diff-gap">
          <td colspan="3">
            <span class="diff-gap-count">
              {plural(gap()?.remaining ?? 0, "hidden line", "hidden lines")}
            </span>
            <Show when={g.file.Hunks[g.hunk]?.Section}>
              {" · "}
              <span class="diff-gap-section">{g.file.Hunks[g.hunk]?.Section}</span>
            </Show>{" "}
            <Show
              when={gap()?.can_expand_all}
              fallback={
                <>
                  <button type="button" class="diff-gap-btn" onClick={() => void expand(g.file, g.hunk, "above")}>
                    Expand down
                  </button>{" "}
                  <button type="button" class="diff-gap-btn" onClick={() => void expand(g.file, g.hunk, "below")}>
                    Expand up
                  </button>
                </>
              }
            >
              <button type="button" class="diff-gap-btn" onClick={() => void expand(g.file, g.hunk, "all")}>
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
    return (
      <details
        class={["diff-file", { "is-viewed": file().Path in viewedFiles() }]}
        id={file().id}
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
        <summary class="diff-head" tabindex="-1">
          <button
            class="btn btn-ghost btn-sm btn-icon"
            type="button"
            aria-expanded={isOpen(file()) ? "true" : "false"}
            aria-label="Collapse file"
            onClick={(e) => {
              e.preventDefault();
              setClosed((draft) => {
                draft[file().Path] = isOpen(file());
              });
            }}
          >
            <Icon class="diff-chev" d="m9 6 6 6-6 6" />
          </button>
          <span class="diff-path font-mono text-sm" title={file().Path}>
            <Show when={file().OldPath}>{file().OldPath} → </Show>
            <span class="diff-path-dir">{dir()}</span>
            <b>{base()}</b>
          </span>
          <button
            class="btn btn-ghost btn-sm btn-icon"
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
            {(m) => (
              <Flag warning title={`rule ${m().rule}`}>
                protected
              </Flag>
            )}
          </Show>
          <span class="diff-head-end">
            <span class="font-mono text-xs">
              <span class="diff-added-count">+{file().Added}</span> <span class="diff-deleted-count">−{file().Deleted}</span>
            </span>
            <span class="diff-bars" aria-hidden="true">
              <For each={file().bar}>{(cell) => <i class={cell ? `diff-bar-${cell}` : undefined} />}</For>
            </span>
            <label class="diff-viewed" onClick={(e) => e.stopPropagation()}>
              <input
                type="checkbox"
                checked={file().Path in viewedFiles()}
                onChange={(e) => setViewed(file().Path, e.currentTarget.checked)}
              />
              <Icon d="m5 12.5 4.5 4.5L19 7.5" />
              Viewed
            </label>
          </span>
        </summary>
        <Show
          when={!file().Binary}
          fallback={<p class="diff-note">Binary file not shown.</p>}
        >
          <Show when={file().Hunks.length > 0} fallback={<p class="diff-note">No content changes.</p>}>
            <div class="diff-scroll">
              <table class="diff-hunk font-mono">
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
      </details>
    );
  };

  const TreeLevel = (t: { dir: TreeDir }) => (
    <>
      <For each={t.dir.dirs}>
        {(d) => (
          <details class="tree-dir" data-dir open hidden={!matches().has(d.path)}>
            <summary class="tree-row">
              <Icon class="tree-chev" d="m9 6 6 6-6 6" />
              <span class="tree-name">{d.name}</span>
              <span class="changes-stat">
                {viewedCount(
                  props.view.files.filter((f) => f.Path.startsWith(`${d.path}/`) && f.Path in viewedFiles()).length,
                  dirTotal(d),
                )}
              </span>
            </summary>
            <TreeLevel dir={d} />
          </details>
        )}
      </For>
      <For each={t.dir.files}>
        {(idx) => {
          const file = () => props.view.files[idx];
          return (
            <Show when={file()}>
              {(f) => (
                <div
                  class={["tree-row", "tree-file", { "is-active": active() === f().Path }]}
                  data-file={f().Path}
                  hidden={!matches().has(f().Path)}
                >
                  <input
                    type="checkbox"
                    aria-label={`Viewed ${f().Path}`}
                    checked={f().Path in viewedFiles()}
                    onChange={(e) => setViewed(f().Path, e.currentTarget.checked)}
                  />
                  <span class={`tree-kind tree-kind-${f().Kind}`} title={kindLabel(f().Kind)} role="img" aria-label={kindLabel(f().Kind)} />
                  <a
                    class="tree-name"
                    href={`#${f().id}`}
                    title={f().Path}
                    onClick={() => {
                      setActive(f().Path);
                      setTreeOpen(false);
                    }}
                  >
                    {f().Path.slice(f().Path.lastIndexOf("/") + 1)}
                  </a>
                  <Show when={f().protected}>
                    <Flag warning>protected</Flag>
                  </Show>
                  <Show when={(props.view.comments[f().Path]?.length ?? 0) > 0}>
                    <span class="chip-count tree-comments">{props.view.comments[f().Path]?.length}</span>
                  </Show>
                </div>
              )}
            </Show>
          );
        }}
      </For>
    </>
  );

  const total = () => props.view.files.length;
  const pending = () => allComments().length;

  return (
    <article class={["changes", { "is-wrap": wrap() === true }]} data-ticket={props.view.ticket} data-tip={props.view.tip}>
      <header class="changes-toolbar">
        <Show when={total() > 0}>
          <button
            class="btn btn-ghost btn-sm btn-icon changes-navbtn"
            type="button"
            aria-controls="changes-tree"
            aria-expanded={treeOpen() ? "true" : "false"}
            aria-label="Show files"
            onClick={() => setTreeOpen(!treeOpen())}
          >
            <Icon d="M3 6h18M3 12h18M3 18h12" />
          </button>
        </Show>
        <a class="pill-tab" href={props.view.session_path}>
          ‹ Session
        </a>
        <span class="changes-sm-hide font-mono text-sm">
          {plural(total(), "file", "files")} <span class="diff-added-count">+{props.view.added}</span>{" "}
          <span class="diff-deleted-count">−{props.view.deleted}</span>
        </span>
        <span class="changes-sm-hide text-muted text-sm">
          against <code>origin/{props.view.base}</code>
        </span>
        <Show when={props.view.pr}>
          {(url) => (
            <a class="text-sm" href={url()} target="_blank" rel="noopener">
              Pull request
            </a>
          )}
        </Show>
        <label class="changes-check changes-sm-hide">
          <input id="changes-ws" type="checkbox" checked={ws() === true} onChange={(e) => setWs(e.currentTarget.checked)} /> Ignore
          whitespace
        </label>
        <label class="changes-check changes-sm-hide">
          <input id="changes-wrap" type="checkbox" checked={wrap() === true} onChange={(e) => setWrap(e.currentTarget.checked)} /> Wrap
          lines
        </label>
        <span class="changes-progress">
          <span class="text-sm" aria-live="polite">
            {viewedLabel(doneCount(), total())}
          </span>
          <Meter word="done" percent={viewedPercent(doneCount(), total())} label="Files viewed" />
        </span>
        <button
          id="comments-btn"
          class="btn btn-ghost btn-sm"
          type="button"
          title="Pending comments (Shift L)"
          aria-label="Pending comments"
          onClick={() => setDrawer(true)}
        >
          <Icon d="M4 5h16v11H9l-5 4Z" />
          <span class="chip-count">{pending()}</span>
        </button>
        <Show when={props.view.can_raise}>
          <button id="raise-pr" class="btn btn-lg" type="button" onClick={() => setRaiseOpen(true)}>
            Raise PR
          </button>
        </Show>
        <Show
          when={props.view.can_follow_up}
          fallback={
            <>
              <button
                id="request-changes"
                class="btn btn-primary btn-lg"
                type="button"
                aria-disabled="true"
                aria-describedby="request-why"
                title={props.view.reason}
                onClick={() => setNotice(props.view.reason)}
              >
                Request changes
              </button>
              <span id="request-why" hidden>
                {props.view.reason}
              </span>
            </>
          }
        >
          <button id="request-changes" class="btn btn-primary btn-lg" type="button" onClick={() => setRequestOpen(true)}>
            Request changes
            <Show when={pending() > 0}>
              <span class="chip-count" aria-hidden="true">
                {pending()}
              </span>
              <span class="sr-only">({plural(pending(), "pending comment", "pending comments")})</span>
            </Show>
          </button>
        </Show>
      </header>

      <Show when={notice()}>
        <p class="flag flag-warning" role="alert">
          {notice()}
        </p>
      </Show>
      <Show when={undo()}>
        {(c) => (
          <div class="toast" role="status">
            Comment on{" "}
            <span class="font-mono">
              {c().path}:{c().line}
            </span>{" "}
            deleted
            <button type="button" onClick={() => void restoreComment(c())}>
              Undo
            </button>
          </div>
        )}
      </Show>

      <RequestDialog
        open={requestOpen()}
        api={props.api}
        request={props.view.request}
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

      <Show when={total() > 0} fallback={<p class="text-muted">Nothing differs from <code>origin/{props.view.base}</code>.</p>}>
        <div class="changes-body">
          <aside class="changes-tree" id="changes-tree" aria-label="Changed files" data-open={treeOpen() ? "" : undefined}>
            <div class="changes-tree-head">
              Files changed{" "}
              <span class="changes-stat">
                <span class="diff-added-count">+{props.view.added}</span> <span class="diff-deleted-count">−{props.view.deleted}</span>
              </span>
              <button
                class="btn btn-ghost btn-sm btn-icon"
                type="button"
                title="Collapse all folders"
                aria-label="Collapse all folders"
                onClick={() => {
                  for (const d of document.querySelectorAll<HTMLDetailsElement>("details[data-dir]")) d.open = false;
                }}
              >
                <Icon d="m6 4 6 6 6-6M6 20l6-6 6 6" />
              </button>
            </div>
            <label class="changes-filter">
              <input
                id="changes-filter"
                type="search"
                placeholder="Filter files…"
                aria-label="Filter files"
                autocomplete="off"
                value={filter()}
                onInput={(e) => setFilter(e.currentTarget.value)}
                onKeyDown={(e) => {
                  if (e.key !== "Escape") return;
                  setFilter("");
                  e.currentTarget.blur();
                }}
              />
              <kbd aria-hidden="true">/</kbd>
            </label>
            <nav class="changes-tree-list" aria-label="Changed files tree">
              <TreeLevel dir={props.view.tree} />
            </nav>
            <div class="changes-tree-foot">
              <button
                class="btn btn-ghost btn-sm"
                type="button"
                onClick={() => document.querySelector<HTMLElement>("[data-key='?']")?.click()}
              >
                Shortcuts <kbd>?</kbd>
              </button>
            </div>
          </aside>
          <div class="changes-scrim" onClick={() => setTreeOpen(false)} />
          <div class="changes-files">
            <For each={props.view.files}>{(file) => <FileCard file={file} />}</For>
          </div>
        </div>
      </Show>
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
      <td colspan="3">
        <form
          class="review-comment"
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
          <div class="review-meta">{props.meta}</div>
          <textarea
            required
            autofocus
            aria-label={props.label}
            placeholder="Leave a comment for the agent"
            value={body()}
            onInput={(e) => setBody(e.currentTarget.value)}
          />
          <div class="review-actions">
            <span class="review-hint">
              <kbd>⌘</kbd> <kbd>Enter</kbd> to {props.hint}, <kbd>Esc</kbd> to cancel
            </span>
            <span class="sp" />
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
      class="comments-drawer"
      aria-labelledby="comments-drawer-title"
      onClose={() => props.onClose()}
    >
      <form method="dialog" class="key-sheet-head">
        <h2 id="comments-drawer-title">Pending comments</h2>
        <button type="submit" class="btn btn-ghost btn-sm">
          Close
        </button>
      </form>
      <ol class="comments-list">
        <For each={props.comments}>
          {(c) => (
            <li>
              <button type="button" onClick={() => props.onPick(c)}>
                <span class="loc">
                  {c.path}:{c.line}
                </span>
                <span class="body">{c.body}</span>
              </button>
            </li>
          )}
        </For>
      </ol>
      <Show when={props.comments.length === 0}>
        <p class="text-muted text-sm">
          No pending comments. Press <kbd>c</kbd> on a line to add one.
        </p>
      </Show>
    </dialog>
  );
}
