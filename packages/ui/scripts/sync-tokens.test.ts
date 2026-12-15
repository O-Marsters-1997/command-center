import { expect, test } from "bun:test";
import { hashTokens, planSync } from "./sync-tokens";

const base = "a: 1\nb: 2\n";
const appEdit = "a: 1\nb: 3\n";
const protoEdit = "a: 9\nb: 2\n";

test("planSync", () => {
  expect(planSync(base, null, null)).toEqual({ kind: "ship" });
  expect(planSync(base, null, hashTokens(base))).toEqual({ kind: "ship" });
  expect(planSync(base, base, null)).toEqual({ kind: "noop" });
  expect(planSync(appEdit, base, hashTokens(base))).toEqual({ kind: "ship" });
  expect(planSync(base, protoEdit, hashTokens(base))).toEqual({ kind: "adopt" });
  expect(planSync(base, protoEdit, null).kind).toBe("conflict");
  expect(planSync(appEdit, protoEdit, hashTokens(base)).kind).toBe("conflict");
});

test("conflict diff names the differing lines of both copies", () => {
  const plan = planSync(appEdit, protoEdit, null);
  expect(plan).toEqual({
    kind: "conflict",
    diff: "- 1: a: 1\n+ 1: a: 9\n- 2: b: 3\n+ 2: b: 2",
  });
});
