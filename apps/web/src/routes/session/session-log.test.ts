import { describe, expect, test } from "bun:test";
import { appendBoundary, appendLive, draftFor, isPinned, saveDraft, type LiveItem } from "./session-log.ts";
import type { LogLine } from "@cc/wire/transcripts.ts";

const line = (over: Partial<LogLine>): LogLine => ({ call_id: "", replace: false, ...over }) as LogLine;

describe("appendLive", () => {
  test("a replacing line takes the place of its call", () => {
    const start: LiveItem[] = [{ run: false, line: line({ call_id: "a", result: "" }) }];
    const next = appendLive(start, line({ call_id: "a", replace: true, result: "ok" }));
    expect(next).toHaveLength(1);
    expect(next[0]).toEqual({ run: false, line: line({ call_id: "a", replace: true, result: "ok" }) });
  });

  test("a new line and a run boundary append in order", () => {
    const items = appendBoundary(appendLive([], line({ call_id: "a" })));
    expect(items.map((i) => i.run)).toEqual([false, true]);
  });
});

describe("isPinned", () => {
  test("pinned at the bottom, released when scrolled up", () => {
    expect(isPinned(900, 100, 1000)).toBe(true);
    expect(isPinned(100, 100, 1000)).toBe(false);
  });
});

describe("drafts", () => {
  test("kept per ticket and dropped when emptied", () => {
    saveDraft("t1", "hello");
    expect(draftFor("t1")).toBe("hello");
    expect(draftFor("t2")).toBe("");
    saveDraft("t1", "");
    expect(draftFor("t1")).toBe("");
  });
});
