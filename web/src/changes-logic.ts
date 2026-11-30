export type Lang = "go" | "ts" | "sql" | "sh" | "";
export type TokenKind = "kw" | "str" | "num" | "com" | "text";
export type Token = { kind: TokenKind; text: string };
export type Split = { before: string; changed: string; after: string };

export type DiffAction =
  | "next-line"
  | "prev-line"
  | "next-change"
  | "prev-change"
  | "next-file"
  | "prev-file"
  | "first-file"
  | "last-file"
  | "toggle-viewed"
  | "viewed-and-next"
  | "collapse"
  | "filter";

export const diffKeys: Readonly<Record<string, DiffAction>> = {
  j: "next-line",
  k: "prev-line",
  n: "next-change",
  p: "prev-change",
  "]": "next-file",
  "[": "prev-file",
  "}": "last-file",
  "{": "first-file",
  v: "toggle-viewed",
  V: "viewed-and-next",
  o: "collapse",
  "/": "filter",
};

export type CommentAction = "comment" | "comments";

export const commentKeys: Readonly<Record<string, CommentAction>> = {
  c: "comment",
  L: "comments",
};

const keywords: Record<Exclude<Lang, "">, Set<string>> = {
  go: new Set(
    "break case chan const continue default defer else fallthrough for func go goto if import interface map package range return select struct switch type var nil true false".split(
      " ",
    ),
  ),
  ts: new Set(
    "const let var function return if else for while import export from class extends new async await type interface null undefined true false this switch case break default throw try catch of in as".split(
      " ",
    ),
  ),
  sql: new Set(
    "select from where insert into values update set delete create table alter add column index not null default primary key references on conflict do and or begin end commit transaction drop".split(
      " ",
    ),
  ),
  sh: new Set(
    "if then else fi for do done case esac function return export local echo set".split(
      " ",
    ),
  ),
};

const byExtension: Record<string, Lang> = {
  go: "go",
  tmpl: "go",
  ts: "ts",
  tsx: "ts",
  js: "ts",
  mjs: "ts",
  sql: "sql",
  sh: "sh",
  toml: "sh",
  yml: "sh",
  yaml: "sh",
};

const commentMarker: Record<Exclude<Lang, "">, string> = {
  go: "//",
  ts: "//",
  sql: "--",
  sh: "#",
};

export function langOf(path: string): Lang {
  const name = path.slice(path.lastIndexOf("/") + 1);
  const dot = name.lastIndexOf(".");
  return dot < 0 ? "" : (byExtension[name.slice(dot + 1).toLowerCase()] ?? "");
}

export function tokenize(text: string, lang: Lang): Token[] {
  if (!lang) return text ? [{ kind: "text", text }] : [];
  const re = new RegExp(
    `(${commentMarker[lang]}.*$)|("(?:[^"\\\\]|\\\\.)*"|'(?:[^'\\\\]|\\\\.)*'|\`[^\`]*\`)|(\\b\\d[\\w.]*\\b)|([A-Za-z_]\\w*)|(\\{\\{.*?\\}\\})`,
    "g",
  );
  const out: Token[] = [];
  const push = (kind: TokenKind, s: string) => {
    if (!s) return;
    const prev = out[out.length - 1];
    if (kind === "text" && prev?.kind === "text") prev.text += s;
    else out.push({ kind, text: s });
  };
  let last = 0;
  for (const m of text.matchAll(re)) {
    push("text", text.slice(last, m.index));
    const [t, com, str, num, word, tmpl] = m;
    if (com) push("com", t);
    else if (str) push("str", t);
    else if (num) push("num", t);
    else if (tmpl && lang === "go") push("kw", t);
    else if (word && keywords[lang].has(lang === "sql" ? t.toLowerCase() : t))
      push("kw", t);
    else push("text", t);
    last = m.index + t.length;
  }
  push("text", text.slice(last));
  return out;
}

export function wordDiff(
  deleted: string,
  added: string,
): { deleted: Split; added: Split } {
  let p = 0;
  while (p < deleted.length && p < added.length && deleted[p] === added[p]) p++;
  let s = 0;
  while (
    s < deleted.length - p &&
    s < added.length - p &&
    deleted[deleted.length - 1 - s] === added[added.length - 1 - s]
  )
    s++;
  const split = (x: string): Split => ({
    before: x.slice(0, p),
    changed: x.slice(p, x.length - s),
    after: x.slice(x.length - s),
  });
  return { deleted: split(deleted), added: split(added) };
}

export function treeMatches(
  paths: readonly string[],
  query: string,
): Set<string> {
  const q = query.toLowerCase();
  const out = new Set<string>();
  for (const path of paths) {
    if (!path.toLowerCase().includes(q)) continue;
    out.add(path);
    for (let i = path.indexOf("/"); i >= 0; i = path.indexOf("/", i + 1))
      out.add(path.slice(0, i));
  }
  return out;
}

export type Segment = { kind: TokenKind; text: string; changed: boolean };

export function pairRuns(kinds: readonly string[]): [number, number][] {
  const pairs: [number, number][] = [];
  let i = 0;
  while (i < kinds.length) {
    const del = i;
    while (kinds[i] === "deleted") i++;
    const add = i;
    while (kinds[i] === "added") i++;
    const n = Math.min(add - del, i - add);
    for (let k = 0; k < n; k++) pairs.push([del + k, add + k]);
    if (i === del) i++;
  }
  return pairs;
}

export function segments(text: string, lang: Lang, range?: { start: number; end: number }): Segment[] {
  const out: Segment[] = [];
  let at = 0;
  for (const t of tokenize(text, lang)) {
    const end = at + t.text.length;
    const cuts = range ? [range.start, range.end].filter((c) => c > at && c < end) : [];
    let from = at;
    for (const to of [...cuts, end]) {
      const changed = range !== undefined && from >= range.start && to <= range.end;
      out.push({ kind: t.kind, text: t.text.slice(from - at, to - at), changed });
      from = to;
    }
    at = end;
  }
  return out;
}

export function lineSegments(kinds: readonly string[], texts: readonly string[], lang: Lang): Segment[][] {
  const out = texts.map((text) => segments(text, lang));
  for (const [d, a] of pairRuns(kinds)) {
    const split = wordDiff(texts[d] ?? "", texts[a] ?? "");
    const range = (s: Split) => ({ start: s.before.length, end: s.before.length + s.changed.length });
    out[d] = segments(texts[d] ?? "", lang, range(split.deleted));
    out[a] = segments(texts[a] ?? "", lang, range(split.added));
  }
  return out;
}

const stripSpace = (s: string) => s.replace(/\s+/g, "");

export function whitespaceOnly(kinds: readonly string[], texts: readonly string[]): { hidden: Set<number>; kept: Set<number> } {
  const hidden = new Set<number>();
  const kept = new Set<number>();
  for (const [d, a] of pairRuns(kinds)) {
    if (stripSpace(texts[d] ?? "") !== stripSpace(texts[a] ?? "")) continue;
    hidden.add(d);
    kept.add(a);
  }
  return { hidden, kept };
}

export function nextChange(runs: readonly number[], cur: number, step: 1 | -1): number {
  let i = cur;
  const id = runs[cur];
  if (i >= 0) while (id && runs[i] === id) i += step;
  else i = step === 1 ? 0 : runs.length - 1;
  while (i >= 0 && i < runs.length && !runs[i]) i += step;
  if (i < 0 || i >= runs.length) return -1;
  if (step === -1) while (i > 0 && runs[i - 1] === runs[i]) i--;
  return i;
}

export function nextUnviewed(viewed: readonly boolean[], cur: number): number {
  for (let k = 1; k < viewed.length; k++) {
    const i = (cur + k) % viewed.length;
    if (!viewed[i]) return i;
  }
  return -1;
}

export function actionFor(
  e: Pick<KeyboardEvent, "key" | "ctrlKey" | "metaKey" | "altKey" | "isComposing">,
): DiffAction | CommentAction | undefined {
  if (e.ctrlKey || e.metaKey || e.altKey || e.isComposing) return undefined;
  return diffKeys[e.key] ?? commentKeys[e.key];
}

export type LineSide = "old" | "new";

export function lineAt(l: { Kind: string; OldLine: number; NewLine: number }): { side: LineSide; line: number } {
  return l.Kind === "deleted" ? { side: "old", line: l.OldLine } : { side: "new", line: l.NewLine };
}

export function lineKey(path: string, side: LineSide, line: number): string {
  return `${path}\u0000${side}\u0000${line}`;
}

export type ViewedRecord = { tip: string; files: Record<string, string> };

export function viewedKey(ticketURL: string): string {
  return `cc:viewed:${ticketURL}`;
}

export function carry(
  prev: ViewedRecord | null,
  tip: string,
  hashes: Readonly<Record<string, string>>,
): ViewedRecord {
  const files: Record<string, string> = {};
  for (const [path, hash] of Object.entries(prev?.files ?? {})) {
    if (hashes[path] === hash) files[path] = hash;
  }
  return { tip, files };
}

export function readRecord(parsed: unknown): ViewedRecord | null {
  if (typeof parsed !== "object" || parsed === null) return null;
  const { tip, files } = parsed as Record<string, unknown>;
  if (typeof tip !== "string" || typeof files !== "object" || files === null || Array.isArray(files)) return null;
  const kept = Object.entries(files).filter((e): e is [string, string] => typeof e[1] === "string");
  return { tip, files: Object.fromEntries(kept) };
}

export function viewedLabel(done: number, total: number): string {
  return `${done} of ${total} viewed`;
}

export function viewedCount(done: number, total: number): string {
  return `${done}/${total}`;
}

export function viewedPercent(done: number, total: number): number {
  return total === 0 ? 0 : Math.round((done / total) * 100);
}

export function plural(n: number, one: string, many: string): string {
  return `${n} ${n === 1 ? one : many}`;
}

export type HunkTailLine = { text: string; kind: "added" | "deleted" | "" };

export function hunkTail(hunk: string, count = 4): HunkTailLine[] {
  return hunk
    .split("\n")
    .slice(-count)
    .map((text) => ({ text, kind: text.startsWith("+") ? "added" : text.startsWith("-") ? "deleted" : "" }));
}

export type DirNode = { path: string; dirs: readonly DirNode[]; files: readonly number[] };

export function dirTotal(d: DirNode): number {
  return d.files.length + d.dirs.reduce((n, c) => n + dirTotal(c), 0);
}
