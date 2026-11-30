import { expect, test } from "bun:test";
import { connectionNotice, failureText, verbFailure } from "./failure.ts";

test("a failed response names its status", () => {
  expect(failureText("responseError", 500)).toContain("500");
});

test("a 503 says the database is unreachable", () => {
  expect(failureText("responseError", 503)).toBe("The database is unreachable.");
});

test("a request that never arrived says so", () => {
  expect(failureText("sendError")).toBe("Could not reach the server.");
});

test("a 409 shows the row's state from the response body", () => {
  expect(verbFailure(409, "o/r#1 is merged and does not offer kill: PR merged\n")).toBe(
    "o/r#1 is merged and does not offer kill: PR merged",
  );
});

test("a verb failure other than a 409 uses the failure wording", () => {
  expect(verbFailure(500, "boom")).toBe(failureText("responseError", 500));
  expect(verbFailure(409, " ")).toBe(failureText("responseError", 409));
});

const up = { online: true, streamDown: false, databaseDown: false };

test("a healthy connection shows no notice", () => {
  expect(connectionNotice(up, "now", "")).toBeUndefined();
});

test("a lost stream shows reconnecting with the last update's age", () => {
  expect(connectionNotice({ ...up, streamDown: true }, "2m", "")).toEqual({
    word: "attention",
    text: "Reconnecting. Last update 2m.",
  });
});

test("an unreachable database shows the banner view model's text", () => {
  expect(connectionNotice({ ...up, databaseDown: true }, "now", "Database unreachable.")).toEqual({
    word: "failed",
    text: "Database unreachable.",
  });
});

test("offline outranks the other states", () => {
  const all = { online: false, streamDown: true, databaseDown: true };
  expect(connectionNotice(all, "now", "Database unreachable.")?.text).toStartWith("Offline");
});
