import { expect, test } from "bun:test";
import {
  clampWidth,
  keyedWidth,
  markInitial,
  noMatch,
  railPath,
  sidebar,
  stampAgo,
  waitingCount,
  waitingLine,
  withOpen,
} from "./rail-state";

const settled = { key: "settled", open: true, items: [] };

test("a feature's waiting count adds blocked and ready tickets to the listed ones", () => {
  const feature = { waiting: [{}, {}], blocked: 2, ready: 1 };
  expect(waitingCount(feature as never)).toBe(5);
  expect(waitingLine(feature)).toBe("2 blocked, 1 ready");
  expect(waitingLine({ blocked: 0, ready: 3 })).toBe("3 ready");
  expect(waitingLine({ blocked: 0, ready: 0 })).toBe("");
});

test("noMatch needs a query and nothing left in any section", () => {
  const empty = { needs_you: [], features: [], settled };
  expect(noMatch({ ...empty, query: "zzz" })).toBe(true);
  expect(noMatch({ ...empty, query: "" })).toBe(false);
  expect(noMatch({ ...empty, query: "a", needs_you: [{}] as never })).toBe(false);
});

test("markInitial upper-cases the first letter", () => {
  expect(markInitial("acme")).toBe("A");
  expect(markInitial("")).toBe("");
});

test("keyedWidth steps the width with the arrow keys and ignores other keys", () => {
  expect(keyedWidth(300, "ArrowLeft")).toBe(284);
  expect(keyedWidth(300, "ArrowRight")).toBe(316);
  expect(keyedWidth(sidebar.max, "ArrowRight")).toBe(sidebar.max);
  expect(keyedWidth(sidebar.min, "ArrowLeft")).toBe(sidebar.min);
  expect(keyedWidth(300, "Enter")).toBeNull();
});

test("clampWidth holds the width between the bounds and rounds it", () => {
  expect(clampWidth(100)).toBe(sidebar.min);
  expect(clampWidth(1000)).toBe(sidebar.max);
  expect(clampWidth(312.6)).toBe(313);
  expect(clampWidth(Number.NaN)).toBe(sidebar.initial);
});

test("withOpen adds a closed key and drops a reopened one", () => {
  expect(withOpen(["x", "y"], "z", false)).toEqual(["x", "y", "z"]);
  expect(withOpen(["x", "y"], "x", true)).toEqual(["y"]);
  expect(withOpen(["x", "y"], "y", false)).toEqual(["x", "y"]);
  expect(withOpen([], "k", false)).toEqual(["k"]);
});

test("railPath carries the current page and only a non-empty query", () => {
  expect(railPath("/tickets?project=a", "")).toBe("/rail?current=%2Ftickets%3Fproject%3Da");
  expect(railPath("/", "bill ing")).toBe("/rail?current=%2F&q=bill+ing");
});

test("stampAgo says never without a stamp", () => {
  const at = Date.parse("2026-01-01T00:01:00Z");
  expect(stampAgo("", at)).toBe("never");
  expect(stampAgo("2026-01-01T00:00:00Z", at)).toBe("1m ago");
});
