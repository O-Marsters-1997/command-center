import { expect, test } from "bun:test";
import { railPath, stampAgo } from "./rail-state";

test("railPath carries the current page and its query", () => {
  expect(railPath("/tickets?project=a")).toBe("/rail?current=%2Ftickets%3Fproject%3Da");
});

test("stampAgo says never without a stamp", () => {
  const at = Date.parse("2026-01-01T00:01:00Z");
  expect(stampAgo("", at)).toBe("never");
  expect(stampAgo("2026-01-01T00:00:00Z", at)).toBe("1m ago");
});
