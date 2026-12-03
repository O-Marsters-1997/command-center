import { expect, test } from "bun:test";
import { diagnosticLines } from "./diagnostics";

test("keeps bracketed diagnostic codes and drops other console output", () => {
  const seen = ["[STRICT_READ_UNTRACKED] read outside a scope", "[vite] connected.", "hello [world]"];
  expect(diagnosticLines(seen)).toEqual([seen[0] as string]);
});
