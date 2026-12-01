import { describe, expect, test } from "bun:test";
import {
  actionFor,
  carry,
  commentKeys,
  diffKeys,
  dirTotal,
  hunkTail,
  langOf,
  lineAt,
  lineSegments,
  nextChange,
  nextUnviewed,
  pairRuns,
  readRecord,
  segments,
  tokenize,
  treeMatches,
  viewedCount,
  viewedKey,
  viewedLabel,
  viewedPercent,
  whitespaceOnly,
  wordDiff,
  type Lang,
} from "./changes-logic";

const join = (s: string, l: Lang) =>
  tokenize(s, l)
    .map((t) => t.text)
    .join("");

describe("langOf", () => {
  test.each([
    ["a/b.go", "go"],
    ["x.tmpl", "go"],
    ["x.TSX", "ts"],
    ["m.sql", "sql"],
    ["Cargo.toml", "sh"],
    ["a.yaml", "sh"],
    ["README", ""],
    ["a.dir/file", ""],
    ["x.css", ""],
  ] as const)("%s", (path, want) => expect(langOf(path)).toBe(want));
});

describe("tokenize", () => {
  const cases: [Lang, string, string, string][] = [
    ["go", `func f() { return "a" + 12 } // done`, "//", "func"],
    ["ts", `const x = 'a'; // c`, "//", "const"],
    ["sql", "SELECT 1 -- c", "--", "SELECT"],
    ["sh", `if true; then echo "x" # c`, "#", "if"],
    ["", "anything // here", "", ""],
  ];
  test.each(cases)("%s round-trips and finds comments and keywords", (lang, line, marker, kw) => {
    expect(join(line, lang)).toBe(line);
    const toks = tokenize(line, lang);
    const com = toks.find((t) => t.kind === "com");
    if (marker) expect(com?.text.startsWith(marker)).toBe(true);
    else expect(com).toBeUndefined();
    if (kw) expect(toks.find((t) => t.kind === "kw")?.text).toBe(kw);
  });

  test("a comment marker of another language is plain text", () => {
    expect(tokenize("x -- y", "go").some((t) => t.kind === "com")).toBe(false);
    expect(tokenize("x // y", "sql").some((t) => t.kind === "com")).toBe(false);
  });

  test("sql keywords are case-insensitive, go keywords are not", () => {
    expect(tokenize("select", "sql")[0]?.kind).toBe("kw");
    expect(tokenize("Func", "go")[0]?.kind).toBe("text");
  });

  test("strings, numbers and template actions", () => {
    expect(tokenize(`"a // b"`, "go")).toEqual([{ kind: "str", text: `"a // b"` }]);
    expect(tokenize("42", "ts")).toEqual([{ kind: "num", text: "42" }]);
    expect(tokenize("{{.X}}", "go")[0]?.kind).toBe("kw");
    expect(join("{{.X}} y", "go")).toBe("{{.X}} y");
  });

  test("empty input", () => {
    expect(tokenize("", "go")).toEqual([]);
  });
});

describe("wordDiff", () => {
  const cases: [string, string][] = [
    ["same", "same"],
    ["ab", "abXY"],
    ["abXY", "ab"],
    ["aXb", "aYYb"],
    ["Xab", "Yab"],
    ["abX", "abY"],
    ["", "new"],
    ["aaa", "aa"],
  ];
  test.each(cases)("%j -> %j rejoins", (d, a) => {
    const r = wordDiff(d, a);
    for (const [s, x] of [[r.deleted, d], [r.added, a]] as const)
      expect(s.before + s.changed + s.after).toBe(x);
  });

  test("identical lines have no change", () => {
    const r = wordDiff("x", "x");
    expect(r.deleted.changed).toBe("");
    expect(r.added.changed).toBe("");
  });

  test("pure insertion", () => {
    const r = wordDiff("ab", "aXb");
    expect(r.deleted.changed).toBe("");
    expect(r.added.changed).toBe("X");
  });

  test("middle, start and end changes", () => {
    expect(wordDiff("aXb", "aYb").added).toEqual({ before: "a", changed: "Y", after: "b" });
    expect(wordDiff("Xb", "Yb").added).toEqual({ before: "", changed: "Y", after: "b" });
    expect(wordDiff("aX", "aY").added).toEqual({ before: "a", changed: "Y", after: "" });
  });
});

describe("treeMatches", () => {
  const paths = ["internal/web/a.go", "internal/store/b.go", "web/src/Diff.ts"];

  test("keeps ancestors of a match", () => {
    expect(treeMatches(paths, "a.go")).toEqual(
      new Set(["internal/web/a.go", "internal/web", "internal"]),
    );
  });
  test("is case-insensitive", () => {
    expect(treeMatches(paths, "DIFF")).toEqual(new Set(["web/src/Diff.ts", "web/src", "web"]));
  });
  test("empty query returns every path", () => {
    for (const p of paths) expect(treeMatches(paths, "").has(p)).toBe(true);
  });
  test("no match is empty", () => {
    expect(treeMatches(paths, "zzz").size).toBe(0);
  });
});

describe("diffKeys", () => {
  test("maps the documented keys", () => {
    expect(diffKeys.j).toBe("next-line");
    expect(diffKeys["{"]).toBe("first-file");
    expect(diffKeys["}"]).toBe("last-file");
    expect(diffKeys.v).toBe("toggle-viewed");
    expect(diffKeys.V).toBe("viewed-and-next");
    expect(diffKeys["?"]).toBe(undefined);
  });
});

describe("commentKeys", () => {
  test("c comments and Shift+L opens the drawer", () => {
    expect(commentKeys.c).toBe("comment");
    expect(commentKeys.L).toBe("comments");
    expect(commentKeys.l).toBe(undefined);
  });
});

describe("pairRuns", () => {
  test("pairs a deleted run with the added run after it, by position", () => {
    expect(pairRuns(["context", "deleted", "deleted", "added", "added", "added", "context"])).toEqual([
      [1, 3],
      [2, 4],
    ]);
  });

  test("leaves unmatched runs alone", () => {
    expect(pairRuns(["added", "deleted", "context", "deleted"])).toEqual([]);
  });
});

describe("segments", () => {
  test("splits tokens at the changed range", () => {
    const got = segments('x := "ab"', "go", { start: 6, end: 8 });
    expect(got.map((s) => s.text).join("")).toBe('x := "ab"');
    expect(got.filter((s) => s.changed).map((s) => s.text).join("")).toBe("ab");
    expect(got.find((s) => s.changed)?.kind).toBe("str");
  });

  test("marks nothing without a range", () => {
    expect(segments("return nil", "go").some((s) => s.changed)).toBe(false);
  });
});

describe("lineSegments", () => {
  test("marks the changed words of a paired deleted and added line only", () => {
    const got = lineSegments(["deleted", "added", "context"], ["a := 1", "a := 2", "b"], "go");
    expect(got[0]?.filter((s) => s.changed).map((s) => s.text)).toEqual(["1"]);
    expect(got[1]?.filter((s) => s.changed).map((s) => s.text)).toEqual(["2"]);
    expect(got[2]?.some((s) => s.changed)).toBe(false);
  });
});

describe("whitespaceOnly", () => {
  test("hides the deleted line of a pair that differs only in spacing", () => {
    const got = whitespaceOnly(["deleted", "added", "deleted", "added"], ["a  b", "a b", "x", "y"]);
    expect([...got.hidden]).toEqual([0]);
    expect([...got.kept]).toEqual([1]);
  });
});

describe("nextChange", () => {
  const rows = [0, 1, 1, 0, 1];

  test.each([
    [-1, 1, 1],
    [1, 1, 4],
    [4, 1, -1],
    [4, -1, 1],
    [2, -1, -1],
    [-1, -1, 4],
  ] as const)("from %i step %i lands on %i", (cur, step, want) => {
    expect(nextChange(rows, cur, step)).toBe(want);
  });

  test("treats adjacent runs from different files as separate", () => {
    expect(nextChange([1, 1, 2, 2], 0, 1)).toBe(2);
    expect(nextChange([1, 1, 2, 2], 3, -1)).toBe(0);
    expect(nextChange([1, 1, 2, 2, 2], 4, -1)).toBe(0);
    expect(nextChange([1, 2, 2], 0, 1)).toBe(1);
  });
});

describe("nextUnviewed", () => {
  test("skips viewed files and wraps", () => {
    expect(nextUnviewed([false, true, true, false], 0)).toBe(3);
    expect(nextUnviewed([false, true, true, false], 3)).toBe(0);
  });

  test("is -1 when every other file is viewed", () => {
    expect(nextUnviewed([true, true], 0)).toBe(-1);
  });
});

describe("actionFor", () => {
  const key = (k: string, extra = {}) => ({ key: k, ctrlKey: false, metaKey: false, altKey: false, isComposing: false, ...extra });

  test("maps diffKeys and ignores modified presses", () => {
    expect(actionFor(key("V"))).toBe("viewed-and-next");
    expect(actionFor(key("j", { metaKey: true }))).toBeUndefined();
    expect(actionFor(key("c"))).toBe("comment");
    expect(actionFor(key("L"))).toBe("comments");
    expect(actionFor(key("x"))).toBeUndefined();
  });
});

describe("lineAt", () => {
  test("a deleted line sits on the old side, every other on the new", () => {
    expect(lineAt({ Kind: "deleted", OldLine: 4, NewLine: 0 })).toEqual({ side: "old", line: 4 });
    expect(lineAt({ Kind: "added", OldLine: 0, NewLine: 7 })).toEqual({ side: "new", line: 7 });
    expect(lineAt({ Kind: "context", OldLine: 3, NewLine: 5 })).toEqual({ side: "new", line: 5 });
  });
});

describe("viewed record", () => {
  const prev = { tip: "t1", files: { a: "h1", b: "h2", c: "h3" } };

  test("viewedKey is per ticket", () => {
    expect(viewedKey("https://x/1")).toBe("cc:viewed:https://x/1");
  });

  test("carry keeps every mark on the same tip", () => {
    expect(carry(prev, "t1", { a: "h1", b: "h2", c: "h3" })).toEqual(prev);
  });

  test("carry keeps only marks whose diff hash is unchanged on a new tip", () => {
    expect(carry(prev, "t2", { a: "h1", b: "new", c: "h3" })).toEqual({ tip: "t2", files: { a: "h1", c: "h3" } });
  });

  test("carry drops a file removed from the diff", () => {
    expect(carry(prev, "t2", { a: "h1", b: "h2" })).toEqual({ tip: "t2", files: { a: "h1", b: "h2" } });
  });

  test("carry starts empty without a previous record", () => {
    expect(carry(null, "t2", { a: "h1" })).toEqual({ tip: "t2", files: {} });
  });

  test("readRecord rejects a corrupt record", () => {
    expect(readRecord(prev)).toEqual(prev);
    expect(readRecord(null)).toBeNull();
    expect(readRecord(["a"])).toBeNull();
    expect(readRecord({ tip: 1, files: {} })).toBeNull();
    expect(readRecord({ tip: "t", files: { a: 1, b: "h" } })).toEqual({ tip: "t", files: { b: "h" } });
  });

  test("viewedCount, viewedPercent and viewedLabel", () => {
    expect(viewedCount(2, 5)).toBe("2/5");
    expect(viewedPercent(1, 4)).toBe(25);
    expect(viewedPercent(0, 0)).toBe(0);
    expect(viewedLabel(4, 4)).toBe("4 of 4 viewed");
  });
});

describe("hunkTail", () => {
  test("keeps the last four lines and marks added and deleted ones", () => {
    const got = hunkTail("@@ -1 +1 @@\n a\n-b\n+c\n d");
    expect(got.map((l) => l.kind)).toEqual(["", "deleted", "added", ""]);
    expect(got[0]?.text).toBe(" a");
  });
});

describe("dirTotal", () => {
  test("counts files in a folder and every folder under it", () => {
    const tree = { path: "a", files: [0], dirs: [{ path: "a/b", files: [1, 2], dirs: [] }] };
    expect(dirTotal(tree)).toBe(3);
  });
});
