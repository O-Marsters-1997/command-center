import { expect, test } from "bun:test";
import { activitySearch } from "./activity-query.ts";

test("empty filters are left out of the activity path", () => {
  const form = new FormData();
  form.set("q", "");
  form.set("verb", "kill");
  form.set("outcome", "failed");
  expect(activitySearch(form)).toBe("/activity?verb=kill&outcome=failed");
  expect(activitySearch(new FormData())).toBe("/activity");
});
