import { describe, expect, test } from "bun:test";
import { cancelHref, inFlight, inSection, REFUSED, toggleResult } from "./logic";
import type { Candidate } from "./logic";

function candidate(over: Partial<Candidate> & { url: string }): Candidate {
  return {
    ref: over.url,
    title: "",
    repo: "",
    feature: "",
    label: "now",
    launchable: over.label !== "refused",
    reason: "",
    base: "",
    base_verdict: "",
    prompt_hash: `hash-${over.url}`,
    meta: "",
    blocked_by: [],
    initially_ticked: true,
    launch_blockers: [],
    dependents: [],
    workflow: { name: "v1", revision: 1, bound_by: "default" },
    ...over,
  };
}

describe("inSection and inFlight", () => {
  test("split by the label each section names, keeping order within a section", () => {
    const candidates = [
      candidate({ url: "a" }),
      candidate({ url: "b", label: "on unlock", blocked_by: ["a"] }),
      candidate({ url: "c", label: REFUSED }),
      candidate({ url: "d" }),
    ];
    const sections = [{ label: "now" }, { label: "on unlock" }];
    expect(inSection(candidates, "now").map((c) => c.url)).toEqual(["a", "d"]);
    expect(inSection(candidates, "on unlock").map((c) => c.url)).toEqual(["b"]);
    expect(inFlight(candidates, sections).map((c) => c.url)).toEqual(["c"]);
  });
});

describe("cancelHref", () => {
  test("returns to the feature page, escaping its name", () => {
    expect(cancelHref("project:x/y")).toBe("/f/project%3Ax%2Fy");
  });

  test("returns home for a ticket slice", () => {
    expect(cancelHref("")).toBe("/");
  });
});

describe("toggleResult", () => {
  const candidates = [
    candidate({ url: "x/1", ref: "#1", title: "first", dependents: ["x/2"] }),
    candidate({ url: "x/2", ref: "#2", title: "second", blocked_by: ["x/1"], launch_blockers: ["x/1"] }),
  ];

  test("a refused tick leaves the ticked set unchanged and names the blocker", () => {
    const ticked = new Set<string>();
    const result = toggleResult(candidates, ticked, "x/2");
    expect(result).toEqual({ refusal: "#2 is blocked by #1 first -- tick it first" });
    expect(ticked).toEqual(new Set());
  });

  test("a refused clear keeps the blocker ticked", () => {
    const ticked = new Set(["x/1", "x/2"]);
    const result = toggleResult(candidates, ticked, "x/1");
    expect(result).toEqual({ refusal: "#2 second depends on #1 -- clear it first" });
    expect(ticked).toEqual(new Set(["x/1", "x/2"]));
  });

  test("a dependent already cleared does not hold its blocker", () => {
    expect(toggleResult(candidates, new Set(["x/1"]), "x/1")).toEqual({ ticked: new Set() });
  });

  test("refusals use supplied refs rather than parsing URLs", () => {
    const named = [
      candidate({ url: "opaque-a", ref: "ACME-1", title: "first" }),
      candidate({ url: "opaque-b", ref: "ACME-2", title: "second", launch_blockers: ["opaque-a"] }),
    ];
    expect(toggleResult(named, new Set<string>(), "opaque-b")).toEqual({
      refusal: "ACME-2 is blocked by ACME-1 first -- tick it first",
    });
  });

  test("an allowed tick and clear return a new set", () => {
    expect(toggleResult(candidates, new Set(["x/1"]), "x/2")).toEqual({ ticked: new Set(["x/1", "x/2"]) });
    expect(toggleResult(candidates, new Set(["x/1", "x/2"]), "x/2")).toEqual({ ticked: new Set(["x/1"]) });
  });
});
