import { expect, test } from "bun:test";
import { searchedPath } from "./done.ts";

test("a search keeps the other filters and drops the page", () => {
  expect(searchedPath("/tickets", "?filter=done&range=7d&page=3", "ledger")).toBe(
    "/tickets?filter=done&range=7d&q=ledger",
  );
});

test("clearing the search removes it", () => {
  expect(searchedPath("/tickets", "?filter=done&q=old", "")).toBe("/tickets?filter=done");
  expect(searchedPath("/tickets", "", "")).toBe("/tickets");
});
