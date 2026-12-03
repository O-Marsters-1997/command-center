import { expect, test } from "vitest";
import { shortAge } from "../src/clock.ts";
import raw from "../../../testdata/ages.json?raw";

const cases = JSON.parse(raw) as { seconds: number; want: string }[];

test.each(cases)("shortAge of $seconds seconds is $want", ({ seconds, want }) => {
  expect(shortAge(0, seconds * 1000)).toBe(want);
});
